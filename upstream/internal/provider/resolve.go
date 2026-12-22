package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// configWithPlannedUnknowns keeps configured nulls as presence signals while replacing configured
// unknowns with plan values, falling back recursively to prior state when the plan is still unknown.
func configWithPlannedUnknowns(ctx context.Context, config tfsdk.Config, plan tfsdk.Plan, prior tftypes.Value, target interface{}) diag.Diagnostics {
	config.Raw = configuredFromPlan(config.Raw, plan.Raw, prior)
	return config.Get(ctx, target)
}

func configuredFromPlan(config, plan, prior tftypes.Value) tftypes.Value {
	return valueWithFallback(config, valueWithFallback(plan, prior))
}

func nullValue(t tftypes.Type) tftypes.Value {
	return tftypes.NewValue(t, nil)
}

// valueWithFallback replaces unknowns in value with the corresponding fallback values. Known
// containers recurse so unknown object attributes and list, set, tuple, or map elements resolve too.
func valueWithFallback(value, fallback tftypes.Value) tftypes.Value {
	if !value.IsKnown() {
		if fallback.IsKnown() {
			return fallback
		}
		return value
	}
	if value.IsNull() || !fallback.IsKnown() || fallback.IsNull() {
		return value
	}
	switch t := value.Type().(type) {
	case tftypes.Object:
		var values, fallbacks map[string]tftypes.Value
		if value.As(&values) != nil || fallback.As(&fallbacks) != nil {
			return value
		}
		out := make(map[string]tftypes.Value, len(values))
		for name, current := range values {
			fallback, ok := fallbacks[name]
			if !ok {
				fallback = nullValue(current.Type())
			}
			out[name] = valueWithFallback(current, fallback)
		}
		return tftypes.NewValue(t, out)
	case tftypes.List:
		return sequenceWithFallback(t, value, fallback)
	case tftypes.Set:
		return sequenceWithFallback(t, value, fallback)
	case tftypes.Tuple:
		var values, fallbacks []tftypes.Value
		if value.As(&values) != nil || fallback.As(&fallbacks) != nil {
			return value
		}
		out := make([]tftypes.Value, len(values))
		for i, current := range values {
			if i < len(fallbacks) {
				out[i] = valueWithFallback(current, fallbacks[i])
			} else {
				out[i] = current
			}
		}
		return tftypes.NewValue(t, out)
	case tftypes.Map:
		var values, fallbacks map[string]tftypes.Value
		if value.As(&values) != nil || fallback.As(&fallbacks) != nil {
			return value
		}
		out := make(map[string]tftypes.Value, len(values))
		for name, current := range values {
			fallback, ok := fallbacks[name]
			if !ok {
				fallback = nullValue(current.Type())
			}
			out[name] = valueWithFallback(current, fallback)
		}
		return tftypes.NewValue(t, out)
	default:
		return value
	}
}

func sequenceWithFallback(t tftypes.Type, value, fallback tftypes.Value) tftypes.Value {
	var values, fallbacks []tftypes.Value
	if value.As(&values) != nil || fallback.As(&fallbacks) != nil {
		return value
	}
	out := make([]tftypes.Value, len(values))
	for i, current := range values {
		if i < len(fallbacks) {
			out[i] = valueWithFallback(current, fallbacks[i])
		} else {
			out[i] = current
		}
	}
	return tftypes.NewValue(t, out)
}

// stateFromPlan produces the post-apply state: the planned value with every unknown resolved,
// from the API response where present, prior state where absent, and to null otherwise. Known values are kept
// verbatim so Terraform never sees an "inconsistent result after apply". This is what lets
// Optional+Computed attributes (unknown at plan time when unset) survive a real apply.
func stateFromPlan(plan, prior tftypes.Value, api map[string]interface{}) tftypes.Value {
	return resolveValue(plan.Type(), plan, prior, apiMapValue(api), api != nil)
}

func apiMapValue(api map[string]interface{}) interface{} {
	if api == nil {
		return nil
	}
	return map[string]interface{}(api)
}

// resolveValue walks a planned value: unknowns use the API response, then prior state, then null.
// Known values are kept, and containers recurse so nested unknowns (e.g. a
// computed sub-attribute inside a configured list element) resolve too.
func resolveValue(t tftypes.Type, v, prior tftypes.Value, api interface{}, apiPresent bool) tftypes.Value {
	if !v.IsKnown() {
		if apiPresent {
			return valueFromAPI(t, api)
		}
		if prior.IsKnown() {
			return prior
		}
		return nullValue(t)
	}
	if v.IsNull() {
		return v
	}
	switch tt := t.(type) {
	case tftypes.Object:
		var attrs map[string]tftypes.Value
		if err := v.As(&attrs); err != nil {
			return v
		}
		priorAttrs := map[string]tftypes.Value{}
		if prior.IsKnown() && !prior.IsNull() {
			_ = prior.As(&priorAttrs)
		}
		apiMap, _ := api.(map[string]interface{})
		out := make(map[string]tftypes.Value, len(tt.AttributeTypes))
		for name, at := range tt.AttributeTypes {
			sub, present := interface{}(nil), false
			if apiMap != nil {
				sub, present = apiField(apiMap, name)
			}
			priorValue, ok := priorAttrs[name]
			if !ok {
				priorValue = nullValue(at)
			}
			out[name] = resolveValue(at, attrs[name], priorValue, sub, present)
		}
		return tftypes.NewValue(t, out)
	case tftypes.List:
		var elems []tftypes.Value
		if err := v.As(&elems); err != nil {
			return v
		}
		var priorElems []tftypes.Value
		if prior.IsKnown() && !prior.IsNull() {
			_ = prior.As(&priorElems)
		}
		apiList, _ := api.([]interface{})
		out := make([]tftypes.Value, len(elems))
		for i, el := range elems {
			sub, present := interface{}(nil), false
			if i < len(apiList) {
				sub = apiList[i]
				present = true
			}
			// An object item the response returns is the whole stored item: a key it leaves out holds
			// nothing, even when the prior item at this position held a value (an include switched to
			// exclude). A missing, null or scalar item keeps the prior item as before.
			priorValue := nullValue(tt.ElementType)
			if _, returned := sub.(map[string]interface{}); i < len(priorElems) && !returned {
				priorValue = priorElems[i]
			}
			out[i] = resolveValue(tt.ElementType, el, priorValue, sub, present)
		}
		return tftypes.NewValue(t, out)
	case tftypes.Set:
		var elems, priorElems []tftypes.Value
		if err := v.As(&elems); err != nil {
			return v
		}
		if prior.IsKnown() && !prior.IsNull() {
			_ = prior.As(&priorElems)
		}
		apiList, _ := api.([]interface{})
		out := make([]tftypes.Value, len(elems))
		for i, el := range elems {
			sub, present := interface{}(nil), false
			if i < len(apiList) {
				sub, present = apiList[i], true
			}
			// An object item the response returns is the whole stored item: a key it leaves out holds
			// nothing, even when the prior item at this position held a value (an include switched to
			// exclude). A missing, null or scalar item keeps the prior item as before.
			priorValue := nullValue(tt.ElementType)
			if _, returned := sub.(map[string]interface{}); i < len(priorElems) && !returned {
				priorValue = priorElems[i]
			}
			out[i] = resolveValue(tt.ElementType, el, priorValue, sub, present)
		}
		return tftypes.NewValue(t, out)
	case tftypes.Map:
		var elems map[string]tftypes.Value
		if err := v.As(&elems); err != nil {
			return v
		}
		priorElems := map[string]tftypes.Value{}
		if prior.IsKnown() && !prior.IsNull() {
			_ = prior.As(&priorElems)
		}
		apiMap, _ := api.(map[string]interface{})
		out := make(map[string]tftypes.Value, len(elems))
		for k, el := range elems {
			sub, present := interface{}(nil), false
			if apiMap != nil {
				sub, present = apiMap[k]
			}
			// As for a list item: an object entry the response returns is the whole stored entry.
			priorValue, ok := priorElems[k]
			if _, returned := sub.(map[string]interface{}); !ok || returned {
				priorValue = nullValue(tt.ElementType)
			}
			out[k] = resolveValue(tt.ElementType, el, priorValue, sub, present)
		}
		return tftypes.NewValue(t, out)
	case tftypes.Tuple:
		var elems []tftypes.Value
		if err := v.As(&elems); err != nil {
			return v
		}
		var priorElems []tftypes.Value
		if prior.IsKnown() && !prior.IsNull() {
			_ = prior.As(&priorElems)
		}
		apiList, _ := api.([]interface{})
		out := make([]tftypes.Value, len(elems))
		for i, el := range elems {
			sub, present := interface{}(nil), false
			if i < len(apiList) {
				sub = apiList[i]
				present = true
			}
			priorValue := nullValue(tt.ElementTypes[i])
			if _, returned := sub.(map[string]interface{}); i < len(priorElems) && !returned {
				priorValue = priorElems[i]
			}
			out[i] = resolveValue(tt.ElementTypes[i], el, priorValue, sub, present)
		}
		return tftypes.NewValue(t, out)
	default:
		return v
	}
}

// valueFromAPI builds a fully-known value of the requested type from a decoded API JSON value,
// coercing where the API is looser than the schema (stringified ids, numeric strings) and
// falling back to null on a shape mismatch. Numbers ride json.Number so precision survives.
func valueFromAPI(t tftypes.Type, api interface{}) tftypes.Value {
	if api == nil {
		return tftypes.NewValue(t, nil)
	}
	if t.Is(tftypes.DynamicPseudoType) {
		return dynamicFromAPI(api)
	}
	switch {
	case t.Is(tftypes.String):
		if s, ok := stringFromAPI(api); ok {
			return tftypes.NewValue(t, s)
		}
		return tftypes.NewValue(t, nil)
	case t.Is(tftypes.Number):
		if f, ok := numberFromAPI(api); ok {
			return tftypes.NewValue(t, f)
		}
		return tftypes.NewValue(t, nil)
	case t.Is(tftypes.Bool):
		if b, ok := api.(bool); ok {
			return tftypes.NewValue(t, b)
		}
		return tftypes.NewValue(t, nil)
	}
	switch tt := t.(type) {
	case tftypes.Object:
		apiMap, ok := api.(map[string]interface{})
		if !ok {
			return tftypes.NewValue(t, nil)
		}
		out := make(map[string]tftypes.Value, len(tt.AttributeTypes))
		for name, at := range tt.AttributeTypes {
			sub, _ := apiField(apiMap, name)
			out[name] = valueFromAPI(at, sub)
		}
		return tftypes.NewValue(t, out)
	case tftypes.List:
		apiList, ok := api.([]interface{})
		if !ok {
			return tftypes.NewValue(t, nil)
		}
		out := make([]tftypes.Value, 0, len(apiList))
		for _, e := range apiList {
			out = append(out, valueFromAPI(tt.ElementType, e))
		}
		return tftypes.NewValue(t, out)
	case tftypes.Set:
		apiList, ok := api.([]interface{})
		if !ok {
			return tftypes.NewValue(t, nil)
		}
		out := make([]tftypes.Value, 0, len(apiList))
		for _, e := range apiList {
			out = append(out, valueFromAPI(tt.ElementType, e))
		}
		return tftypes.NewValue(t, out)
	case tftypes.Map:
		apiMap, ok := api.(map[string]interface{})
		if !ok {
			return tftypes.NewValue(t, nil)
		}
		out := make(map[string]tftypes.Value, len(apiMap))
		for k, e := range apiMap {
			out[k] = valueFromAPI(tt.ElementType, e)
		}
		return tftypes.NewValue(t, out)
	}
	return tftypes.NewValue(t, nil)
}

// dynamicFromAPI infers a concrete Terraform value for a free-form API value (types.Dynamic
// attributes). Arrays become tuples so heterogeneous elements stay representable.
func dynamicFromAPI(api interface{}) tftypes.Value {
	switch v := api.(type) {
	case nil:
		return tftypes.NewValue(tftypes.DynamicPseudoType, nil)
	case string:
		return tftypes.NewValue(tftypes.String, v)
	case bool:
		return tftypes.NewValue(tftypes.Bool, v)
	case json.Number:
		if f, ok := numberFromAPI(v); ok {
			return tftypes.NewValue(tftypes.Number, f)
		}
		return tftypes.NewValue(tftypes.String, v.String())
	case float64:
		return tftypes.NewValue(tftypes.Number, new(big.Float).SetFloat64(v))
	case []interface{}:
		elems := make([]tftypes.Value, 0, len(v))
		types := make([]tftypes.Type, 0, len(v))
		for _, e := range v {
			ev := dynamicFromAPI(e)
			elems = append(elems, ev)
			types = append(types, ev.Type())
		}
		return tftypes.NewValue(tftypes.Tuple{ElementTypes: types}, elems)
	case map[string]interface{}:
		attrs := make(map[string]tftypes.Value, len(v))
		types := make(map[string]tftypes.Type, len(v))
		for k, e := range v {
			ev := dynamicFromAPI(e)
			attrs[k] = ev
			types[k] = ev.Type()
		}
		return tftypes.NewValue(tftypes.Object{AttributeTypes: types}, attrs)
	default:
		return tftypes.NewValue(tftypes.String, fmt.Sprintf("%v", v))
	}
}

// tftypesToAPI converts a known Terraform value back into a JSON-marshalable API value
// (the write path for types.Dynamic attributes).
func tftypesToAPI(v tftypes.Value) (interface{}, error) {
	if v.IsNull() {
		return nil, nil
	}
	if !v.IsKnown() {
		return nil, errors.New("cannot serialize an unknown value")
	}
	t := v.Type()
	switch {
	case t.Is(tftypes.String):
		var s string
		if err := v.As(&s); err != nil {
			return nil, err
		}
		return s, nil
	case t.Is(tftypes.Bool):
		var b bool
		if err := v.As(&b); err != nil {
			return nil, err
		}
		return b, nil
	case t.Is(tftypes.Number):
		var f big.Float
		if err := v.As(&f); err != nil {
			return nil, err
		}
		return json.Number(f.Text('f', -1)), nil
	}
	switch tt := t.(type) {
	case tftypes.Object:
		var attrs map[string]tftypes.Value
		if err := v.As(&attrs); err != nil {
			return nil, err
		}
		out := make(map[string]interface{}, len(attrs))
		for k, av := range attrs {
			conv, err := tftypesToAPI(av)
			if err != nil {
				return nil, err
			}
			out[k] = conv
		}
		return out, nil
	case tftypes.Map:
		var elems map[string]tftypes.Value
		if err := v.As(&elems); err != nil {
			return nil, err
		}
		out := make(map[string]interface{}, len(elems))
		for k, ev := range elems {
			conv, err := tftypesToAPI(ev)
			if err != nil {
				return nil, err
			}
			out[k] = conv
		}
		return out, nil
	case tftypes.List, tftypes.Set, tftypes.Tuple:
		var elems []tftypes.Value
		if err := v.As(&elems); err != nil {
			return nil, err
		}
		_ = tt
		out := make([]interface{}, 0, len(elems))
		for _, ev := range elems {
			conv, err := tftypesToAPI(ev)
			if err != nil {
				return nil, err
			}
			out = append(out, conv)
		}
		return out, nil
	}
	return nil, fmt.Errorf("unsupported type %s", t)
}

func dynamicString(ctx context.Context, value types.Dynamic) string {
	if value.IsNull() || value.IsUnknown() || value.IsUnderlyingValueNull() || value.IsUnderlyingValueUnknown() {
		return ""
	}
	tfValue, err := value.UnderlyingValue().ToTerraformValue(ctx)
	if err != nil {
		return ""
	}
	api, err := tftypesToAPI(tfValue)
	if err != nil {
		return ""
	}
	return stringifyScalar(api)
}

// --- tolerant scalar coercions (the API stringifies some ids and numbers) ---------------------

// idToAPI sends an id the way the API takes it: Terraform holds every id as a string, and an API
// whose ids are numbers gets the number. An id that isn't a number (a Team's t123) goes as written.
func idToAPI(s string) interface{} {
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n
	}
	return s
}

// A map whose names the API returns with null values (a monitor's environment variables): each
// returned name keeps the value state holds for it, so a read never plans a change to a configured
// value. A name state doesn't hold is null and a name the API no longer returns is gone, so a name
// added or removed outside Terraform still shows as drift.
func mapNamesKeepingValues(prior types.Map, raw map[string]interface{}) types.Map {
	known := map[string]attr.Value{}
	if !prior.IsNull() && !prior.IsUnknown() {
		known = prior.Elements()
	} else if len(raw) == 0 {
		return types.MapNull(types.StringType)
	}
	out := make(map[string]attr.Value, len(raw))
	for name, value := range raw {
		if before, ok := known[name]; ok {
			out[name] = before
		} else if s, ok := value.(string); ok {
			out[name] = types.StringValue(s)
		} else {
			out[name] = types.StringNull()
		}
	}
	return types.MapValueMust(types.StringType, out)
}

func stringFromAPI(v interface{}) (string, bool) {
	switch s := v.(type) {
	case string:
		return s, true
	case json.Number:
		return s.String(), true
	case float64:
		return strconv.FormatFloat(s, 'f', -1, 64), true
	case bool:
		return strconv.FormatBool(s), true
	}
	return "", false
}

func int64FromAPI(v interface{}) (int64, bool) {
	switch n := v.(type) {
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return i, true
		}
		if f, err := n.Float64(); err == nil {
			return int64(f), true
		}
	case float64:
		return int64(n), true
	case string:
		if i, err := strconv.ParseInt(n, 10, 64); err == nil {
			return i, true
		}
	}
	return 0, false
}

func float64FromAPI(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case json.Number:
		if f, err := n.Float64(); err == nil {
			return f, true
		}
	case float64:
		return n, true
	case string:
		if f, err := strconv.ParseFloat(n, 64); err == nil {
			return f, true
		}
	}
	return 0, false
}

func boolFromAPI(v interface{}) (bool, bool) {
	b, ok := v.(bool)
	return b, ok
}

func numberFromAPI(v interface{}) (*big.Float, bool) {
	switch n := v.(type) {
	case json.Number:
		if f, _, err := big.ParseFloat(n.String(), 10, 512, big.ToNearestEven); err == nil {
			return f, true
		}
	case float64:
		return new(big.Float).SetFloat64(n), true
	case string:
		if f, _, err := big.ParseFloat(n, 10, 512, big.ToNearestEven); err == nil {
			return f, true
		}
	}
	return nil, false
}

// compactJSON renders an API value as canonical compact JSON (sorted keys, no HTML escaping,
// exact numbers) — byte-compatible with Terraform's jsonencode(), so JSON-string attributes
// refresh without phantom diffs.
func compactJSON(v interface{}) (string, bool) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", false
	}
	return strings.TrimSuffix(buf.String(), "\n"), true
}

// jsonStringFromAPI renders an API value for a JSON-string attribute. A string that itself parses
// as JSON is compacted rather than re-quoted (APIs storing JSON documents as text columns return
// them as strings); other strings pass through, containers compact like jsonencode().
func jsonStringFromAPI(v interface{}) (string, bool) {
	if s, ok := v.(string); ok {
		if json.Valid([]byte(s)) {
			dec := json.NewDecoder(strings.NewReader(s))
			dec.UseNumber()
			var decoded interface{}
			if dec.Decode(&decoded) == nil {
				return compactJSON(decoded)
			}
		}
		return s, true
	}
	return compactJSON(v)
}

// apiField is an API object's value for a Terraform attribute name. A wire key in camelCase
// (canonicalSourceIds) is snake_case in Terraform (canonical_source_ids), so that spelling matches too.
func apiField(m map[string]interface{}, name string) (interface{}, bool) {
	if v, ok := m[name]; ok {
		return v, true
	}
	for key, v := range m {
		if strings.ContainsAny(key, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") && snakeCase(key) == name {
			return v, true
		}
	}
	return nil, false
}

func snakeCase(key string) string {
	var b strings.Builder
	for i, r := range key {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				prev := rune(key[i-1])
				if (prev >= 'a' && prev <= 'z') || (prev >= '0' && prev <= '9') {
					b.WriteByte('_')
				}
			}
			b.WriteRune(r + ('a' - 'A'))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// keyedAPIRead leaves out of a read list the items the API holds by itself (ignored), unless the
// prior value names them, and puts the rest in the prior value's order by key. So built-in items and
// the API's own order never show as a change. Items the prior value doesn't name follow in API order.
func keyedAPIRead(raw []interface{}, key string, prior []string, priorComplete bool, ignored []string) []interface{} {
	keep := map[string]bool{}
	for _, k := range prior {
		keep[k] = true
	}
	skip := map[string]bool{}
	for _, k := range ignored {
		if !keep[k] {
			skip[k] = true
		}
	}
	var kept []interface{}
	byKey := map[string][]int{}
	for _, item := range raw {
		object, ok := item.(map[string]interface{})
		k := ""
		if ok {
			k = stringifyScalar(object[key])
		}
		if ok && skip[k] {
			continue
		}
		if ok && keep[k] {
			byKey[k] = append(byKey[k], len(kept))
		}
		kept = append(kept, item)
	}
	// A planned item whose key isn't known yet can't be placed, so the read keeps the API's order.
	if !priorComplete {
		return kept
	}
	out := make([]interface{}, 0, len(kept))
	placed := make([]bool, len(kept))
	for _, k := range prior {
		if indexes := byKey[k]; len(indexes) > 0 {
			out = append(out, kept[indexes[0]])
			placed[indexes[0]] = true
			byKey[k] = indexes[1:]
		}
	}
	// Everything else, a second item with a configured key included, follows in the API's order.
	for i, item := range kept {
		if !placed[i] {
			out = append(out, item)
		}
	}
	return out
}

// sameJSON reports whether two JSON texts hold the same value, so a JSON-string attribute keeps
// the configured spelling (its spacing, its key order) when the API returns the value compacted.
func sameJSON(a, b string) bool {
	decode := func(text string) (interface{}, bool) {
		dec := json.NewDecoder(strings.NewReader(text))
		dec.UseNumber()
		var v interface{}
		return v, dec.Decode(&v) == nil
	}
	av, aok := decode(a)
	bv, bok := decode(b)
	return aok && bok && reflect.DeepEqual(av, bv)
}

// withoutAttributes is an object value with the named attributes null, so resolving a plan against it
// takes those attributes from the API response alone, never from the prior state.
func withoutAttributes(v tftypes.Value, names ...string) tftypes.Value {
	if !v.IsKnown() || v.IsNull() {
		return v
	}
	var attrs map[string]tftypes.Value
	if err := v.As(&attrs); err != nil {
		return v
	}
	ot, ok := v.Type().(tftypes.Object)
	if !ok {
		return v
	}
	for _, name := range names {
		if at, exists := ot.AttributeTypes[name]; exists {
			attrs[name] = nullValue(at)
		}
	}
	return tftypes.NewValue(v.Type(), attrs)
}

// emptyConfiguredObject plans an object configured with no field set as exactly that, every field
// null, instead of keeping the fields' current values: `{}` stands for the default the API reads back
// as a string (an alert's `current_team`), so it is a change the write sends as {}.
type emptyConfiguredObject struct{}

func (emptyConfiguredObject) Description(context.Context) string {
	return "An object configured with no field set plans every field empty."
}

func (m emptyConfiguredObject) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (emptyConfiguredObject) PlanModifyObject(ctx context.Context, req planmodifier.ObjectRequest, resp *planmodifier.ObjectResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	for _, value := range req.ConfigValue.Attributes() {
		if !value.IsNull() {
			return
		}
	}
	resp.PlanValue = req.ConfigValue
}

// configuredPartsOnly plans an object the API replaces whole (keep_unset) as the configuration
// writes it: a part the configured object leaves out is cleared, so removing it plans the change the
// write sends. Its parts stay Optional+Computed, so removing the whole object, which the API can't
// do, keeps it as it is (the plan warns) instead of planning a change on every run.
// A part the app also writes itself (kept) keeps the app's value while the configuration never set
// it, and is cleared only once the configuration that set it at the last apply leaves it out.
type configuredPartsOnly struct {
	parts []string
	kept  []string
	// skipImported: a write-only object, whose imported state holds the template the API read back
	// (parts the configuration never set included), plans none of them as cleared until its first update.
	skipImported bool
}

func (configuredPartsOnly) Description(context.Context) string {
	return "A part the configured object leaves out is cleared."
}

func (m configuredPartsOnly) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m configuredPartsOnly) PlanModifyObject(ctx context.Context, req planmodifier.ObjectRequest, resp *planmodifier.ObjectResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() || resp.PlanValue.IsNull() || resp.PlanValue.IsUnknown() {
		return
	}
	if m.skipImported && req.Private != nil && keepImported(ctx, req.Private, true) {
		return
	}
	config := req.ConfigValue.Attributes()
	attrs := map[string]attr.Value{}
	for name, value := range resp.PlanValue.Attributes() {
		attrs[name] = value
	}
	cleared := append([]string{}, m.parts...)
	if req.Private != nil {
		for _, name := range m.kept {
			if configuredBefore(ctx, req.Private, req.Path.String()+"."+name) {
				cleared = append(cleared, name)
			}
		}
	}
	changed := false
	for _, name := range cleared {
		if value, ok := config[name]; !ok || !value.IsNull() || attrs[name] == nil || attrs[name].IsNull() {
			continue
		}
		null, err := attrs[name].Type(ctx).ValueFromTerraform(ctx, tftypes.NewValue(attrs[name].Type(ctx).TerraformType(ctx), nil))
		if err != nil {
			resp.Diagnostics.AddError("planning "+req.Path.String(), err.Error())
			return
		}
		attrs[name] = null
		changed = true
	}
	if !changed {
		return
	}
	planned, diags := types.ObjectValue(resp.PlanValue.AttributeTypes(ctx), attrs)
	resp.Diagnostics.Append(diags...)
	if !diags.HasError() {
		resp.PlanValue = planned
	}
}

// planReadBackOnWrite plans a write-only object's read-back record (write_only_from) as known after
// apply whenever the plan sends the object: the API saves the object anew on each write, under a new
// id, and returns that record. The renewed parts of the object itself (the saved template's id) are
// planned the same way, unless the configuration sets them. A plan that leaves the rest of the object
// as it is sends nothing and keeps both as they are.
func planReadBackOnWrite(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, target, source string, renewed []string) {
	if resp.Diagnostics.HasError() || req.Plan.Raw.IsNull() || req.State.Raw.IsNull() {
		return
	}
	var planned, prior, configured, record types.Object
	resp.Diagnostics.Append(resp.Plan.GetAttribute(ctx, path.Root(target), &planned)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root(target), &prior)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(target), &configured)...)
	resp.Diagnostics.Append(resp.Plan.GetAttribute(ctx, path.Root(source), &record)...)
	if resp.Diagnostics.HasError() || planned.IsNull() || planned.IsUnknown() {
		return
	}
	configAttrs := map[string]attr.Value{}
	if !configured.IsNull() && !configured.IsUnknown() {
		configAttrs = configured.Attributes()
	}
	priorAttrs := map[string]attr.Value{}
	if !prior.IsNull() && !prior.IsUnknown() {
		priorAttrs = prior.Attributes()
	}
	// A part the configuration doesn't set is planned unknown on any change to the resource (a
	// rename), unless configuredPartsOnly cleared it: it is the saved one until the object changes.
	// Without this, a rename would send the object again, and the API would replace the template.
	kept := map[string]attr.Value{}
	for name, value := range planned.Attributes() {
		kept[name] = value
		before, ok := priorAttrs[name]
		if value.IsUnknown() && ok && (configAttrs[name] == nil || configAttrs[name].IsNull()) {
			kept[name] = before
		}
	}
	renewing := []string{}
	for _, name := range renewed {
		if _, ok := kept[name]; !ok || (configAttrs[name] != nil && !configAttrs[name].IsNull()) {
			continue
		}
		renewing = append(renewing, name)
		if before, ok := priorAttrs[name]; ok {
			kept[name] = before
		}
	}
	value, diags := types.ObjectValue(planned.AttributeTypes(ctx), kept)
	resp.Diagnostics.Append(diags...)
	if diags.HasError() {
		return
	}
	if value.Equal(prior) {
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root(target), value)...)
		return
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root(source), types.ObjectUnknown(record.AttributeTypes(ctx)))...)
	for _, name := range renewing {
		current := kept[name]
		unknown, err := current.Type(ctx).ValueFromTerraform(ctx, tftypes.NewValue(current.Type(ctx).TerraformType(ctx), tftypes.UnknownValue))
		if err != nil {
			resp.Diagnostics.AddError("planning "+target, err.Error())
			return
		}
		kept[name] = unknown
	}
	value, diags = types.ObjectValue(planned.AttributeTypes(ctx), kept)
	resp.Diagnostics.Append(diags...)
	if !diags.HasError() {
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root(target), value)...)
	}
}

// readBackWritten gives a write's response the parts of a write-only object that the API returns in
// its read-back record (write_only_from), such as the new template's id. Only parts the plan left
// unknown take them, so what the configuration wrote stays as written.
func readBackWritten(out map[string]interface{}, target, source string) {
	record, ok := out[source].(map[string]interface{})
	if !ok {
		return
	}
	written := map[string]interface{}{}
	if current, ok := out[target].(map[string]interface{}); ok {
		for key, value := range current {
			written[key] = value
		}
	}
	for key, value := range record {
		written[key] = value
	}
	out[target] = written
}

// withoutUnconfiguredParts is the object an update sends for a keep_unset object (at, below the
// root): the plan, without the update-only parts (parts) the configuration leaves out, so a saved
// template's id the API read back isn't sent, and the API replaces the object as configured.
func withoutUnconfiguredParts(ctx context.Context, plan, config types.Object, at []string, parts []string) types.Object {
	if plan.IsNull() || plan.IsUnknown() || config.IsNull() || config.IsUnknown() {
		return plan
	}
	attrs := map[string]attr.Value{}
	for name, value := range plan.Attributes() {
		attrs[name] = value
	}
	configAttrs := config.Attributes()
	if len(at) > 0 {
		inner, ok := attrs[at[0]].(types.Object)
		innerConfig, configOK := configAttrs[at[0]].(types.Object)
		if !ok || !configOK {
			return plan
		}
		attrs[at[0]] = withoutUnconfiguredParts(ctx, inner, innerConfig, at[1:], parts)
	} else {
		for _, name := range parts {
			value, ok := configAttrs[name]
			if !ok || !value.IsNull() || attrs[name] == nil || attrs[name].IsNull() {
				continue
			}
			null, err := attrs[name].Type(ctx).ValueFromTerraform(ctx, tftypes.NewValue(attrs[name].Type(ctx).TerraformType(ctx), nil))
			if err != nil {
				return plan
			}
			attrs[name] = null
		}
	}
	out, diags := types.ObjectValue(plan.AttributeTypes(ctx), attrs)
	if diags.HasError() {
		return plan
	}
	return out
}

// stringifyScalar renders an API scalar exactly (json.Number keeps its digits, so ids never
// collapse into scientific notation); container values fall back to compact JSON.
func stringifyScalar(v interface{}) string {
	switch s := v.(type) {
	case nil:
		return ""
	case string:
		return s
	case json.Number:
		return s.String()
	case bool:
		return strconv.FormatBool(s)
	case float64:
		return strconv.FormatFloat(s, 'f', -1, 64)
	default:
		raw, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprintf("%v", v)
		}
		return string(raw)
	}
}

// datetimeValue refreshes an RFC 3339 attribute from the API. When the API writes the instant the
// prior value already holds in another form ("2026-11-23T00:00:00Z" read back as
// "2026-11-23T00:00:00.000Z"), the prior value stays, so a refresh never plans a change, or a
// replacement, the user didn't make. It is the semantic equality HashiCorp's timetypes.RFC3339
// gives, kept to the refresh so every datetime stays a plain string on every surface.
//
// Otherwise the API's instant is stored in its shortest RFC 3339 form, keeping the API's offset:
// "2026-11-23T00:00:00.000Z" becomes "2026-11-23T00:00:00Z". An import has no prior value, and
// Terraform requires a configured attribute to plan exactly as written, so this is the form that
// lets a configuration written the usual way plan clean after an import.
func datetimeValue(prior types.String, v string) types.String {
	after, errAfter := time.Parse(time.RFC3339Nano, v)
	if !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() != v {
		before, errBefore := time.Parse(time.RFC3339Nano, prior.ValueString())
		if errBefore == nil && errAfter == nil && before.Equal(after) {
			return prior
		}
	}
	if errAfter == nil {
		return types.StringValue(after.Format(time.RFC3339Nano))
	}
	return types.StringValue(v)
}

// vrlValue refreshes a VRL program from the API. A program's closing `.` line (the event it
// returns) changes nothing it does, and an app may store it with or without that line, so when the
// API's program differs from the prior value only by it, the prior value stays and a refresh never
// plans a change the user didn't make.
func vrlValue(prior types.String, v string) types.String {
	if !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() != v && vrlBody(prior.ValueString()) == vrlBody(v) {
		return prior
	}
	return types.StringValue(v)
}

// timeZoneValue refreshes a time zone from the API. The app stores a Rails name ("Prague") for an
// IANA ID ("Europe/Prague") it was sent, and the reverse, so when the API's zone is the prior value
// under its other name, the prior value stays and a refresh never plans a change the user didn't make.
func timeZoneValue(prior types.String, v string) types.String {
	if !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() != v && sameTimeZone(prior.ValueString(), v) {
		return prior
	}
	return types.StringValue(v)
}

// keepTimeZoneName plans the zone in state when the configuration names the same zone under its
// other name, as after an import, where the read returns the Rails name and the configuration may
// hold the IANA ID. Terraform accepts the prior value as the plan for an equivalent configuration.
// On its own it can't make the plan empty: the framework marks unconfigured computed attributes
// unknown before attribute plan modifiers run, so planNoChangeForZoneNames finishes the job.
type keepTimeZoneName struct{}

func (keepTimeZoneName) Description(context.Context) string {
	return "A time zone written under its other name plans no change."
}

func (m keepTimeZoneName) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (keepTimeZoneName) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() || req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if req.ConfigValue.ValueString() != req.StateValue.ValueString() && sameTimeZone(req.ConfigValue.ValueString(), req.StateValue.ValueString()) {
		resp.PlanValue = req.StateValue
	}
}

// refuseTeamMove fails the plan of an object whose configuration names another team than the one it is
// in. The API picks the team itself (a Cloud volume is in the team of the server it was created on), so a
// replacement would delete the object, with its data, and could create it in the same team again.
type refuseTeamMove struct{}

func (refuseTeamMove) Description(context.Context) string {
	return "Refuses another team than the one the object is in."
}

func (m refuseTeamMove) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (refuseTeamMove) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() || req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() || req.StateValue.ValueString() == "" || req.ConfigValue.Equal(req.StateValue) {
		return
	}
	resp.Diagnostics.AddAttributeError(req.Path, "The team can't be changed",
		fmt.Sprintf("This resource is in team %s, and the configuration sets %s to %s. Set it to %q, or remove it.", req.StateValue.ValueString(), req.Path, req.ConfigValue.ValueString(), req.StateValue.ValueString()))
}

// idChangesWith plans the id as known after apply when one of the named attributes changes: the API
// gives the object another id for it (an extracted metric's m- or g- follows its aggregations), and
// the update stores the id it answers with.
type idChangesWith []string

func (idChangesWith) Description(context.Context) string {
	return "The ID changes when one of these attributes changes."
}

func (m idChangesWith) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (m idChangesWith) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	for _, name := range m {
		at := tftypes.NewAttributePath().WithAttributeName(name)
		planned, _, errPlan := tftypes.WalkAttributePath(req.Plan.Raw, at)
		stored, _, errState := tftypes.WalkAttributePath(req.State.Raw, at)
		if errPlan != nil || errState != nil {
			continue
		}
		p, okP := planned.(tftypes.Value)
		s, okS := stored.(tftypes.Value)
		if okP && okS && !p.Equal(s) {
			resp.PlanValue = types.StringUnknown()
			return
		}
	}
}

// keepFilledString and keepFilledInt64 plan an attribute the API sets by itself, which a plain
// optional attribute would plan null on the next apply, its update sending that null and undoing
// the value. With fillers (a dashboard's group, set by the resource_group_name it was created with),
// the value in state stays while one of them is configured, and otherwise the attribute plans as any
// optional one: null clears it. Without (a monitor's expiration settings, copied from the other
// monitors of its domain), it stays until a configuration that set it removes it, which clears it.
type keepFilledString struct{ fillers []string }

func (keepFilledString) Description(context.Context) string { return keepFilledDescription }

func (m keepFilledString) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (m keepFilledString) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() || !req.ConfigValue.IsNull() {
		return
	}
	var private privateGetter
	if req.Private != nil {
		private = req.Private
	}
	if keepFilled(ctx, req.Config, private, req.Path, m.fillers) {
		resp.PlanValue = req.StateValue
	} else {
		resp.PlanValue = types.StringNull()
	}
}

type keepFilledInt64 struct{ fillers []string }

func (keepFilledInt64) Description(context.Context) string { return keepFilledDescription }

func (m keepFilledInt64) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (m keepFilledInt64) PlanModifyInt64(ctx context.Context, req planmodifier.Int64Request, resp *planmodifier.Int64Response) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() || !req.ConfigValue.IsNull() {
		return
	}
	var private privateGetter
	if req.Private != nil {
		private = req.Private
	}
	if keepFilled(ctx, req.Config, private, req.Path, m.fillers) {
		resp.PlanValue = req.StateValue
	} else {
		resp.PlanValue = types.Int64Null()
	}
}

const keepFilledDescription = "Keeps the value the API set by itself until the configuration removes it."

// keepFilled reports whether an unconfigured attribute keeps its value in state.
func keepFilled(ctx context.Context, config tfsdk.Config, private privateGetter, p path.Path, fillers []string) bool {
	if len(fillers) > 0 {
		for _, name := range fillers {
			var v attr.Value
			if d := config.GetAttribute(ctx, path.Root(name), &v); !d.HasError() && v != nil && !v.IsNull() {
				return true
			}
		}
		return false
	}
	return !configuredBefore(ctx, private, p.String())
}

// keepVRLProgram plans the program in state when the configuration holds the same program without
// the closing "." line the app appends, or with other surrounding whitespace (a heredoc's last newline),
// as after a migration from the logtail provider, where state holds what the app stored.
type keepVRLProgram struct{}

func (keepVRLProgram) Description(context.Context) string {
	return "A VRL program written without its closing line plans no change."
}

func (m keepVRLProgram) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (keepVRLProgram) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() || req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if req.ConfigValue.ValueString() != req.StateValue.ValueString() && vrlBody(req.ConfigValue.ValueString()) == vrlBody(req.StateValue.ValueString()) {
		resp.PlanValue = req.StateValue
	}
}

// keepSameInstant plans the time in state when the configuration writes the same instant in
// another form ("2025-01-06T00:00:00+01:00" for "2025-01-05T23:00:00Z"), as after an import or a
// migration, where state holds the form the API reads back.
type keepSameInstant struct{}

func (keepSameInstant) Description(context.Context) string {
	return "A time written with another offset or precision plans no change."
}

func (m keepSameInstant) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (keepSameInstant) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() || req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if req.ConfigValue.ValueString() != req.StateValue.ValueString() && sameInstant(req.ConfigValue.ValueString(), req.StateValue.ValueString()) {
		resp.PlanValue = req.StateValue
	}
}

// sameInstant is true for two RFC 3339 times of one instant.
func sameInstant(a, b string) bool {
	x, errA := time.Parse(time.RFC3339Nano, a)
	y, errB := time.Parse(time.RFC3339Nano, b)
	return errA == nil && errB == nil && x.Equal(y)
}

// sameSpelledValue is true for two spellings of one value: a zone under its other name, a VRL
// program with and without its closing line, or one instant written in two forms.
func sameSpelledValue(a, b string) bool {
	return sameTimeZone(a, b) || sameInstant(a, b) || (strings.Contains(a+b, "\n") || strings.HasPrefix(a, ".") || strings.HasPrefix(b, ".")) && vrlBody(a) == vrlBody(b)
}

// planNoChangeForZoneNames plans no change when a zone the configuration spells under its other
// name, top-level or nested in a listed attribute, is the only difference from state. The framework compares the configuration with state
// before any plan modifier runs, sees the two spellings as a change and marks every unconfigured
// computed attribute unknown (updated_at, status), so the plan is an update even after
// keepTimeZoneName plans the zone in state, and the update writes the same zone back every time.
// When each remaining difference is such an unknown, the plan is the state. Any other difference
// keeps the plan as it is.
func planNoChangeForZoneNames(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, zones ...string) {
	if resp.Diagnostics.HasError() || req.State.Raw.IsNull() || resp.Plan.Raw.IsNull() || !req.Config.Raw.IsFullyKnown() {
		return
	}
	renamed := false
	for _, name := range zones {
		at := tftypes.NewAttributePath().WithAttributeName(name)
		config, _, err := tftypes.WalkAttributePath(req.Config.Raw, at)
		if err != nil {
			return
		}
		state, _, err := tftypes.WalkAttributePath(req.State.Raw, at)
		if err != nil {
			return
		}
		c, cok := config.(tftypes.Value)
		s, sok := state.(tftypes.Value)
		if cok && sok && respelled(c, s) {
			renamed = true
		}
	}
	if !renamed {
		return
	}
	planStateWhenSame(req, resp)
}

// planStateWhenSame plans the state when the plan differs from it only by unknowns the configuration
// leaves unset.
func planStateWhenSame(req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	settled, err := tftypes.Transform(resp.Plan.Raw, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if v.IsKnown() {
			return v, nil
		}
		if configured, _, err := tftypes.WalkAttributePath(req.Config.Raw, p); err == nil {
			if c, ok := configured.(tftypes.Value); !ok || !c.IsNull() {
				return v, nil
			}
		}
		prior, _, err := tftypes.WalkAttributePath(req.State.Raw, p)
		if err != nil {
			return v, nil
		}
		if s, ok := prior.(tftypes.Value); ok {
			return s, nil
		}
		return v, nil
	})
	if err == nil && settled.Equal(req.State.Raw) {
		resp.Plan.Raw = req.State.Raw
	}
}

// resentWhenUnset is a setting the configuration may leave unset and an update that replaces the whole
// object resets when the request leaves it out. Clears: removing it from the configuration clears it.
// After names the times this one has to be later than. A time that isn't, or that has passed, is the
// API's to pick anew: a rotation sent with a past end gets no coming shifts, and the API refuses an end
// at or before the date its change applies from.
type resentWhenUnset struct {
	Name   string
	Clears bool
	After  []string
}

// planUnsetResent plans what the update does to each unset setting. One no configuration set (set in
// the web app, or imported) keeps its stored value, which the update sends back. One the last apply
// configured was removed: an empty list is planned where Clears, and the rest is the API's to reset.
// Terraform plans a list of objects with required fields as removed when the configuration doesn't set
// it, which makes every other computed value unknown, so a plan that changes nothing else becomes the
// state again.
func planUnsetResent(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, settings []resentWhenUnset) {
	if resp.Diagnostics.HasError() || req.State.Raw.IsNull() || resp.Plan.Raw.IsNull() {
		return
	}
	for _, setting := range settings {
		p := path.Root(setting.Name)
		var config, state attr.Value
		if d := req.Config.GetAttribute(ctx, p, &config); d.HasError() || config == nil || !config.IsNull() {
			continue
		}
		if d := req.State.GetAttribute(ctx, p, &state); d.HasError() || state == nil || state.IsNull() || state.IsUnknown() {
			continue
		}
		if configuredBefore(ctx, privateGetter(req.Private), setting.Name) {
			if setting.Clears {
				stored, err := state.ToTerraformValue(ctx)
				if err != nil {
					continue
				}
				empty, err := state.Type(ctx).ValueFromTerraform(ctx, tftypes.NewValue(stored.Type(), []tftypes.Value{}))
				if err != nil {
					continue
				}
				resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, p, empty)...)
			}
			continue
		}
		if !laterThan(ctx, req.Config, setting.After, state) {
			continue
		}
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, p, state)...)
	}
	if !resp.Diagnostics.HasError() {
		planStateWhenSame(req, resp)
	}
}

// sendUnsetAsStored adds to an update's body each setting no configuration set, as the object holds it
// now, so the update doesn't reset it. It reads the object again because the state may be older than a
// change made in the web app: a Pulumi update reads no live state.
func sendUnsetAsStored(ctx context.Context, client *Client, binding *apiBinding, vars map[string]string, req resource.UpdateRequest, settings []resentWhenUnset, body map[string]interface{}, diags *diag.Diagnostics) {
	var current map[string]interface{}
	for _, setting := range settings {
		p := path.Root(setting.Name)
		var config attr.Value
		if req.Config.GetAttribute(ctx, p, &config).HasError() || config == nil || !config.IsNull() || configuredBefore(ctx, req.Private, setting.Name) {
			continue
		}
		if current == nil {
			read, found, err := client.Get(ctx, binding, vars)
			if err != nil {
				addAPIError(diags, "reading the object before its update", err, req.Plan.Raw.Type())
				return
			}
			if !found {
				return // the body has the planned values
			}
			current = read
		}
		value, ok := current[setting.Name]
		if !ok || value == nil {
			continue
		}
		if s, isString := value.(string); isString && !laterThan(ctx, req.Config, setting.After, types.StringValue(s)) {
			delete(body, setting.Name)
			continue
		}
		body[setting.Name] = value
	}
}

// forgetCleared drops each of names the API returns empty from the configured record: there is nothing
// left to clear, and items added later in the web app aren't the configuration's. A configuration that
// still sets them plans an update, which records them again.
func forgetCleared(ctx context.Context, before privateGetter, after privateSetter, read map[string]interface{}, names ...string) {
	raw, d := before.GetKey(ctx, configuredKey)
	var configured []string
	if d.HasError() || len(raw) == 0 || json.Unmarshal(raw, &configured) != nil {
		return
	}
	kept := slices.DeleteFunc(slices.Clone(configured), func(name string) bool {
		items, ok := read[name].([]interface{})
		return ok && len(items) == 0 && slices.Contains(names, name)
	})
	if len(kept) == len(configured) {
		return
	}
	if raw, err := json.Marshal(kept); err == nil {
		after.SetKey(ctx, configuredKey, raw)
	}
}

// laterThan reports whether a time is still to come and later than each of the configured times in
// names, true without any. One the configuration leaves out isn't sent, so it is no limit, and one
// still unknown may be.
func laterThan(ctx context.Context, config tfsdk.Config, names []string, value attr.Value) bool {
	if len(names) == 0 {
		return true
	}
	s, ok := value.(types.String)
	if !ok {
		return false
	}
	at, err := time.Parse(time.RFC3339, s.ValueString())
	if err != nil || !at.After(time.Now()) {
		return false
	}
	for _, name := range names {
		var configured types.String
		if config.GetAttribute(ctx, path.Root(name), &configured).HasError() || configured.IsUnknown() {
			return false
		}
		if configured.IsNull() {
			continue
		}
		if earliest, ok := latestReading(configured.ValueString()); !ok || !at.After(earliest) {
			return false
		}
	}
	return true
}

// latestReading is a time as written. One without a UTC offset is read in a time zone the API picks, so
// it is the latest that time can be anywhere.
func latestReading(written string) (time.Time, bool) {
	if at, err := time.Parse(time.RFC3339, written); err == nil {
		return at, true
	}
	for _, layout := range []string{"2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02"} {
		if at, err := time.Parse(layout, written); err == nil {
			return at.Add(12 * time.Hour), true
		}
	}
	return time.Time{}, false
}

func emptyList(v tftypes.Value) bool {
	var items []tftypes.Value
	return v.IsKnown() && !v.IsNull() && v.As(&items) == nil && len(items) == 0
}

// requiredWhen is a field of a list's items that the API requires while a sibling of the item holds
// one of Values (an escalation policy step's action_type on a branching step). Allowed are the
// values the field takes, for the message that asks for it.
type requiredWhen struct {
	List    string
	Field   string
	Sibling string
	Values  []string
	Allowed []string
}

// planRequiredWhen plans a required field the configuration leaves out from the stored item at the
// same position, so a configuration written while the API still filled the field in (an imported
// object, one moved from a legacy provider) keeps applying and sends the stored value. The stored item
// must hold every value the configured item sets (a zone under either of its names). Anything else
// (a new item, or one reordered, inserted or removed before it) is refused naming the item, as the
// API would refuse the write: matching by content across positions would let an added near-copy
// take an old item's value.
func planRequiredWhen(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, rules ...requiredWhen) {
	if resp.Diagnostics.HasError() || resp.Plan.Raw.IsNull() || !req.Config.Raw.IsKnown() {
		return
	}
	// An unchanged object sends nothing.
	if !req.State.Raw.IsNull() && resp.Plan.Raw.Equal(req.State.Raw) {
		return
	}
	for _, rule := range rules {
		at := tftypes.NewAttributePath().WithAttributeName(rule.List)
		configured, planned := elementsAt(req.Config.Raw, at), elementsAt(resp.Plan.Raw, at)
		if configured == nil || len(configured) != len(planned) {
			continue
		}
		var stored []tftypes.Value
		if !req.State.Raw.IsNull() {
			stored = elementsAt(req.State.Raw, at)
		}
		changed := false
		items := append([]tftypes.Value{}, planned...)
		for index, item := range configured {
			var fields map[string]tftypes.Value
			if !item.IsKnown() || item.IsNull() || item.As(&fields) != nil {
				continue
			}
			value, sibling := fields[rule.Field], fields[rule.Sibling]
			var kind string
			if !value.IsKnown() || !value.IsNull() || !sibling.IsKnown() || sibling.IsNull() || sibling.As(&kind) != nil || !slices.Contains(rule.Values, kind) {
				continue
			}
			kept, found := storedValueAt(item, index, stored, rule.Field)
			if !found {
				p := path.Root(rule.List).AtListIndex(index).AtName(rule.Field)
				// No closing period: Pulumi's bridge appends its own sentence after the message.
				resp.Diagnostics.AddAttributeError(p, "Missing required argument",
					fmt.Sprintf("%s is required when %s is %s. Set it to %s", p, rule.Sibling, kind, orList(rule.Allowed)))
				continue
			}
			var plannedFields map[string]tftypes.Value
			if items[index].As(&plannedFields) != nil || plannedFields == nil {
				continue
			}
			plannedFields[rule.Field] = kept
			items[index] = tftypes.NewValue(items[index].Type(), plannedFields)
			changed = true
		}
		if !changed || resp.Diagnostics.HasError() {
			continue
		}
		list := tftypes.NewValue(elementsType(resp.Plan.Raw, at), items)
		updated, err := tftypes.Transform(resp.Plan.Raw, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
			if p.Equal(at) {
				return list, nil
			}
			return v, nil
		})
		if err == nil {
			resp.Plan.Raw = updated
		}
	}
}

// withRequiredFromPlan gives the request each required field planRequiredWhen planned from state,
// which the configuration leaves out and the request would otherwise leave out too.
func withRequiredFromPlan(config, plan tftypes.Value, rules ...requiredWhen) tftypes.Value {
	for _, rule := range rules {
		at := tftypes.NewAttributePath().WithAttributeName(rule.List)
		configured, planned := elementsAt(config, at), elementsAt(plan, at)
		if configured == nil || len(configured) != len(planned) {
			continue
		}
		items := append([]tftypes.Value{}, configured...)
		changed := false
		for index, item := range configured {
			var fields, plannedFields map[string]tftypes.Value
			if !item.IsKnown() || item.IsNull() || item.As(&fields) != nil || planned[index].As(&plannedFields) != nil || plannedFields == nil {
				continue
			}
			var kind string
			sibling := fields[rule.Sibling]
			if !sibling.IsKnown() || sibling.IsNull() || sibling.As(&kind) != nil || !slices.Contains(rule.Values, kind) {
				continue
			}
			if value, kept := fields[rule.Field], plannedFields[rule.Field]; value.IsKnown() && value.IsNull() && kept.IsKnown() && !kept.IsNull() {
				fields[rule.Field] = kept
				items[index] = tftypes.NewValue(item.Type(), fields)
				changed = true
			}
		}
		if !changed {
			continue
		}
		list := tftypes.NewValue(elementsType(config, at), items)
		if updated, err := tftypes.Transform(config, func(p *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
			if p.Equal(at) {
				return list, nil
			}
			return v, nil
		}); err == nil {
			config = updated
		}
	}
	return config
}

// storedValueAt is the field's value on the stored item at index, when that item holds every value
// the configured one sets.
func storedValueAt(configured tftypes.Value, index int, stored []tftypes.Value, field string) (tftypes.Value, bool) {
	if index >= len(stored) || !storedHolds(configured, stored[index], field) {
		return tftypes.Value{}, false
	}
	var fields map[string]tftypes.Value
	if stored[index].As(&fields) != nil {
		return tftypes.Value{}, false
	}
	value := fields[field]
	return value, value.IsKnown() && !value.IsNull()
}

// storedHolds is true when stored holds every value configured sets, skipping the named
// top-level field: a value the configuration leaves out matches anything, and one it doesn't know
// yet matches nothing.
func storedHolds(configured, stored tftypes.Value, skip string) bool {
	if !configured.IsKnown() {
		return false
	}
	if configured.IsNull() {
		return true
	}
	if !stored.IsKnown() || stored.IsNull() {
		return false
	}
	switch configured.Type().(type) {
	case tftypes.Object:
		var c, s map[string]tftypes.Value
		if configured.As(&c) != nil || stored.As(&s) != nil {
			return false
		}
		for name, value := range c {
			if name == skip {
				continue
			}
			if !storedHolds(value, s[name], "") {
				return false
			}
		}
		return true
	case tftypes.List, tftypes.Tuple, tftypes.Set:
		var c, s []tftypes.Value
		if configured.As(&c) != nil || stored.As(&s) != nil || len(c) != len(s) {
			return false
		}
		for index := range c {
			if !storedHolds(c[index], s[index], "") {
				return false
			}
		}
		return true
	case tftypes.Map:
		var c, s map[string]tftypes.Value
		if configured.As(&c) != nil || stored.As(&s) != nil || len(c) != len(s) {
			return false
		}
		for key, value := range c {
			if !storedHolds(value, s[key], "") {
				return false
			}
		}
		return true
	}
	if configured.Equal(stored) {
		return true
	}
	var a, b string
	return configured.Type().Is(tftypes.String) && configured.As(&a) == nil && stored.As(&b) == nil && sameSpelledValue(a, b)
}

// elementsAt is the known list at a top-level attribute path, or nil.
func elementsAt(v tftypes.Value, at *tftypes.AttributePath) []tftypes.Value {
	found, _, err := tftypes.WalkAttributePath(v, at)
	if err != nil {
		return nil
	}
	list, ok := found.(tftypes.Value)
	var items []tftypes.Value
	if !ok || !list.IsKnown() || list.IsNull() || list.As(&items) != nil {
		return nil
	}
	return items
}

func elementsType(v tftypes.Value, at *tftypes.AttributePath) tftypes.Type {
	found, _, _ := tftypes.WalkAttributePath(v, at)
	return found.(tftypes.Value).Type()
}

// orList joins values as a sentence lists them: a, b or c.
func orList(values []string) string {
	if len(values) < 2 {
		return strings.Join(values, "")
	}
	return strings.Join(values[:len(values)-1], ", ") + " or " + values[len(values)-1]
}

// respelled is true when a string in the configuration, at any depth (a zone in an escalation
// policy's steps), differs from the same place in state only in its spelling.
func respelled(config, state tftypes.Value) bool {
	found := false
	_ = tftypes.Walk(config, func(p *tftypes.AttributePath, v tftypes.Value) (bool, error) {
		if found || !v.IsKnown() || v.IsNull() || !v.Type().Is(tftypes.String) {
			return !found, nil
		}
		prior, _, err := tftypes.WalkAttributePath(state, p)
		if err != nil {
			return true, nil
		}
		s, ok := prior.(tftypes.Value)
		if !ok || !s.IsKnown() || s.IsNull() {
			return true, nil
		}
		var a, b string
		if v.As(&a) != nil || s.As(&b) != nil {
			return true, nil
		}
		found = a != b && sameSpelledValue(a, b)
		return !found, nil
	})
	return found
}

// sameTimeZone reports whether two spellings name one zone: a Rails name is read as the IANA ID
// Rails maps it to (ActiveSupport::TimeZone::MAPPING), and an IANA ID as itself.
func sameTimeZone(a, b string) bool {
	ianaOf := func(zone string) string {
		if iana, ok := railsTimeZones[zone]; ok {
			zone = iana
		}
		if iana, ok := legacyTimeZoneIDs[zone]; ok {
			return iana
		}
		return zone
	}
	return ianaOf(a) == ianaOf(b)
}

// legacyTimeZoneIDs are the tzdb IDs Rails 8.1 renamed, which the apps still take and store as the
// Rails name (uptime's RailsTimezoneNames::LEGACY_IANA_IDS), so a read returns the current ID.
var legacyTimeZoneIDs = map[string]string{
	"Europe/Kiev":     "Europe/Kyiv",
	"Asia/Rangoon":    "Asia/Yangon",
	"America/Godthab": "America/Nuuk",
}

// railsTimeZones is ActiveSupport::TimeZone::MAPPING (activesupport 8.1.3): each Rails time zone
// name and the IANA ID it stands for.
var railsTimeZones = map[string]string{
	"International Date Line West": "Etc/GMT+12",
	"Midway Island":                "Pacific/Midway",
	"American Samoa":               "Pacific/Pago_Pago",
	"Hawaii":                       "Pacific/Honolulu",
	"Alaska":                       "America/Juneau",
	"Pacific Time (US & Canada)":   "America/Los_Angeles",
	"Tijuana":                      "America/Tijuana",
	"Mountain Time (US & Canada)":  "America/Denver",
	"Arizona":                      "America/Phoenix",
	"Chihuahua":                    "America/Chihuahua",
	"Mazatlan":                     "America/Mazatlan",
	"Central Time (US & Canada)":   "America/Chicago",
	"Saskatchewan":                 "America/Regina",
	"Guadalajara":                  "America/Mexico_City",
	"Mexico City":                  "America/Mexico_City",
	"Monterrey":                    "America/Monterrey",
	"Central America":              "America/Guatemala",
	"Eastern Time (US & Canada)":   "America/New_York",
	"Indiana (East)":               "America/Indiana/Indianapolis",
	"Bogota":                       "America/Bogota",
	"Lima":                         "America/Lima",
	"Quito":                        "America/Lima",
	"Atlantic Time (Canada)":       "America/Halifax",
	"Caracas":                      "America/Caracas",
	"La Paz":                       "America/La_Paz",
	"Santiago":                     "America/Santiago",
	"Asuncion":                     "America/Asuncion",
	"Newfoundland":                 "America/St_Johns",
	"Brasilia":                     "America/Sao_Paulo",
	"Buenos Aires":                 "America/Argentina/Buenos_Aires",
	"Montevideo":                   "America/Montevideo",
	"Georgetown":                   "America/Guyana",
	"Puerto Rico":                  "America/Puerto_Rico",
	"Greenland":                    "America/Nuuk",
	"Mid-Atlantic":                 "Atlantic/South_Georgia",
	"Azores":                       "Atlantic/Azores",
	"Cape Verde Is.":               "Atlantic/Cape_Verde",
	"Dublin":                       "Europe/Dublin",
	"Edinburgh":                    "Europe/London",
	"Lisbon":                       "Europe/Lisbon",
	"London":                       "Europe/London",
	"Casablanca":                   "Africa/Casablanca",
	"Monrovia":                     "Africa/Monrovia",
	"UTC":                          "Etc/UTC",
	"Belgrade":                     "Europe/Belgrade",
	"Bratislava":                   "Europe/Bratislava",
	"Budapest":                     "Europe/Budapest",
	"Ljubljana":                    "Europe/Ljubljana",
	"Prague":                       "Europe/Prague",
	"Sarajevo":                     "Europe/Sarajevo",
	"Skopje":                       "Europe/Skopje",
	"Warsaw":                       "Europe/Warsaw",
	"Zagreb":                       "Europe/Zagreb",
	"Brussels":                     "Europe/Brussels",
	"Copenhagen":                   "Europe/Copenhagen",
	"Madrid":                       "Europe/Madrid",
	"Paris":                        "Europe/Paris",
	"Amsterdam":                    "Europe/Amsterdam",
	"Berlin":                       "Europe/Berlin",
	"Bern":                         "Europe/Zurich",
	"Zurich":                       "Europe/Zurich",
	"Rome":                         "Europe/Rome",
	"Stockholm":                    "Europe/Stockholm",
	"Vienna":                       "Europe/Vienna",
	"West Central Africa":          "Africa/Algiers",
	"Bucharest":                    "Europe/Bucharest",
	"Cairo":                        "Africa/Cairo",
	"Helsinki":                     "Europe/Helsinki",
	"Kyiv":                         "Europe/Kiev",
	"Riga":                         "Europe/Riga",
	"Sofia":                        "Europe/Sofia",
	"Tallinn":                      "Europe/Tallinn",
	"Vilnius":                      "Europe/Vilnius",
	"Athens":                       "Europe/Athens",
	"Istanbul":                     "Europe/Istanbul",
	"Minsk":                        "Europe/Minsk",
	"Jerusalem":                    "Asia/Jerusalem",
	"Harare":                       "Africa/Harare",
	"Pretoria":                     "Africa/Johannesburg",
	"Kaliningrad":                  "Europe/Kaliningrad",
	"Moscow":                       "Europe/Moscow",
	"St. Petersburg":               "Europe/Moscow",
	"Volgograd":                    "Europe/Volgograd",
	"Samara":                       "Europe/Samara",
	"Kuwait":                       "Asia/Kuwait",
	"Riyadh":                       "Asia/Riyadh",
	"Nairobi":                      "Africa/Nairobi",
	"Baghdad":                      "Asia/Baghdad",
	"Tehran":                       "Asia/Tehran",
	"Abu Dhabi":                    "Asia/Muscat",
	"Muscat":                       "Asia/Muscat",
	"Baku":                         "Asia/Baku",
	"Tbilisi":                      "Asia/Tbilisi",
	"Yerevan":                      "Asia/Yerevan",
	"Kabul":                        "Asia/Kabul",
	"Ekaterinburg":                 "Asia/Yekaterinburg",
	"Islamabad":                    "Asia/Karachi",
	"Karachi":                      "Asia/Karachi",
	"Tashkent":                     "Asia/Tashkent",
	"Chennai":                      "Asia/Kolkata",
	"Kolkata":                      "Asia/Kolkata",
	"Mumbai":                       "Asia/Kolkata",
	"New Delhi":                    "Asia/Kolkata",
	"Kathmandu":                    "Asia/Kathmandu",
	"Dhaka":                        "Asia/Dhaka",
	"Sri Jayawardenepura":          "Asia/Colombo",
	"Almaty":                       "Asia/Almaty",
	"Astana":                       "Asia/Almaty",
	"Novosibirsk":                  "Asia/Novosibirsk",
	"Rangoon":                      "Asia/Rangoon",
	"Bangkok":                      "Asia/Bangkok",
	"Hanoi":                        "Asia/Bangkok",
	"Jakarta":                      "Asia/Jakarta",
	"Krasnoyarsk":                  "Asia/Krasnoyarsk",
	"Beijing":                      "Asia/Shanghai",
	"Chongqing":                    "Asia/Chongqing",
	"Hong Kong":                    "Asia/Hong_Kong",
	"Urumqi":                       "Asia/Urumqi",
	"Kuala Lumpur":                 "Asia/Kuala_Lumpur",
	"Singapore":                    "Asia/Singapore",
	"Taipei":                       "Asia/Taipei",
	"Perth":                        "Australia/Perth",
	"Irkutsk":                      "Asia/Irkutsk",
	"Ulaanbaatar":                  "Asia/Ulaanbaatar",
	"Seoul":                        "Asia/Seoul",
	"Osaka":                        "Asia/Tokyo",
	"Sapporo":                      "Asia/Tokyo",
	"Tokyo":                        "Asia/Tokyo",
	"Yakutsk":                      "Asia/Yakutsk",
	"Darwin":                       "Australia/Darwin",
	"Adelaide":                     "Australia/Adelaide",
	"Canberra":                     "Australia/Canberra",
	"Melbourne":                    "Australia/Melbourne",
	"Sydney":                       "Australia/Sydney",
	"Brisbane":                     "Australia/Brisbane",
	"Hobart":                       "Australia/Hobart",
	"Vladivostok":                  "Asia/Vladivostok",
	"Guam":                         "Pacific/Guam",
	"Port Moresby":                 "Pacific/Port_Moresby",
	"Magadan":                      "Asia/Magadan",
	"Srednekolymsk":                "Asia/Srednekolymsk",
	"Solomon Is.":                  "Pacific/Guadalcanal",
	"New Caledonia":                "Pacific/Noumea",
	"Fiji":                         "Pacific/Fiji",
	"Kamchatka":                    "Asia/Kamchatka",
	"Marshall Is.":                 "Pacific/Majuro",
	"Auckland":                     "Pacific/Auckland",
	"Wellington":                   "Pacific/Auckland",
	"Nuku'alofa":                   "Pacific/Tongatapu",
	"Tokelau Is.":                  "Pacific/Fakaofo",
	"Chatham Is.":                  "Pacific/Chatham",
	"Samoa":                        "Pacific/Apia",
}

// supersetRead refreshes a list the API reads back with more than was written: a source joins the
// whole connected set of each source it lists, so the read can hold others too. While the read holds
// every prior item, the prior value stays, so neither the extra items nor their order plan a change.
// A prior item missing from the read leaves only the prior items the read still holds, so the plan
// adds the missing one back without listing the extra items as removed, which an update can't do.
// An empty prior value stays only while the read is empty, since an empty list means no items at all.
func supersetRead[T interface {
	attr.Value
	Elements() []attr.Value
}](prior, read T) T {
	if prior.IsNull() || prior.IsUnknown() || len(prior.Elements()) == 0 {
		return read
	}
	missing := false
	for _, want := range prior.Elements() {
		if !holdsValue(read.Elements(), want) {
			missing = true
			break
		}
	}
	if !missing {
		return prior
	}
	if len(read.Elements()) == 0 {
		return read
	}
	kept := []attr.Value{}
	for _, want := range prior.Elements() {
		if holdsValue(read.Elements(), want) {
			kept = append(kept, want)
		}
	}
	var out attr.Value
	switch v := any(read).(type) {
	case types.List:
		out = types.ListValueMust(v.ElementType(context.Background()), kept)
	case types.Set:
		out = types.SetValueMust(v.ElementType(context.Background()), kept)
	default:
		return read
	}
	return out.(T)
}

func holdsValue(values []attr.Value, want attr.Value) bool {
	for _, got := range values {
		if want.Equal(got) {
			return true
		}
	}
	return false
}

// configuredBefore reports whether the last apply configured name (rememberConfigured's record). A
// list the API reads back with more than was written (supersetRead) compares the read with the
// configured list only then: unset, state is the API's whole list, so a refresh reads it all.
func configuredBefore(ctx context.Context, private privateGetter, name string) bool {
	return recordedIn(ctx, private, configuredKey, name)
}

// recordedIn reports whether the list of names a private state key holds has name.
func recordedIn(ctx context.Context, private privateGetter, key, name string) bool {
	if private == nil {
		return false
	}
	raw, d := private.GetKey(ctx, key)
	if d.HasError() || len(raw) == 0 {
		return false
	}
	var applied []string
	if json.Unmarshal(raw, &applied) != nil {
		return false
	}
	for _, n := range applied {
		if n == name {
			return true
		}
	}
	return false
}

// warnSupersetRemoval warns, for each of names whose configured list drops an item state holds, that
// Better Stack keeps it: an update only adds to the list (a source keeps every connection it has), so
// the plan would show the item gone while it stays. An empty list removes them all.
func warnSupersetRemoval(ctx context.Context, resourceType string, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, names []string) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	for _, name := range names {
		var config, state attr.Value
		if d := req.Config.GetAttribute(ctx, path.Root(name), &config); d.HasError() || config == nil || config.IsNull() || config.IsUnknown() {
			continue
		}
		if d := req.State.GetAttribute(ctx, path.Root(name), &state); d.HasError() || state == nil || state.IsNull() || state.IsUnknown() {
			continue
		}
		configured, ok1 := config.(interface{ Elements() []attr.Value })
		stored, ok2 := state.(interface{ Elements() []attr.Value })
		if !ok1 || !ok2 || len(configured.Elements()) == 0 {
			continue
		}
		dropped := false
		for _, item := range stored.Elements() {
			if !holdsValue(configured.Elements(), item) {
				dropped = true
				break
			}
		}
		if !dropped {
			continue
		}
		p := path.Root(name)
		if pulumiNames != nil {
			resp.Diagnostics.AddWarning("", "Taking items out of "+pulumiNames(resourceType, p)+" doesn't remove them in Better Stack: an update only adds to it. Set it to an empty list to remove them all, then list the ones to keep.")
			continue
		}
		resp.Diagnostics.AddAttributeWarning(p, "Taking items out of "+name+" doesn't remove them",
			"An update only adds to "+name+", so Better Stack keeps the items this configuration no longer lists. Set it to [] and apply to remove them all, then list the ones to keep.")
	}
}

// vrlBody is a VRL program without surrounding whitespace and its closing `.` line.
func vrlBody(program string) string {
	body := strings.TrimSpace(program)
	if body == "." {
		return ""
	}
	return strings.TrimSpace(strings.TrimSuffix(body, "\n."))
}

// addAPIError shows every sentence of an API failure. One that names a top-level attribute of
// schema (the object type of the plan, state or config at hand; wire keys are attribute names)
// lands on that attribute, so Terraform points at the offending line. The rest, such as a record-
// level message or a nested key, stay together in one resource-level error. A failure with no
// per-attribute sentence stays a single resource-level error carrying the request and message.
func addAPIError(diags *diag.Diagnostics, summary string, err error, schema tftypes.Type) {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		diags.AddError(summary, err.Error())
		return
	}
	entries := apiErr.Entries()
	if len(entries) == 0 {
		diags.AddError(summary, err.Error())
		return
	}
	attrs := map[string]tftypes.Type{}
	if obj, ok := schema.(tftypes.Object); ok {
		attrs = obj.AttributeTypes
	}
	var rest []string
	for _, entry := range entries {
		if at, ok := attributePath(attrs, entry.Attr); ok {
			text := entry.Text
			if entry.OnAttr != "" {
				text = entry.OnAttr
			}
			diags.AddAttributeError(at, summary, text)
			continue
		}
		rest = append(rest, entry.Text)
	}
	if len(rest) > 0 {
		diags.AddError(summary, strings.Join(rest, "\n"))
	}
}

// attributePath finds the attribute a wire key names: a top-level attribute, or one nested in
// object attributes by a dotted key such as "configuration.services_options".
func attributePath(attrs map[string]tftypes.Type, key string) (path.Path, bool) {
	if key == "" {
		return path.Empty(), false
	}
	names := strings.Split(key, ".")
	at := path.Root(names[0])
	t, ok := attrs[names[0]]
	if !ok {
		return at, false
	}
	for _, name := range names[1:] {
		obj, isObj := t.(tftypes.Object)
		if !isObj {
			return at, false
		}
		if t, ok = obj.AttributeTypes[name]; !ok {
			return at, false
		}
		at = at.AtName(name)
	}
	return at, true
}

// --- API warnings -------------------------------------------------------------------------------

type apiWarningsKey struct{}

type apiWarnings struct {
	diags *diag.Diagnostics
	doing string
}

// withAPIWarnings makes each API call under ctx report the warnings its answer carries: the API took
// the write and still has something to say about it.
func withAPIWarnings(ctx context.Context, diags *diag.Diagnostics, doing string) context.Context {
	return context.WithValue(ctx, apiWarningsKey{}, &apiWarnings{diags: diags, doing: doing})
}

// Terraform prints warnings with the same summary once, with a count of the others. The API's
// sentence is the summary, so two different sentences in one apply are both shown.
func reportAPIWarnings(ctx context.Context, doc interface{}) {
	sink, _ := ctx.Value(apiWarningsKey{}).(*apiWarnings)
	root, _ := doc.(map[string]interface{})
	if sink == nil || root == nil {
		return
	}
	items, _ := root["warnings"].([]interface{})
	for _, item := range items {
		text, ok := item.(string)
		if !ok {
			continue
		}
		if pulumiNames != nil {
			// The bridge prints a warning's detail before its summary: one sentence reads right.
			sink.diags.AddWarning("", "Better Stack warned while "+sink.doing+": "+text)
		} else {
			sink.diags.AddWarning(text, "Better Stack answered with this warning while "+sink.doing+".")
		}
	}
}

// --- overlap check ------------------------------------------------------------------------------

// gridPlace is where one object sits on a grid it shares with others.
type gridPlace struct {
	noun, name string
	x, y, w, h int64
}

func (p gridPlace) overlaps(o gridPlace) bool {
	return p.x < o.x+o.w && o.x < p.x+p.w && p.y < o.y+o.h && o.y < p.y+p.h
}

// label names the object in a sentence, by its place when it has no name.
func (p gridPlace) label() string {
	if p.name == "" {
		return fmt.Sprintf("the %s at x=%d y=%d", p.noun, p.x, p.y)
	}
	return fmt.Sprintf("%s %q", p.noun, p.name)
}

// placeRows lists places one per row, in columns padded to the widest value:
//
//	x=0  y=7     6x4   "CPU usage"
//	x=11 y=2900  1x50  "Memory usage"
//	x=0  y=118  12x1   section "Hosts"
//
// A row says what its object is only when that differs from the first row's object.
func placeRows(places []gridPlace) string {
	kind := func(p gridPlace) string {
		words := strings.Fields(p.noun)
		return words[len(words)-1]
	}
	var xWidth, yWidth, wWidth, hWidth int
	for _, p := range places {
		xWidth = max(xWidth, len(fmt.Sprintf("x=%d", p.x)))
		yWidth = max(yWidth, len(fmt.Sprintf("y=%d", p.y)))
		wWidth = max(wWidth, len(fmt.Sprint(p.w)))
		hWidth = max(hWidth, len(fmt.Sprint(p.h)))
	}
	var rows strings.Builder
	for _, p := range places {
		name := "(no name)"
		if p.name != "" {
			name = fmt.Sprintf("%q", p.name)
		}
		if kind(p) != kind(places[0]) {
			name = kind(p) + " " + name
		}
		fmt.Fprintf(&rows, "  %-*s %-*s  %*dx%-*d  %s\n", xWidth, fmt.Sprintf("x=%d", p.x), yWidth, fmt.Sprintf("y=%d", p.y), wWidth, p.w, hWidth, p.h, name)
	}
	return rows.String()
}

// plannedPlaces holds the place each object of this run is planned at, by grid and then by object,
// and the overlaps already returned. Terraform plans every resource of a run in this one process,
// each once. The Pulumi bridge plans an object more than once, and a pair is still one finding.
var plannedPlaces = struct {
	sync.Mutex
	byGrid   map[string]map[string]gridPlace
	returned map[string]bool
}{byGrid: map[string]map[string]gridPlace{}, returned: map[string]bool{}}

// planPlace records the place an object is planned at, or with no place that it has none, and
// returns the places planned before it on the same grid that it overlaps. An overlap of two objects
// at their two places is returned once, when the second of them is planned, however often either
// is planned again.
func planPlace(grid, object string, place *gridPlace) []gridPlace {
	plannedPlaces.Lock()
	defer plannedPlaces.Unlock()
	if place == nil {
		delete(plannedPlaces.byGrid[grid], object)
		return nil
	}
	if plannedPlaces.byGrid[grid] == nil {
		plannedPlaces.byGrid[grid] = map[string]gridPlace{}
	}
	var overlapped []gridPlace
	for other, planned := range plannedPlaces.byGrid[grid] {
		if other == object || !place.overlaps(planned) {
			continue
		}
		pair := []string{fmt.Sprintf("%s at %d,%d,%d,%d", object, place.x, place.y, place.w, place.h), fmt.Sprintf("%s at %d,%d,%d,%d", other, planned.x, planned.y, planned.w, planned.h)}
		sort.Strings(pair)
		if finding := grid + ": " + strings.Join(pair, " and "); !plannedPlaces.returned[finding] {
			plannedPlaces.returned[finding] = true
			overlapped = append(overlapped, planned)
		}
	}
	sort.Slice(overlapped, func(i, j int) bool {
		a, b := overlapped[i], overlapped[j]
		if a.y != b.y {
			return a.y < b.y
		}
		if a.x != b.x {
			return a.x < b.x
		}
		return a.label() < b.label()
	})
	plannedPlaces.byGrid[grid][object] = *place
	return overlapped
}

// settlePlace records the place a created object got under its id. An object planned at that place
// was compared then, and only moves to its id. One whose place the API picked is compared now.
func settlePlace(grid, planned, object string, place gridPlace) []gridPlace {
	plannedPlaces.Lock()
	_, compared := plannedPlaces.byGrid[grid][planned]
	delete(plannedPlaces.byGrid[grid], planned)
	plannedPlaces.Unlock()
	overlapped := planPlace(grid, object, &place)
	if compared {
		return nil
	}
	return overlapped
}

// readPlace reads an object's grid, id and place from a plan or a state. The place is known only
// when the grid's id and every part of the place are. fixed holds what an object has no attribute
// for, such as the width of one that always spans the grid.
func readPlace(ctx context.Context, get func(context.Context, path.Path, interface{}) diag.Diagnostics, diags *diag.Diagnostics, noun, within, label string, fixed map[string]int64) (grid, id types.String, place gridPlace, known bool) {
	var name types.String
	diags.Append(get(ctx, path.Root("id"), &id)...)
	diags.Append(get(ctx, path.Root(within), &grid)...)
	diags.Append(get(ctx, path.Root(label), &name)...)
	if diags.HasError() || grid.IsNull() || grid.IsUnknown() {
		return grid, id, place, false
	}
	for _, part := range []struct {
		attribute string
		target    *int64
	}{{"x", &place.x}, {"y", &place.y}, {"w", &place.w}, {"h", &place.h}} {
		if value, ok := fixed[part.attribute]; ok {
			*part.target = value
			continue
		}
		var value types.Int64
		diags.Append(get(ctx, path.Root(part.attribute), &value)...)
		if diags.HasError() || value.IsNull() || value.IsUnknown() {
			return grid, id, place, false
		}
		*part.target = value.ValueInt64()
	}
	place.noun = noun
	if !name.IsNull() && !name.IsUnknown() {
		place.name = name.ValueString()
	}
	return grid, id, place, true
}

// addOverlapWarnings adds one warning for an object and all it overlaps: the object's place, then
// the places it overlaps, then consequence.
func addOverlapWarnings(diags *diag.Diagnostics, place gridPlace, overlapped []gridPlace, consequence string) {
	if len(overlapped) == 0 {
		return
	}
	summary := strings.ToUpper(place.label()[:1]) + place.label()[1:] + " overlaps " + overlapped[0].label()
	if len(overlapped) > 1 {
		summary = strings.ToUpper(place.label()[:1]) + place.label()[1:] + fmt.Sprintf(" overlaps %d other objects", len(overlapped))
	}
	detail := placeRows(append([]gridPlace{place}, overlapped...)) + "\n" + consequence
	if pulumiNames != nil {
		// The bridge prints a warning's detail before its summary: one text reads right.
		diags.AddWarning("", summary+"\n\n"+detail)
	} else {
		diags.AddWarning(summary, detail)
	}
}

// warnPlannedOverlap warns when the object is planned onto another object of the configuration on
// the same grid. The API judges each write against the layout of that moment, which an apply is
// still changing, so the plan is compared here. A grid whose id isn't known yet is checked when the
// apply plans the object again, and a place the API picks when the object is created
// (warnCreatedOverlap).
func warnPlannedOverlap(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, noun, within, label, consequence string, fixed map[string]int64) {
	if resp.Diagnostics.HasError() {
		return
	}
	if req.Plan.Raw.IsNull() {
		var id, grid types.String
		resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &id)...)
		resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root(within), &grid)...)
		if !resp.Diagnostics.HasError() {
			planPlace(within+"/"+grid.ValueString(), noun+"/"+id.ValueString(), nil)
		}
		return
	}
	grid, id, place, known := readPlace(ctx, resp.Plan.GetAttribute, &resp.Diagnostics, noun, within, label, fixed)
	if resp.Diagnostics.HasError() || grid.IsNull() || grid.IsUnknown() {
		return
	}
	// An object that is created or replaced has no id yet: its configuration tells it from the others.
	object := noun + "/" + req.Config.Raw.String()
	if !id.IsNull() && !id.IsUnknown() {
		object = noun + "/" + id.ValueString()
	}
	if !known {
		planPlace(within+"/"+grid.ValueString(), object, nil)
		return
	}
	addOverlapWarnings(&resp.Diagnostics, place, planPlace(within+"/"+grid.ValueString(), object, &place), consequence)
}

// warnCreatedOverlap records the place a created object got, and warns when the API picked that
// place and an object of the configuration was then put onto it.
func warnCreatedOverlap(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse, noun, within, label, consequence string, fixed map[string]int64) {
	if resp.Diagnostics.HasError() || resp.State.Raw.IsNull() {
		return
	}
	grid, id, place, known := readPlace(ctx, resp.State.GetAttribute, &resp.Diagnostics, noun, within, label, fixed)
	if !known || id.IsNull() || id.IsUnknown() {
		return
	}
	addOverlapWarnings(&resp.Diagnostics, place, settlePlace(within+"/"+grid.ValueString(), noun+"/"+req.Config.Raw.String(), noun+"/"+id.ValueString(), place), consequence)
}

// --- replacement warnings ---------------------------------------------------------------------

// protectedLabel reads deletion_protection from prior state: ok is true only while it is on, and
// label names the object (`the source "prod-logs"`, or `"prod-logs"` without a noun) by its name
// where it has one.
// sameAliasedValue reports whether two spellings read back as the same value, by the schema's
// aliases table (accepted spelling -> value it reads back as).
func sameAliasedValue(aliases map[string]string, a, b string) bool {
	canonical := func(v string) string {
		if to, ok := aliases[v]; ok {
			return to
		}
		return v
	}
	return canonical(a) == canonical(b)
}

// aliasedValue refreshes a string the API reads back in its own spelling (`GET` as `get`): when the
// API's value and the prior value are one value by the aliases table, the prior value stays, so a
// refresh never plans a change the user didn't make.
func aliasedValue(aliases map[string]string, prior types.String, v string) types.String {
	if !prior.IsNull() && !prior.IsUnknown() && sameAliasedValue(aliases, prior.ValueString(), v) {
		return prior
	}
	return types.StringValue(v)
}

// keepAliasedItems keeps a configured string in a list of objects without ids that the API reads back
// in another spelling (a retired variable type read back as its successor), as aliasedValue does for a
// top-level string. Each item is paired with the prior item of the same key (a variable's name), or,
// when the list has no key, with the prior item at its position.
func keepAliasedItems(prior []attr.Value, items []types.Object, key string, aliases map[string]map[string]string) []types.Object {
	keyOf := func(o types.Object) (string, bool) {
		v, ok := o.Attributes()[key].(types.String)
		if !ok || v.IsNull() || v.IsUnknown() {
			return "", false
		}
		return v.ValueString(), true
	}
	byKey := map[string]types.Object{}
	if key != "" {
		for _, p := range prior {
			if o, ok := p.(types.Object); ok && !o.IsNull() && !o.IsUnknown() {
				if k, ok := keyOf(o); ok {
					byKey[k] = o
				}
			}
		}
	}
	for i, item := range items {
		if item.IsNull() || item.IsUnknown() {
			continue
		}
		var before types.Object
		if key != "" {
			k, ok := keyOf(item)
			if !ok {
				continue
			}
			if before, ok = byKey[k]; !ok {
				continue
			}
		} else {
			if i >= len(prior) {
				break
			}
			o, ok := prior[i].(types.Object)
			if !ok || o.IsNull() || o.IsUnknown() {
				continue
			}
			before = o
		}
		attrs, changed := item.Attributes(), false
		for name, table := range aliases {
			was, wasString := before.Attributes()[name].(types.String)
			now, nowString := attrs[name].(types.String)
			if !wasString || !nowString || now.IsNull() || now.IsUnknown() {
				continue
			}
			if kept := aliasedValue(table, was, now.ValueString()); !kept.Equal(now) {
				if !changed {
					copied := make(map[string]attr.Value, len(attrs))
					for k, v := range attrs {
						copied[k] = v
					}
					attrs, changed = copied, true
				}
				attrs[name] = kept
			}
		}
		if changed {
			if obj, diags := types.ObjectValue(item.AttributeTypes(context.Background()), attrs); !diags.HasError() {
				items[i] = obj
			}
		}
	}
	return items
}

func protectedLabel(ctx context.Context, state tfsdk.State, noun string) (label string, ok bool) {
	if state.Schema == nil || state.Raw.IsNull() {
		return "", false
	}
	var protected types.Bool
	if diags := state.GetAttribute(ctx, path.Root("deletion_protection"), &protected); diags.HasError() || !protected.ValueBool() {
		return "", false
	}
	// The object is named as its UI names it: its name, or the attribute that stands for one (a
	// monitor's pronounceable_name, a status page's company_name). An object with none is named by its
	// id when that is a key people know it by (an e-mail).
	var name types.String
	for _, attr := range []string{"name", "pronounceable_name", "company_name"} {
		var v types.String
		if diags := state.GetAttribute(ctx, path.Root(attr), &v); !diags.HasError() && v.ValueString() != "" {
			name = v
			break
		}
	}
	if name.ValueString() == "" {
		var id types.String
		if diags := state.GetAttribute(ctx, path.Root("id"), &id); !diags.HasError() && strings.Contains(id.ValueString(), "@") {
			name = id
		}
	}
	if name.ValueString() != "" {
		if noun == "" {
			return fmt.Sprintf("%q", name.ValueString()), true
		}
		return fmt.Sprintf("%s %q", noun, name.ValueString()), true
	}
	if noun == "" {
		return "this object", true
	}
	return noun, true
}

// protectedMessage is the refusal people see when a plan would destroy a protected object, by a
// destroy, a removed resource or a replacement: one sentence, in the words of each tool's users.
func protectedMessage(label string) string {
	if pulumiNames != nil {
		return "This update destroys " + label + " which is an irreversible action. Set deletionProtection to false (DeletionProtection in Go and C#, deletion_protection in Python) and run pulumi up to allow destroying it."
	}
	return "This plan destroys " + label + " which is an irreversible action. Set deletion_protection = false and apply to allow destroying it."
}

// pulumiNames is set when the Pulumi bridge builds this provider (shim.NewForPulumi): it spells a
// resource type's attribute path as a Pulumi program writes it (ipAllowlists, not ip_allowlist).
// One plugin process serves one tool, so the messages below speak that tool's terms: what its
// replacement does first, and the fixes its users have.
var pulumiNames func(resourceType string, p path.Path) string

// UsePulumiMessages switches the plan's replacement and deletion-protection messages to Pulumi's.
func UsePulumiMessages(names func(resourceType string, p path.Path) string) { pulumiNames = names }

// pulumiSchemaDocs rewrites a schema's attribute descriptions for Pulumi, where the bridge reads
// them (QuoteAPIValues says why). Every attribute type has a Description field and nested ones an
// Attributes map, directly or under NestedObject, so one reflective walk covers resources and data
// sources alike.
// pulumiDescriptionEdit, set by the Pulumi provider, rewrites the Terraform-only sentences of a
// description before its values are quoted.
var pulumiDescriptionEdit func(string) string

// pulumiDeletesFirst names the resource types Pulumi replaces by deleting first (DeleteBeforeReplace),
// so the replacement warning says the order Pulumi really uses.
var pulumiDeletesFirst = map[string]bool{}

// SetPulumiDeletesFirst installs pulumiDeletesFirst.
func SetPulumiDeletesFirst(types []string) {
	for _, t := range types {
		pulumiDeletesFirst[t] = true
	}
}

// SetPulumiDescriptionEdit installs pulumiDescriptionEdit.
func SetPulumiDescriptionEdit(edit func(string) string) { pulumiDescriptionEdit = edit }

func pulumiSchemaDocs[A any](attrs map[string]A) {
	if pulumiNames == nil {
		return
	}
	names := map[string]bool{}
	collectAttributeNames(reflect.ValueOf(attrs), names)
	rewriteDescriptions(reflect.ValueOf(attrs), names)
}

func nestedAttributes(v reflect.Value) (reflect.Value, bool) {
	if f := v.FieldByName("Attributes"); f.IsValid() && f.Kind() == reflect.Map {
		return f, true
	}
	if n := v.FieldByName("NestedObject"); n.IsValid() {
		if f := n.FieldByName("Attributes"); f.IsValid() && f.Kind() == reflect.Map {
			return f, true
		}
	}
	return reflect.Value{}, false
}

func collectAttributeNames(attrs reflect.Value, names map[string]bool) {
	for _, key := range attrs.MapKeys() {
		names[key.String()] = true
		if nested, ok := nestedAttributes(attrs.MapIndex(key).Elem()); ok {
			collectAttributeNames(nested, names)
		}
	}
}

func rewriteDescriptions(attrs reflect.Value, names map[string]bool) {
	for _, key := range attrs.MapKeys() {
		v := attrs.MapIndex(key).Elem()
		attr := reflect.New(v.Type()).Elem()
		attr.Set(v)
		// The bridge reads MarkdownDescription where there is one, so both get the same rewrite.
		for _, field := range []string{"Description", "MarkdownDescription"} {
			if d := attr.FieldByName(field); d.IsValid() && d.Kind() == reflect.String && d.String() != "" {
				text := d.String()
				if pulumiDescriptionEdit != nil {
					text = pulumiDescriptionEdit(text)
				}
				d.SetString(QuoteDescriptionValues(text, names))
			}
		}
		if nested, ok := nestedAttributes(attr); ok {
			rewriteDescriptions(nested, names)
		}
		attrs.SetMapIndex(key, attr)
	}
}

// The bridge renames a lowercase word in backticks, and a snake_case word in double quotes, as if
// it were a property: `react_errors` reads reactErrors in TypeScript and Go, `europe` reads Europe
// in C#. Right for an attribute, wrong for a value the API takes, which Terraform's text writes in
// backticks too.
var (
	backtickedWord    = regexp.MustCompile("`([0-9a-z]+(?:_[0-9a-z]+)*)`")
	doubleQuotedSnake = regexp.MustCompile(`"([0-9a-z]+(?:_[0-9a-z]+)+)"`)
	codeFence         = regexp.MustCompile("(?ms)^```.*?^```[^\n]*$")
)

// QuoteAPIValues writes Markdown for the Pulumi bridge: a word that isn't one of names goes in
// single quotes, and true, false and null go bare. Code blocks are left alone. On an attribute line
// of a docs page it escapes a quoted value's underscores: the bridge's Markdown pass otherwise
// pairs them across a list of values ('react_errors', 'vue_errors' became 'react*errors', ...).
func QuoteAPIValues(md string, names map[string]bool) string { return quoteAPIValues(md, names, true) }

// QuoteDescriptionValues quotes a schema description's values without escaping them: no Markdown
// pass reads a description, so an escape would reach every SDK's docs as a backslash.
func QuoteDescriptionValues(md string, names map[string]bool) string {
	return quoteAPIValues(md, names, false)
}

func quoteAPIValues(md string, names map[string]bool, escape bool) string {
	var b strings.Builder
	last := 0
	for _, loc := range codeFence.FindAllStringIndex(md, -1) {
		b.WriteString(quoteProse(md[last:loc[0]], names, escape))
		b.WriteString(md[loc[0]:loc[1]])
		last = loc[1]
	}
	b.WriteString(quoteProse(md[last:], names, escape))
	return b.String()
}

// valueList is a run of text that lists only values, whatever their spelling: a monitor's
// "Valid values: `status`, `keyword`" names its monitor_type values, not its status attribute.
var valueList = regexp.MustCompile("Valid values: [^\n]*?\\.(?:\\s|$)|Defaults to `[^`]*`")

func quoteProse(text string, names map[string]bool, escape bool) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = valueList.ReplaceAllStringFunc(line, func(list string) string { return quoteLine(list, nil, escape && strings.HasPrefix(lines[i], "- `")) })
		lines[i] = quoteLine(line, names, escape && strings.HasPrefix(line, "- `"))
	}
	return strings.Join(lines, "\n")
}

func quoteLine(line string, names map[string]bool, attrLine bool) string {
	for _, re := range []*regexp.Regexp{backtickedWord, doubleQuotedSnake} {
		var b strings.Builder
		last := 0
		for _, loc := range re.FindAllStringSubmatchIndex(line, -1) {
			b.WriteString(line[last:loc[0]])
			m, word := line[loc[0]:loc[1]], line[loc[2]:loc[3]]
			// Markdown keeps a code span's text as written, so an escape inside one would show.
			inCode := strings.Count(line[:loc[0]], "`")%2 == 1
			switch {
			case names[word]:
				b.WriteString(m)
			case word == "true" || word == "false" || word == "null":
				b.WriteString(word)
			case attrLine && !inCode:
				b.WriteString("'" + strings.ReplaceAll(word, "_", `\_`) + "'")
			default:
				b.WriteString("'" + word + "'")
			}
			last = loc[1]
		}
		b.WriteString(line[last:])
		line = b.String()
	}
	return line
}

// refuseProtectedDestroy fails a plan that destroys an object whose state has
// deletion_protection = true. The API refuses that delete as well, but only once the apply is
// under way, after the plan's other changes have been made. Protection is turned off by its own
// apply first, as with Google's and AWS's databases. A replacement is refused per attribute, in
// refuseProtectedReplace, because a resource's ModifyPlan isn't told which attributes force one.
func refuseProtectedDestroy(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, noun string) {
	if !req.Plan.Raw.IsNull() {
		return
	}
	if label, ok := protectedLabel(ctx, req.State, noun); ok {
		addProtectedError(&resp.Diagnostics, "Deletion protection is on for "+label, label)
	}
}

// refuseUnnamedTeam fails the plan of an object that is in another team than the provider's while
// its configuration names no team_id. Unset, the plan keeps the team the object was read in, but a
// replacement or a re-creation plans with no prior state, so it would create the object in the
// provider's team and delete it from its own. Naming the team keeps both in place.
func refuseUnnamedTeam(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, client *Client, noun string) {
	if req.Plan.Raw.IsNull() || req.State.Raw.IsNull() || client == nil {
		return
	}
	provider := client.tenants["team_id"]
	var configured, current types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("team_id"), &configured)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("team_id"), &current)...)
	if provider == "" || !configured.IsNull() || current.IsNull() || current.IsUnknown() || current.ValueString() == "" || current.ValueString() == provider {
		return
	}
	resp.Diagnostics.AddAttributeError(path.Root("team_id"), "The "+noun+" is in another team than the provider's",
		fmt.Sprintf("It is in team %s, and the provider's team_id is %s. Set team_id = %q on it, so that a replacement or a re-creation stays in team %s instead of moving to %s.", current.ValueString(), provider, current.ValueString(), current.ValueString(), provider))
}

// teamOfParent answers the team a create names when the API puts the new object in the team of another
// one (a volume in its server's), whatever the provider's team is. A configured team that isn't that
// one is refused before anything is created.
func teamOfParent(ctx context.Context, client *Client, parent *apiBinding, field, noun string, id, configured types.String, diags *diag.Diagnostics) types.String {
	out, found, err := client.Get(ctx, parent, map[string]string{"id": id.ValueString()})
	if err != nil {
		diags.AddAttributeError(path.Root(field), "reading the "+noun+"'s team", err.Error())
		return configured
	}
	if !found {
		diags.AddAttributeError(path.Root(field), "The "+noun+" wasn't found", fmt.Sprintf("No %s with the ID %s exists, or the API token can't read it.", noun, id.ValueString()))
		return configured
	}
	team, _ := out["team_id"].(string)
	if team == "" {
		diags.AddAttributeError(path.Root(field), "The "+noun+"'s team is unknown", "The API's answer has no team_id.")
		return configured
	}
	if !configured.IsNull() && !configured.IsUnknown() && configured.ValueString() != team {
		diags.AddAttributeError(path.Root("team_id"), "The "+noun+" is in another team",
			fmt.Sprintf("The %s is in team %s, and the configuration sets team_id to %s. Set it to %q, or remove it.", noun, team, configured.ValueString(), team))
	}
	return types.StringValue(team)
}

// refuseMissingTeam fails the plan of an object the API creates in the team its request names, when
// neither the configuration nor the provider names one. Found during the apply, a replacement would have
// deleted the object already. An object that exists is refused too: its next replacement would need the team.
// A provider team known only after apply counts as named for a new object. An existing one could move to it
// in a replacement, so its configuration names the team.
func refuseMissingTeam(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, client *Client, noun string) {
	if req.Plan.Raw.IsNull() || client == nil || client.tenants["team_id"] != "" {
		return
	}
	var configured, current types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("team_id"), &configured)...)
	if !configured.IsNull() {
		return
	}
	if !client.unknownTeam {
		resp.Diagnostics.AddAttributeError(path.Root("team_id"), "The "+noun+" needs a team",
			"Set team_id on it, or on the provider, to the ID of a team, such as t123.")
		return
	}
	if req.State.Raw.IsNull() {
		return
	}
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("team_id"), &current)...)
	if current.ValueString() == "" {
		return
	}
	resp.Diagnostics.AddAttributeError(path.Root("team_id"), "The "+noun+" could move to another team",
		fmt.Sprintf("It is in team %s, and the provider's team_id is known only after apply. Set team_id = %q on it, so that a replacement or a re-creation stays in team %s.", current.ValueString(), current.ValueString(), current.ValueString()))
}

// checkTeamOfParent refuses at plan what teamOfParent would refuse during the create. Terraform plans a
// replacement's create with no prior state, so it is refused here before its delete runs (a volume attached
// to a server in another team since, whose team_id names its own). A parent not created yet is checked
// during the apply.
func checkTeamOfParent(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, client *Client, parent *apiBinding, field, noun string) {
	if req.Plan.Raw.IsNull() || !req.State.Raw.IsNull() || client == nil {
		return
	}
	var id, configured types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root(field), &id)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("team_id"), &configured)...)
	if resp.Diagnostics.HasError() || id.IsNull() || id.IsUnknown() {
		return
	}
	teamOfParent(ctx, client, parent, field, noun, id, configured, &resp.Diagnostics)
}

// refuseProtectedDelete stops a delete of an object whose state still has deletion_protection = true.
// The plan checks above never see a pulumi destroy, a terraform apply -replace or a tainted object,
// so the delete itself checks too, before it sends force=true.
func refuseProtectedDelete(ctx context.Context, state tfsdk.State, noun string, diags *diag.Diagnostics) bool {
	label, ok := protectedLabel(ctx, state, noun)
	if ok {
		addProtectedError(diags, "Deletion protection is on for "+label+", so it was not deleted", label)
	}
	return ok
}

// onlyDeletionProtectionChanged reports whether a planned update changes nothing the API holds:
// every attribute but deletion_protection, which lives in Terraform state only, plans its prior
// value. Such an update sends no request, so an update the API would refuse can't keep protection on.
func onlyDeletionProtectionChanged(plan, config, prior tftypes.Value) bool {
	var p, c, s map[string]tftypes.Value
	if plan.As(&p) != nil || config.As(&c) != nil || prior.As(&s) != nil || s == nil {
		return false
	}
	for name, v := range p {
		if name != "deletion_protection" && !plansPrior(v, c[name], s[name]) {
			return false
		}
	}
	return true
}

// plansPrior reports whether a planned value is its prior value. An unknown counts as the prior
// value only where the configuration leaves it unset: a computed value the API fills in, which the
// update would not send. An unknown the configuration sets (from another resource) is a change.
func plansPrior(plan, config, prior tftypes.Value) bool {
	if !plan.IsKnown() {
		return config.IsNull()
	}
	if plan.Equal(prior) {
		return true
	}
	if plan.IsNull() || prior.IsNull() || !prior.IsKnown() {
		return false
	}
	switch plan.Type().(type) {
	case tftypes.Object, tftypes.Map:
		var p, c, s map[string]tftypes.Value
		if plan.As(&p) != nil || config.As(&c) != nil || prior.As(&s) != nil || len(p) != len(s) {
			return false
		}
		for k, v := range p {
			if _, ok := s[k]; !ok || !plansPrior(v, c[k], s[k]) {
				return false
			}
		}
		return true
	case tftypes.List, tftypes.Tuple:
		var p, c, s []tftypes.Value
		if plan.As(&p) != nil || config.As(&c) != nil || prior.As(&s) != nil || len(p) != len(s) {
			return false
		}
		for i := range p {
			var ci tftypes.Value
			if i < len(c) {
				ci = c[i]
			}
			if !plansPrior(p[i], ci, s[i]) {
				return false
			}
		}
		return true
	}
	return false
}

// keepPlannedDeletionProtection records the planned deletion_protection when an update fails. The
// API refused or never got the other changes, so state keeps their prior values, but protection is
// Terraform's own: turned off, it stays off, and the next destroy goes through without an apply
// that the API would refuse again.
func keepPlannedDeletionProtection(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if !resp.Diagnostics.HasError() || req.State.Raw.IsNull() {
		return
	}
	var planned types.Bool
	if diags := req.Plan.GetAttribute(ctx, path.Root("deletion_protection"), &planned); diags.HasError() || planned.IsNull() || planned.IsUnknown() {
		return
	}
	if resp.State.Raw.IsNull() {
		// Update removed the object from state on purpose: keep it removed.
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("deletion_protection"), planned)...)
}

// addProtectedError adds the deletion protection refusal. The Pulumi bridge both logs an error as
// "detail: summary" and fails the operation with "summary: detail", so people read it twice in
// opposite orders. Under Pulumi the whole message is both summary and detail: the operation fails
// with it once, and the provider's log sink drops the logged copy (pulumi/provider says how).
func addProtectedError(diags *diag.Diagnostics, summary, label string) {
	if pulumiNames != nil {
		msg := summary + ". " + protectedMessage(label)
		diags.AddError(msg, msg)
		return
	}
	diags.AddError(summary, protectedMessage(label))
}

// refuseProtectedReplace fails the plan when this attribute's change forces replacing an object
// whose state has deletion_protection = true: a replacement deletes it.
func refuseProtectedReplace(ctx context.Context, resourceType string, state tfsdk.State, p path.Path, before, after bool, diags *diag.Diagnostics) {
	if !after || before {
		return
	}
	// A resource type is the provider's name, an underscore, then the resource's own name.
	noun := strings.ReplaceAll(resourceType[strings.Index(resourceType, "_")+1:], "_", " ")
	label, ok := protectedLabel(ctx, state, noun)
	switch {
	case !ok:
	case pulumiNames != nil:
		addProtectedError(diags, "Deletion protection is on for "+label, label)
	default:
		diags.AddAttributeError(p, "Deletion protection is on for "+label, protectedMessage(label))
	}
}

// warnReplace adds a plan warning on the attribute whose change made this modifier force
// replacement. Terraform marks the line "# forces replacement", but in a long plan that is easy to
// miss while the object, its id and everything it holds are about to be deleted. The bridge prints
// a warning's detail before its summary, so under Pulumi the whole sentence is the detail. Under
// Pulumi no diagnostic carries the attribute: the bridge would append its Terraform path.
func warnReplace(resourceType string, p path.Path, before, after bool, diags *diag.Diagnostics) {
	if !after || before {
		return
	}
	if pulumiNames != nil {
		order := "Pulumi creates the new one first, then deletes this one."
		if pulumiDeletesFirst[resourceType] {
			order = "Pulumi deletes this one first, then creates the new one."
		}
		diags.AddWarning("", "Changing "+pulumiNames(resourceType, p)+" replaces this resource: "+order)
		return
	}
	diags.AddAttributeWarning(p, "Changing "+p.String()+" replaces the resource",
		"Applying this plan deletes the existing object and creates a new one in its place.")
}

// syncIdentity copies a resource's import parts from its state into its identity, after every
// create, read, update and import, so `terraform query` and identity imports find the object.
func syncIdentity(ctx context.Context, state tfsdk.State, identity *tfsdk.ResourceIdentity, names []string, diags *diag.Diagnostics) {
	if diags.HasError() || identity == nil || state.Raw.IsNull() {
		return
	}
	for _, name := range names {
		var v types.String
		if d := state.GetAttribute(ctx, path.Root(name), &v); d.HasError() {
			diags.Append(d...)
			return
		}
		diags.Append(identity.SetAttribute(ctx, path.Root(name), v)...)
	}
}

// stateFromIdentity imports from an `import { identity = {...} }` block: its parts are the
// attributes the import id would carry.
func stateFromIdentity(ctx context.Context, identity *tfsdk.ResourceIdentity, state *tfsdk.State, names []string, diags *diag.Diagnostics) {
	for _, name := range names {
		var v types.String
		diags.Append(identity.GetAttribute(ctx, path.Root(name), &v)...)
		if diags.HasError() {
			return
		}
		diags.Append(state.SetAttribute(ctx, path.Root(name), v)...)
	}
}

// configuredKey is the private-state key holding which kept-on-removal attributes the last apply
// had configured. Only an attribute in it can have been removed: one never configured holds the
// server's value from the start, and a plan that warned about it on every run would be noise.
const configuredKey = "configured"

type privateGetter interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
}

type privateSetter interface {
	SetKey(ctx context.Context, key string, value []byte) diag.Diagnostics
}

// importedKey marks an object terraform import brought in. The API never returns a create-only
// value, so an imported state holds none, and a configuration that still sets one (the template it was
// created from) plans as an update, which sends nothing, instead of replacing the object just imported.
// The first update clears the mark: from then on state holds the configured value, and a change replaces.
const importedKey = "imported"

func markImported(ctx context.Context, private privateSetter, diags *diag.Diagnostics) {
	diags.Append(private.SetKey(ctx, importedKey, []byte("true"))...)
}

func clearImported(ctx context.Context, private privateSetter, diags *diag.Diagnostics) {
	if diags.HasError() || private == nil {
		return
	}
	diags.Append(private.SetKey(ctx, importedKey, nil)...)
}

// keepImported reports whether a replacement a create-only attribute forced is only the gap an
// import leaves: no value in state, on an object still marked imported.
func keepImported(ctx context.Context, private privateGetter, stateNull bool) bool {
	if !stateNull {
		return false
	}
	raw, d := private.GetKey(ctx, importedKey)
	return !d.HasError() && string(raw) == "true"
}

// rememberConfigured records which of names the applied configuration set. It runs after a create
// or update that succeeded; a refresh carries the record over unchanged. An empty list of one of
// clearing isn't recorded: there is nothing to clear once it's removed, and items added later in the
// web app aren't the configuration's.
func rememberConfigured(ctx context.Context, config tfsdk.Config, private privateSetter, names []string, diags *diag.Diagnostics, clearing ...string) {
	if diags.HasError() || private == nil {
		return
	}
	set := []string{}
	for _, name := range names {
		var v attr.Value
		if d := config.GetAttribute(ctx, path.Root(name), &v); d.HasError() || v == nil || v.IsNull() {
			continue
		}
		if raw, err := v.ToTerraformValue(ctx); err == nil && slices.Contains(clearing, name) && emptyList(raw) {
			continue
		}
		set = append(set, name)
		// An object's parts are recorded too, as name.part, and so are the parts of an object inside
		// it (chart.settings.unit), so a part the app also writes (configuredPartsOnly's kept) is
		// cleared only once a configuration that set it leaves it out.
		set = appendConfiguredParts(set, name, v)
	}
	sort.Strings(set)
	raw, err := json.Marshal(set)
	if err != nil {
		return
	}
	diags.Append(private.SetKey(ctx, configuredKey, raw)...)
}

// appendConfiguredParts appends prefix.part for each part an object sets, and walks the objects among them.
func appendConfiguredParts(set []string, prefix string, v attr.Value) []string {
	object, ok := v.(types.Object)
	if !ok || object.IsNull() || object.IsUnknown() {
		return set
	}
	for part, value := range object.Attributes() {
		if value == nil || value.IsNull() {
			continue
		}
		set = append(set, prefix+"."+part)
		set = appendConfiguredParts(set, prefix+"."+part, value)
	}
	return set
}

// configuredItemsKey holds the parts each configured item of a list keepListItemIDs plans from state
// set, as list.index.part, so a part the configuration takes out of an item is told apart from one
// the API fills in.
const configuredItemsKey = "configured_items"

func rememberConfiguredItems(ctx context.Context, config tfsdk.Config, private privateSetter, lists []string, diags *diag.Diagnostics) {
	if diags.HasError() || private == nil {
		return
	}
	set := []string{}
	for _, name := range lists {
		var list types.List
		if d := config.GetAttribute(ctx, path.Root(name), &list); d.HasError() || list.IsNull() || list.IsUnknown() {
			continue
		}
		for i, item := range list.Elements() {
			object, ok := item.(types.Object)
			if !ok || object.IsNull() || object.IsUnknown() {
				continue
			}
			for part, value := range object.Attributes() {
				if !value.IsNull() {
					set = append(set, fmt.Sprintf("%s.%d.%s", name, i, part))
				}
			}
		}
	}
	sort.Strings(set)
	raw, err := json.Marshal(set)
	if err != nil {
		return
	}
	diags.Append(private.SetKey(ctx, configuredItemsKey, raw)...)
}

// answeredKey holds, per list, item id and field, what the last write sent and what the API answered
// it with, for item fields the API stores in its own form (kept_as_written).
const answeredKey = "answered"

// writtenAnswer is one field's value as a write sent it and as the API answered it.
type writtenAnswer struct {
	Written string `json:"written"`
	Answer  string `json:"answer"`
}

type privateStore interface {
	privateGetter
	privateSetter
}

// readAnswers is the record rememberAnswers keeps, empty when there is none.
func readAnswers(ctx context.Context, private privateGetter) map[string]map[string]map[string]writtenAnswer {
	answers := map[string]map[string]map[string]writtenAnswer{}
	if private == nil {
		return answers
	}
	if raw, d := private.GetKey(ctx, answeredKey); !d.HasError() && len(raw) > 0 {
		_ = json.Unmarshal(raw, &answers)
	}
	return answers
}

// rememberAnswers records, for each item of the lists named in kept, each named field where the API's
// answer to this write differs from the value written (state, before any read). A list the answer
// doesn't hold keeps its earlier record, since the write didn't change it.
func rememberAnswers(ctx context.Context, private privateStore, state tftypes.Value, out map[string]interface{}, kept map[string][]string, diags *diag.Diagnostics) {
	if diags.HasError() || private == nil {
		return
	}
	written := map[string]interface{}{}
	if v, err := tftypesToAPI(state); err == nil {
		written, _ = v.(map[string]interface{})
	}
	answers := readAnswers(ctx, private)
	for list, fields := range kept {
		read, answered := out[list].([]interface{})
		if !answered {
			continue
		}
		sent := map[string]map[string]interface{}{}
		items, _ := written[list].([]interface{})
		for _, item := range items {
			if object, ok := item.(map[string]interface{}); ok {
				if id := stringifyScalar(object["id"]); id != "" {
					sent[id] = object
				}
			}
		}
		record := map[string]map[string]writtenAnswer{}
		for _, item := range read {
			object, ok := item.(map[string]interface{})
			id := stringifyScalar(object["id"])
			if !ok || id == "" || sent[id] == nil {
				continue
			}
			for _, field := range fields {
				answer, isString := object[field].(string)
				if value, wrote := sent[id][field].(string); isString && wrote && value != answer {
					if record[id] == nil {
						record[id] = map[string]writtenAnswer{}
					}
					record[id][field] = writtenAnswer{Written: value, Answer: answer}
				}
			}
		}
		answers[list] = record
	}
	raw, err := json.Marshal(answers)
	if err != nil {
		return
	}
	diags.Append(private.SetKey(ctx, answeredKey, raw)...)
}

// keepAsWritten puts back, into a state just read, the value written for each item field whose read
// is still the API's answer to that write (rememberAnswers): the API stores such a value in its own
// form, so the read alone would plan the write again on every plan. A read that differs from the
// answer (the item changed in the web app) stays as read and plans a change.
func keepAsWritten(ctx context.Context, private privateGetter, current tftypes.Value, kept map[string][]string) tftypes.Value {
	if current.IsNull() || !current.IsKnown() {
		return current
	}
	answers := readAnswers(ctx, private)
	var after map[string]tftypes.Value
	if len(answers) == 0 || current.As(&after) != nil {
		return current
	}
	for list := range kept {
		now, hasList := after[list]
		if !hasList || !now.IsKnown() || len(answers[list]) == 0 {
			continue
		}
		var items []tftypes.Value
		if now.As(&items) != nil {
			continue
		}
		changed := false
		for i, item := range items {
			var attrs map[string]tftypes.Value
			if item.As(&attrs) != nil || attrs == nil {
				continue
			}
			for field, recorded := range answers[list][itemID(attrs)] {
				value, present := attrs[field]
				if !present || !value.IsKnown() || value.IsNull() {
					continue
				}
				var read string
				if value.As(&read) == nil && read == recorded.Answer {
					attrs[field] = tftypes.NewValue(value.Type(), recorded.Written)
					changed = true
				}
			}
			items[i] = tftypes.NewValue(item.Type(), attrs)
		}
		if changed {
			after[list] = tftypes.NewValue(now.Type(), items)
		}
	}
	return tftypes.NewValue(current.Type(), after)
}

// itemID is a list item's known string "id", or "" when it has none.
func itemID(attrs map[string]tftypes.Value) string {
	var id string
	if v, ok := attrs["id"]; !ok || !v.IsKnown() || v.IsNull() || v.As(&id) != nil {
		return ""
	}
	return id
}

// configuredPartsKey is the private-state key holding which parts of nested objects, list items and
// map entries the last apply configured: the names only, never a value.
const configuredPartsKey = "configured_parts"

// rememberConfiguredParts records them after a create or update that succeeded, so warnRemovedParts
// can tell a part taken out of the configuration from one the API fills in. A refresh, and an apply
// with no change, carry the record over.
func rememberConfiguredParts(ctx context.Context, config tfsdk.Config, private privateSetter, diags *diag.Diagnostics) {
	if diags.HasError() || private == nil {
		return
	}
	set := map[string]interface{}{}
	for name, value := range tfEntries(config.Raw) {
		if parts := configuredParts(value); parts != nil && parts != true {
			set[name] = parts
		}
	}
	raw, err := json.Marshal(set)
	if err != nil {
		return
	}
	diags.Append(private.SetKey(ctx, configuredPartsKey, raw)...)
}

// configuredParts is the shape of a configured value: an object or a map as its set names, a list or
// set of objects as one shape per item, anything else as true, and null as nil.
func configuredParts(v tftypes.Value) interface{} {
	if v.IsNull() {
		return nil
	}
	if !v.IsKnown() {
		return true
	}
	if entries := tfEntries(v); entries != nil {
		parts, nested := map[string]interface{}{}, v.Type().Is(tftypes.Object{})
		for name, value := range entries {
			if part := configuredParts(value); part != nil {
				parts[name] = part
				nested = nested || part != true
			}
		}
		if nested {
			return parts
		}
		return true
	}
	items := []interface{}{}
	for _, item := range tfItems(v) {
		part, ok := configuredParts(item).(map[string]interface{})
		if !ok {
			return true
		}
		items = append(items, part)
	}
	if len(items) == 0 {
		return true
	}
	return items
}

// tfEntries is an object's attributes or a map's elements, nil for any other value.
func tfEntries(v tftypes.Value) map[string]tftypes.Value {
	if v.Type() == nil || v.IsNull() || !v.IsKnown() || !(v.Type().Is(tftypes.Object{}) || v.Type().Is(tftypes.Map{})) {
		return nil
	}
	entries := map[string]tftypes.Value{}
	if v.As(&entries) != nil {
		return nil
	}
	return entries
}

// tfItems is a list's, set's or tuple's elements, nil for any other value.
func tfItems(v tftypes.Value) []tftypes.Value {
	if v.Type() == nil || v.IsNull() || !v.IsKnown() || !(v.Type().Is(tftypes.List{}) || v.Type().Is(tftypes.Set{}) || v.Type().Is(tftypes.Tuple{})) {
		return nil
	}
	var items []tftypes.Value
	if v.As(&items) != nil {
		return nil
	}
	return items
}

// warnRemovedParts warns about each part of an object, list item or map entry that the last apply
// configured and this configuration no longer sets, unless the plan shows it going away. The write
// leaves such a part out: an API that merges keeps its value, one that replaces the object resets it,
// and either way only once something else in the resource changes. So the warning stays in every plan
// until the next update. A state written before this record existed warns about nothing.
func warnRemovedParts(ctx context.Context, resourceType string, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if resp.Diagnostics.HasError() || req.State.Raw.IsNull() || req.Plan.Raw.IsNull() || req.Private == nil || len(resp.RequiresReplace) > 0 {
		return
	}
	raw, d := privateGetter(req.Private).GetKey(ctx, configuredPartsKey)
	if d.HasError() || len(raw) == 0 {
		return
	}
	var applied map[string]interface{}
	if json.Unmarshal(raw, &applied) != nil {
		return
	}
	config, state, plan := tfEntries(req.Config.Raw), tfEntries(req.State.Raw), tfEntries(resp.Plan.Raw)
	var removed []path.Path
	for _, name := range sortedNames(applied) {
		// A whole attribute taken out is warnKeptOnRemoval's.
		if c, ok := config[name]; ok && !c.IsNull() && c.IsKnown() {
			removed = append(removed, removedParts(applied[name], c, state[name], plan[name], path.Root(name))...)
		}
	}
	warnRemoved(resp, resourceType, removed, true)
}

func sortedNames(m map[string]interface{}) []string {
	names := make([]string, 0, len(m))
	for name := range m {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func removedParts(applied interface{}, config, state, plan tftypes.Value, at path.Path) []path.Path {
	var removed []path.Path
	switch was := applied.(type) {
	case map[string]interface{}:
		configured, stored, planned := tfEntries(config), tfEntries(state), tfEntries(plan)
		if configured == nil || stored == nil {
			return nil
		}
		object := config.Type().Is(tftypes.Object{})
		for _, name := range sortedNames(was) {
			now, set := configured[name]
			old, ok := stored[name]
			if !ok || emptyValue(old) || (!set && !object) {
				// The API holds nothing, or a map entry goes as a whole, which the plan shows.
				continue
			}
			p := at.AtName(name)
			if !object {
				p = at.AtMapKey(name)
			}
			next, shown := planned[name]
			switch {
			case !now.IsNull():
				removed = append(removed, removedParts(was[name], now, old, next, p)...)
			case planned != nil && (!shown || next.IsNull() || (next.IsFullyKnown() && !next.Equal(old))):
				// The plan shows it cleared or reset.
			default:
				removed = append(removed, p)
			}
		}
	case []interface{}:
		configured, stored, planned := tfItems(config), tfItems(state), tfItems(plan)
		set := config.Type().Is(tftypes.Set{})
		var records map[int]int
		if set {
			records = setRecords(was, configured)
		}
		for i, item := range configured {
			j := storedItem(item, stored, i, set)
			if j < 0 {
				continue
			}
			next := tftypes.Value{}
			if i < len(planned) && !set {
				next = planned[i]
			}
			if !set {
				if j < len(was) {
					removed = append(removed, removedParts(was[j], item, stored[j], next, at.AtListIndex(i))...)
				}
				continue
			}
			// A set has no order to find the item's record by (setRecords), and its path has no index (partName).
			if k, ok := records[i]; ok {
				removed = append(removed, removedParts(was[k], item, stored[j], next, at.AtListIndex(anyItem))...)
			}
		}
	}
	return removed
}

// anyItem is the index a set's item gets in a warned path (partName).
const anyItem = -1

// storedItem is the index of the stored item a configured one stands for: the one that shares the most
// configured values, the same position winning a tie, and at least half of them. -1 is a new item.
func storedItem(item tftypes.Value, stored []tftypes.Value, position int, set bool) int {
	best, most := -1, 0
	total := 0
	for _, value := range tfEntries(item) {
		if !value.IsNull() {
			total++
		}
	}
	for j, candidate := range stored {
		was, same := tfEntries(candidate), 0
		for name, value := range tfEntries(item) {
			if old, ok := was[name]; ok && !value.IsNull() && sharesValue(value, old) {
				same++
			}
		}
		if same > most || (same == most && same > 0 && j == position && !set) {
			best, most = j, same
		}
	}
	if total == 0 {
		// An item with nothing configured left stands for the one at its position, or any of a set's.
		if set && len(stored) > 0 {
			return 0
		}
		if position < len(stored) {
			return position
		}
		return -1
	}
	if most*2 < total {
		return -1
	}
	return best
}

// sharesValue reports whether a configured value is the stored one, as far as the configuration sets it.
func sharesValue(configured, stored tftypes.Value) bool {
	if configured.IsNull() {
		return true
	}
	if !configured.IsKnown() || stored.IsNull() || !stored.IsKnown() {
		return false
	}
	if now := tfEntries(configured); now != nil {
		was := tfEntries(stored)
		for name, value := range now {
			old, ok := was[name]
			if !ok || !sharesValue(value, old) {
				return false
			}
		}
		return true
	}
	if now := tfItems(configured); now != nil && !configured.Type().Is(tftypes.Set{}) {
		was := tfItems(stored)
		if len(now) != len(was) {
			return false
		}
		for i := range now {
			if !sharesValue(now[i], was[i]) {
				return false
			}
		}
		return true
	}
	return configured.Equal(stored)
}

// setRecords gives each configured set item a recorded item of its own, since a set has no order to
// find it by. Items that set the most parts choose first, each taking the recorded item with the fewest
// parts that holds every part it sets, so one item's record never stands in for another's.
func setRecords(was []interface{}, configured []tftypes.Value) map[int]int {
	parts := make([]map[string]interface{}, len(configured))
	order := make([]int, len(configured))
	for i, item := range configured {
		order[i] = i
		parts[i], _ = configuredParts(item).(map[string]interface{})
	}
	sort.SliceStable(order, func(a, b int) bool { return len(parts[order[a]]) > len(parts[order[b]]) })
	taken, records := map[int]bool{}, map[int]int{}
	for _, i := range order {
		best, fewest := -1, 0
		for k, shape := range was {
			recorded, ok := shape.(map[string]interface{})
			if !ok || taken[k] || !holdsParts(recorded, parts[i]) {
				continue
			}
			if best < 0 || len(recorded) < fewest {
				best, fewest = k, len(recorded)
			}
		}
		if best >= 0 {
			taken[best] = true
			records[i] = best
		}
	}
	return records
}

// holdsParts is whether a recorded item has every part an item sets.
func holdsParts(recorded, parts map[string]interface{}) bool {
	for name := range parts {
		if _, ok := recorded[name]; !ok {
			return false
		}
	}
	return true
}

func emptyValue(v tftypes.Value) bool {
	if v.IsNull() || !v.IsKnown() {
		return true
	}
	if entries := tfEntries(v); entries != nil {
		return len(entries) == 0
	}
	if v.Type().Is(tftypes.List{}) || v.Type().Is(tftypes.Set{}) {
		return len(tfItems(v)) == 0
	}
	return false
}

// removedApart is how many removed parts still get a warning each. More go into one warning, which
// names removedNamed of them.
const (
	removedApart = 3
	removedNamed = 20
)

// warnRemoved warns that removed settings keep their current values, naming them and never a value.
// A part of an object, list item or map entry also warns that a later change may reset it: an update
// that replaces the object leaves the part out. A whole setting is never sent once removed.
func warnRemoved(resp *resource.ModifyPlanResponse, resourceType string, removed []path.Path, parts bool) {
	if len(removed) == 0 {
		return
	}
	names := make([]string, len(removed))
	for i, p := range removed {
		names[i] = p.String()
		if pulumiNames != nil {
			names[i] = pulumiNames(resourceType, p)
		}
		names[i] = partName(names[i])
	}
	warn := func(p path.Path, summary, detail string) {
		if pulumiNames != nil {
			resp.Diagnostics.AddWarning("", summary+". "+detail)
			return
		}
		resp.Diagnostics.AddAttributeWarning(p, summary, detail)
	}
	if len(names) <= removedApart {
		for i, name := range names {
			summary := "Removing " + name + " keeps its current value"
			if parts {
				summary += ", but a later change to this resource may reset it"
			}
			warn(path.Root(removed[i].Steps()[0].String()), summary, "Set it to the value you want instead.")
		}
		return
	}
	listed := names
	if len(listed) > removedNamed {
		listed = listed[:removedNamed]
	}
	list := strings.Join(listed, ", ")
	if more := len(names) - len(listed); more > 0 {
		list += fmt.Sprintf(" and %d more", more)
	}
	summary := fmt.Sprintf("Removing %d settings keeps their current values", len(names))
	if parts {
		summary += ", but a later change to this resource may reset them"
	}
	warn(path.Root(removed[0].Steps()[0].String()), summary, "Set them to the values you want instead: "+list+".")
}

// partName is how a warning names a removed setting. A set's item has no index, so a part of one is
// named by the set it is in, as "environments from an item of applications": [*] would read as every item.
func partName(name string) string {
	marker := fmt.Sprintf("[%d]", anyItem)
	i := strings.LastIndex(name, marker)
	if i < 0 {
		return name
	}
	set := strings.ReplaceAll(name[:i], marker, "[*]")
	if part := strings.TrimPrefix(name[i+len(marker):], "."); part != "" {
		return part + " from an item of " + set
	}
	return "an item of " + set
}

// warnKeptOnRemoval warns, for each of names the last apply configured and this configuration no
// longer sets, that the server keeps its value for now: the attribute has no default to reset to and
// no null to send, so the plan shows no change for the removed line. Setting it again ends the warning.
func warnKeptOnRemoval(ctx context.Context, resourceType string, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, names []string) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() || req.Private == nil {
		return
	}
	raw, d := privateGetter(req.Private).GetKey(ctx, configuredKey)
	if d.HasError() || len(raw) == 0 {
		return
	}
	var applied []string
	if json.Unmarshal(raw, &applied) != nil {
		return
	}
	was := map[string]bool{}
	for _, name := range applied {
		was[name] = true
	}
	var removed []path.Path
	for _, name := range names {
		if !was[name] {
			continue
		}
		var config, state attr.Value
		if d := req.Config.GetAttribute(ctx, path.Root(name), &config); d.HasError() || config == nil || !config.IsNull() {
			continue
		}
		if d := req.State.GetAttribute(ctx, path.Root(name), &state); d.HasError() || state == nil || state.IsNull() {
			continue
		}
		removed = append(removed, path.Root(name))
	}
	warnRemoved(resp, resourceType, removed, false)
}

// resource is the Terraform type, for the Pulumi property name.
// keyReplaceString forces replacement when a key changes, except in letter case only: the API matches
// the key without case, so the object stays the same one.
type keyReplaceString struct{}

func (keyReplaceString) Description(context.Context) string {
	return "Changing it, other than its letter case, replaces the resource."
}

func (m keyReplaceString) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (keyReplaceString) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	if req.PlanValue.IsUnknown() || !strings.EqualFold(req.StateValue.ValueString(), req.PlanValue.ValueString()) {
		resp.RequiresReplace = true
	}
}

// renamedString plans both names of a renamed attribute (a parent's terraform_old_name:): each holds
// the value configured under the new name, else under the old one, and one of them is required. A
// configuration moving from the old name to the new one so plans no change, and a state an earlier
// release wrote reads its value into the new name (state_upgrade.go).
type renamedString struct {
	current string
	old     string
}

func (m renamedString) Description(ctx context.Context) string {
	return "Holds the value configured as " + m.current + " or under its old name " + m.old + "."
}

func (m renamedString) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (m renamedString) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	var current, old types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(m.current), &current)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(m.old), &old)...)
	if resp.Diagnostics.HasError() {
		return
	}
	switch {
	case !current.IsNull() && !old.IsNull():
		if req.Path.Equal(path.Root(m.current)) {
			resp.Diagnostics.AddAttributeError(req.Path, "Conflicting attributes", m.old+" is the old name of "+m.current+". Set only "+m.current+".")
		}
	case !current.IsNull():
		resp.PlanValue = current
	case !old.IsNull():
		resp.PlanValue = old
	default:
		if req.Path.Equal(path.Root(m.current)) {
			resp.Diagnostics.AddAttributeError(req.Path, "Missing required argument", "The argument "+m.current+" is required.")
		}
	}
}

type replaceWarningString struct {
	planmodifier.String
	resource string
}

func (m replaceWarningString) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	before := resp.RequiresReplace
	m.String.PlanModifyString(ctx, req, resp)
	if !before && resp.RequiresReplace && keepImported(ctx, req.Private, req.StateValue.IsNull()) {
		resp.RequiresReplace = false
	}
	warnReplace(m.resource, req.Path, before, resp.RequiresReplace, &resp.Diagnostics)
	refuseProtectedReplace(ctx, m.resource, req.State, req.Path, before, resp.RequiresReplace, &resp.Diagnostics)
}

// resource is the Terraform type, for the Pulumi property name.
type replaceWarningInt64 struct {
	planmodifier.Int64
	resource string
}

func (m replaceWarningInt64) PlanModifyInt64(ctx context.Context, req planmodifier.Int64Request, resp *planmodifier.Int64Response) {
	before := resp.RequiresReplace
	m.Int64.PlanModifyInt64(ctx, req, resp)
	if !before && resp.RequiresReplace && keepImported(ctx, req.Private, req.StateValue.IsNull()) {
		resp.RequiresReplace = false
	}
	warnReplace(m.resource, req.Path, before, resp.RequiresReplace, &resp.Diagnostics)
	refuseProtectedReplace(ctx, m.resource, req.State, req.Path, before, resp.RequiresReplace, &resp.Diagnostics)
}

// resource is the Terraform type, for the Pulumi property name.
type replaceWarningFloat64 struct {
	planmodifier.Float64
	resource string
}

func (m replaceWarningFloat64) PlanModifyFloat64(ctx context.Context, req planmodifier.Float64Request, resp *planmodifier.Float64Response) {
	before := resp.RequiresReplace
	m.Float64.PlanModifyFloat64(ctx, req, resp)
	if !before && resp.RequiresReplace && keepImported(ctx, req.Private, req.StateValue.IsNull()) {
		resp.RequiresReplace = false
	}
	warnReplace(m.resource, req.Path, before, resp.RequiresReplace, &resp.Diagnostics)
	refuseProtectedReplace(ctx, m.resource, req.State, req.Path, before, resp.RequiresReplace, &resp.Diagnostics)
}

// resource is the Terraform type, for the Pulumi property name.
type replaceWarningBool struct {
	planmodifier.Bool
	resource string
}

func (m replaceWarningBool) PlanModifyBool(ctx context.Context, req planmodifier.BoolRequest, resp *planmodifier.BoolResponse) {
	before := resp.RequiresReplace
	m.Bool.PlanModifyBool(ctx, req, resp)
	if !before && resp.RequiresReplace && keepImported(ctx, req.Private, req.StateValue.IsNull()) {
		resp.RequiresReplace = false
	}
	warnReplace(m.resource, req.Path, before, resp.RequiresReplace, &resp.Diagnostics)
	refuseProtectedReplace(ctx, m.resource, req.State, req.Path, before, resp.RequiresReplace, &resp.Diagnostics)
}

// resource is the Terraform type, for the Pulumi property name.
type replaceWarningList struct {
	planmodifier.List
	resource string
}

func (m replaceWarningList) PlanModifyList(ctx context.Context, req planmodifier.ListRequest, resp *planmodifier.ListResponse) {
	before := resp.RequiresReplace
	m.List.PlanModifyList(ctx, req, resp)
	if !before && resp.RequiresReplace && keepImported(ctx, req.Private, req.StateValue.IsNull()) {
		resp.RequiresReplace = false
	}
	warnReplace(m.resource, req.Path, before, resp.RequiresReplace, &resp.Diagnostics)
	refuseProtectedReplace(ctx, m.resource, req.State, req.Path, before, resp.RequiresReplace, &resp.Diagnostics)
}

// resource is the Terraform type, for the Pulumi property name.
type replaceWarningSet struct {
	planmodifier.Set
	resource string
}

func (m replaceWarningSet) PlanModifySet(ctx context.Context, req planmodifier.SetRequest, resp *planmodifier.SetResponse) {
	before := resp.RequiresReplace
	m.Set.PlanModifySet(ctx, req, resp)
	if !before && resp.RequiresReplace && keepImported(ctx, req.Private, req.StateValue.IsNull()) {
		resp.RequiresReplace = false
	}
	warnReplace(m.resource, req.Path, before, resp.RequiresReplace, &resp.Diagnostics)
}

// resource is the Terraform type, for the Pulumi property name.
type replaceWarningMap struct {
	planmodifier.Map
	resource string
}

func (m replaceWarningMap) PlanModifyMap(ctx context.Context, req planmodifier.MapRequest, resp *planmodifier.MapResponse) {
	before := resp.RequiresReplace
	m.Map.PlanModifyMap(ctx, req, resp)
	if !before && resp.RequiresReplace && keepImported(ctx, req.Private, req.StateValue.IsNull()) {
		resp.RequiresReplace = false
	}
	warnReplace(m.resource, req.Path, before, resp.RequiresReplace, &resp.Diagnostics)
	refuseProtectedReplace(ctx, m.resource, req.State, req.Path, before, resp.RequiresReplace, &resp.Diagnostics)
}

// resource is the Terraform type, for the Pulumi property name.
type replaceWarningObject struct {
	planmodifier.Object
	resource string
}

func (m replaceWarningObject) PlanModifyObject(ctx context.Context, req planmodifier.ObjectRequest, resp *planmodifier.ObjectResponse) {
	before := resp.RequiresReplace
	m.Object.PlanModifyObject(ctx, req, resp)
	if !before && resp.RequiresReplace && keepImported(ctx, req.Private, req.StateValue.IsNull()) {
		resp.RequiresReplace = false
	}
	warnReplace(m.resource, req.Path, before, resp.RequiresReplace, &resp.Diagnostics)
	refuseProtectedReplace(ctx, m.resource, req.State, req.Path, before, resp.RequiresReplace, &resp.Diagnostics)
}

// resource is the Terraform type, for the Pulumi property name.
type replaceWarningDynamic struct {
	planmodifier.Dynamic
	resource string
}

func (m replaceWarningDynamic) PlanModifyDynamic(ctx context.Context, req planmodifier.DynamicRequest, resp *planmodifier.DynamicResponse) {
	before := resp.RequiresReplace
	m.Dynamic.PlanModifyDynamic(ctx, req, resp)
	if !before && resp.RequiresReplace && keepImported(ctx, req.Private, req.StateValue.IsNull()) {
		resp.RequiresReplace = false
	}
	warnReplace(m.resource, req.Path, before, resp.RequiresReplace, &resp.Diagnostics)
	refuseProtectedReplace(ctx, m.resource, req.State, req.Path, before, resp.RequiresReplace, &resp.Diagnostics)
}

// patternWhenString refuses a value whose form its sibling rules out: a field that holds ids of
// several kinds (a catalog item_id) takes a team only as t123, so a bare team number fails at plan
// rather than reading back as t123 and never planning clean.
type patternWhenString struct {
	Sibling  string
	Patterns map[string]string
}

func (v patternWhenString) Description(context.Context) string {
	parts := make([]string, 0, len(v.Patterns))
	for value, pattern := range v.Patterns {
		parts = append(parts, "matches "+pattern+" when "+v.Sibling+" is "+value)
	}
	sort.Strings(parts)
	return "The value " + strings.Join(parts, ", ") + "."
}
func (v patternWhenString) MarkdownDescription(ctx context.Context) string { return v.Description(ctx) }
func (v patternWhenString) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	var sibling types.String
	if diags := req.Config.GetAttribute(ctx, req.Path.ParentPath().AtName(v.Sibling), &sibling); diags.HasError() || sibling.IsNull() || sibling.IsUnknown() {
		return
	}
	pattern, ok := v.Patterns[sibling.ValueString()]
	if !ok {
		return
	}
	if re, err := regexp.Compile(pattern); err == nil && !re.MatchString(req.ConfigValue.ValueString()) {
		want := idFormMessage(pattern)
		// No closing period: Pulumi's bridge appends its own sentence after the message.
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid value",
			fmt.Sprintf("%s is %q, but when %s is %s it %s", req.Path, req.ConfigValue.ValueString(), v.Sibling, sibling.ValueString(), want))
	}
}

// Every plan-time refusal of a malformed team or user ID says how to get one, in these words and
// nowhere else. No closing period: Pulumi's bridge appends its own sentence after the message.
const (
	teamIDPattern     = `^t[1-9][0-9]*$`
	userIDPattern     = `^(u[1-9][0-9]*|[^@/\s]+@[^@/\s]+)$`
	userIDOnlyPattern = `^u[1-9][0-9]*$`
	teamIDMessage     = "must be a team ID such as t123 (get it via List teams)"
	userIDMessage     = "must be a user ID such as u123, or an e-mail (get the user ID via List team members)"
	userIDOnlyMessage = "must be a user ID such as u123 (get it via List team members)"
)

// idFormMessage is what a value refused by pattern must look like instead.
func idFormMessage(pattern string) string {
	switch pattern {
	case teamIDPattern:
		return teamIDMessage
	case userIDPattern:
		return userIDMessage
	case userIDOnlyPattern:
		return userIDOnlyMessage
	}
	return "must match " + pattern
}

// --- attributes that apply only for some sibling values (when:) -------------------------------

// siblingCond is one sibling a when: attribute reads: a top-level attribute, or a field inside an
// object one ("escalation_target.policy_id"), and the values it accepts there. Absent accepts a null
// or missing field.
type siblingCond struct {
	Path   string
	Values []string
	Absent bool
}

// appliesInRead says whether an API read's top-level siblings hold values a when: field applies for.
func appliesInRead(attrs map[string]interface{}, conds []siblingCond) bool {
	for _, c := range conds {
		v, present := attrs[c.Path]
		if !present || v == nil {
			if !c.Absent {
				return false
			}
			continue
		}
		matched := false
		for _, want := range c.Values {
			if stringifyScalar(v) == want {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

// siblingMatches reads the siblings from a plan or config and says whether they are known and whether
// every one holds a value it accepts. A known mismatch decides at once, whatever is still unknown.
func siblingMatches(raw tftypes.Value, conds []siblingCond) (known bool, match bool) {
	return siblingMatchesPlan(raw, tftypes.Value{}, tftypes.Value{}, conds)
}

// siblingMatchesPlan reads the siblings from the plan, except a field inside an object sibling:
//   - set in the configuration, the configured object is what the plan settles on (its reads are
//     exact, so a field it leaves unset is absent), while the plan an attribute's modifier sees may
//     still hold the object's previous fields (the policy of a target switched back to a team);
//   - left out of the configuration on create, the object holds no fields: the API can't fill in a
//     policy nobody named (an alert without a target routes to the current team);
//   - left out of the configuration on update, the object keeps its stored value, so state decides.
//     The plan can't: with any other change the object is still unknown when this attribute plans.
func siblingMatchesPlan(raw, config, state tftypes.Value, conds []siblingCond) (known bool, match bool) {
	create := config.Type() != nil && (state.Type() == nil || state.IsNull())
	known, match = true, true
	for _, c := range conds {
		var k, m bool
		switch {
		case !strings.Contains(c.Path, ".") || config.Type() == nil:
			k, m = condMatches(raw, c)
		case objectConfigured(config, c):
			k, m = condMatches(config, c)
		case create:
			k, m = true, c.Absent
		default:
			k, m = condMatches(state, c)
		}
		if k && !m {
			return true, false
		}
		if !k {
			known = false
		}
	}
	if !known {
		return false, false
	}
	return true, match
}

// objectConfigured says whether the configuration sets the object a dotted condition reads into.
func objectConfigured(config tftypes.Value, c siblingCond) bool {
	top := strings.SplitN(c.Path, ".", 2)[0]
	got, _, err := tftypes.WalkAttributePath(config, tftypes.NewAttributePath().WithAttributeName(top))
	if err != nil {
		return false
	}
	v, ok := got.(tftypes.Value)
	return ok && v.IsKnown() && !v.IsNull()
}

// keptOut says whether an existing resource's when: attribute is null in state while the configuration
// leaves out every object its conditions read into.
func keptOut(state tftypes.Value, stateValue nullable, config tftypes.Value, conds []siblingCond) bool {
	return state.Type() != nil && !state.IsNull() && stateValue.IsNull() && objectsUnconfigured(config, conds)
}

// objectsUnconfigured says whether the configuration leaves out every object the conditions read into.
func objectsUnconfigured(config tftypes.Value, conds []siblingCond) bool {
	any := false
	for _, c := range conds {
		if !strings.Contains(c.Path, ".") {
			return false
		}
		if objectConfigured(config, c) {
			return false
		}
		any = true
	}
	return any
}

func condMatches(raw tftypes.Value, c siblingCond) (known bool, match bool) {
	cur := raw
	for _, step := range strings.Split(c.Path, ".") {
		got, _, err := tftypes.WalkAttributePath(cur, tftypes.NewAttributePath().WithAttributeName(step))
		if err != nil {
			return true, c.Absent
		}
		v, ok := got.(tftypes.Value)
		if !ok || !v.IsKnown() {
			return false, false
		}
		if v.IsNull() {
			return true, c.Absent
		}
		cur = v
	}
	var s string
	switch {
	case cur.Type().Is(tftypes.String):
		_ = cur.As(&s)
	case cur.Type().Is(tftypes.Bool):
		var b bool
		_ = cur.As(&b)
		s = strconv.FormatBool(b)
	case cur.Type().Is(tftypes.Number):
		n := new(big.Float)
		_ = cur.As(&n)
		s = n.Text('f', -1)
	default:
		return true, false
	}
	for _, want := range c.Values {
		if s == want {
			return true, true
		}
	}
	return true, false
}

// condsText says when the attribute applies, as the validators' description and error read it.
func condsText(conds []siblingCond) string {
	parts := make([]string, 0, len(conds))
	for _, c := range conds {
		values := append([]string{}, c.Values...)
		if c.Absent {
			values = append(values, "null")
		}
		text := values[len(values)-1]
		if len(values) > 1 {
			text = strings.Join(values[:len(values)-1], ", ") + " or " + text
		}
		parts = append(parts, c.Path+" is "+text)
	}
	return strings.Join(parts, " and ")
}

func appliesWhenText(p path.Path, conds []siblingCond) string {
	if len(conds) == 1 && !strings.Contains(conds[0].Path, ".") && !conds[0].Absent {
		c := conds[0]
		return fmt.Sprintf("%s applies only when %s is %s; remove it for this %s.", p, c.Path, strings.Join(c.Values, " or "), c.Path)
	}
	return fmt.Sprintf("%s applies only when %s; remove it here.", p, condsText(conds))
}

type nullable interface {
	IsNull() bool
	IsUnknown() bool
}

func appliesWhenRefuse(config nullable, raw tftypes.Value, p path.Path, conds []siblingCond, diags *diag.Diagnostics) {
	if config.IsNull() || config.IsUnknown() {
		return
	}
	if known, match := siblingMatchesConfig(raw, conds); known && !match {
		diags.AddAttributeError(p, "Attribute doesn't apply", appliesWhenText(p, conds))
	}
}

// siblingMatchesConfig reads the siblings from the configuration alone. A field inside an object
// sibling the configuration doesn't set is unknown there: the plan takes that object from state, and
// the plan modifier refuses the attribute once it knows.
func siblingMatchesConfig(config tftypes.Value, conds []siblingCond) (known bool, match bool) {
	known, match = true, true
	for _, c := range conds {
		k, m := condMatches(config, c)
		if strings.Contains(c.Path, ".") && !objectConfigured(config, c) {
			k, m = false, false
		}
		if k && !m {
			return true, false
		}
		if !k {
			known = false
		}
	}
	if !known {
		return false, false
	}
	return true, match
}

// appliesWhenPlanBool plans a when: attribute from its siblings: null where it doesn't apply, so no
// request carries it there, and its default where it does and the line is unset, so removing the
// line resets it.
type appliesWhenPlanBool struct {
	When    []siblingCond
	Default types.Bool
}

func (m appliesWhenPlanBool) Description(context.Context) string {
	return "Plans this attribute from its siblings: its default where it applies (" + condsText(m.When) + "), null elsewhere."
}
func (m appliesWhenPlanBool) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}
func (m appliesWhenPlanBool) PlanModifyBool(ctx context.Context, req planmodifier.BoolRequest, resp *planmodifier.BoolResponse) {
	known, match := siblingMatchesPlan(req.Plan.Raw, req.Config.Raw, req.State.Raw, m.When)
	switch {
	case !known:
	case !match:
		if !req.ConfigValue.IsNull() && !req.ConfigValue.IsUnknown() {
			resp.Diagnostics.AddAttributeError(req.Path, "Attribute doesn't apply", appliesWhenText(req.Path, m.When))
		}
		resp.PlanValue = types.BoolNull()
	case req.ConfigValue.IsNull() && !m.Default.IsNull() && keptOut(req.State.Raw, req.StateValue, req.Config.Raw, m.When):
		// The API left it out of the last read although its stored siblings say it applies (an
		// alert whose policy was deleted reads its target as unknown), so sending the default
		// wouldn't bring it back: it stays out until the configuration names the siblings.
		resp.PlanValue = req.StateValue
	case req.ConfigValue.IsNull() && !m.Default.IsNull():
		resp.PlanValue = m.Default
	}
}

type appliesWhenConfigBool struct {
	When []siblingCond
}

func (v appliesWhenConfigBool) Description(context.Context) string {
	return "Applies only when " + condsText(v.When) + "."
}
func (v appliesWhenConfigBool) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}
func (v appliesWhenConfigBool) ValidateBool(ctx context.Context, req validator.BoolRequest, resp *validator.BoolResponse) {
	appliesWhenRefuse(req.ConfigValue, req.Config.Raw, req.Path, v.When, &resp.Diagnostics)
}

// appliesWhenPlanString plans a when: attribute from its siblings: null where it doesn't apply, so no
// request carries it there, and its default where it does and the line is unset, so removing the
// line resets it.
type appliesWhenPlanString struct {
	When    []siblingCond
	Default types.String
}

func (m appliesWhenPlanString) Description(context.Context) string {
	return "Plans this attribute from its siblings: its default where it applies (" + condsText(m.When) + "), null elsewhere."
}
func (m appliesWhenPlanString) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}
func (m appliesWhenPlanString) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	known, match := siblingMatchesPlan(req.Plan.Raw, req.Config.Raw, req.State.Raw, m.When)
	switch {
	case !known:
	case !match:
		if !req.ConfigValue.IsNull() && !req.ConfigValue.IsUnknown() {
			resp.Diagnostics.AddAttributeError(req.Path, "Attribute doesn't apply", appliesWhenText(req.Path, m.When))
		}
		resp.PlanValue = types.StringNull()
	case req.ConfigValue.IsNull() && !m.Default.IsNull() && keptOut(req.State.Raw, req.StateValue, req.Config.Raw, m.When):
		// The API left it out of the last read although its stored siblings say it applies (an
		// alert whose policy was deleted reads its target as unknown), so sending the default
		// wouldn't bring it back: it stays out until the configuration names the siblings.
		resp.PlanValue = req.StateValue
	case req.ConfigValue.IsNull() && !m.Default.IsNull():
		resp.PlanValue = m.Default
	}
}

type appliesWhenConfigString struct {
	When []siblingCond
}

func (v appliesWhenConfigString) Description(context.Context) string {
	return "Applies only when " + condsText(v.When) + "."
}
func (v appliesWhenConfigString) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}
func (v appliesWhenConfigString) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	appliesWhenRefuse(req.ConfigValue, req.Config.Raw, req.Path, v.When, &resp.Diagnostics)
}

// appliesWhenPlanInt64 plans a when: attribute from its siblings: null where it doesn't apply, so no
// request carries it there, and its default where it does and the line is unset, so removing the
// line resets it.
type appliesWhenPlanInt64 struct {
	When    []siblingCond
	Default types.Int64
}

func (m appliesWhenPlanInt64) Description(context.Context) string {
	return "Plans this attribute from its siblings: its default where it applies (" + condsText(m.When) + "), null elsewhere."
}
func (m appliesWhenPlanInt64) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}
func (m appliesWhenPlanInt64) PlanModifyInt64(ctx context.Context, req planmodifier.Int64Request, resp *planmodifier.Int64Response) {
	known, match := siblingMatchesPlan(req.Plan.Raw, req.Config.Raw, req.State.Raw, m.When)
	switch {
	case !known:
	case !match:
		if !req.ConfigValue.IsNull() && !req.ConfigValue.IsUnknown() {
			resp.Diagnostics.AddAttributeError(req.Path, "Attribute doesn't apply", appliesWhenText(req.Path, m.When))
		}
		resp.PlanValue = types.Int64Null()
	case req.ConfigValue.IsNull() && !m.Default.IsNull() && keptOut(req.State.Raw, req.StateValue, req.Config.Raw, m.When):
		// The API left it out of the last read although its stored siblings say it applies (an
		// alert whose policy was deleted reads its target as unknown), so sending the default
		// wouldn't bring it back: it stays out until the configuration names the siblings.
		resp.PlanValue = req.StateValue
	case req.ConfigValue.IsNull() && !m.Default.IsNull():
		resp.PlanValue = m.Default
	}
}

type appliesWhenConfigInt64 struct {
	When []siblingCond
}

func (v appliesWhenConfigInt64) Description(context.Context) string {
	return "Applies only when " + condsText(v.When) + "."
}
func (v appliesWhenConfigInt64) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}
func (v appliesWhenConfigInt64) ValidateInt64(ctx context.Context, req validator.Int64Request, resp *validator.Int64Response) {
	appliesWhenRefuse(req.ConfigValue, req.Config.Raw, req.Path, v.When, &resp.Diagnostics)
}

// appliesWhenPlanFloat64 plans a when: attribute from its siblings: null where it doesn't apply, so no
// request carries it there, and its default where it does and the line is unset, so removing the
// line resets it.
type appliesWhenPlanFloat64 struct {
	When    []siblingCond
	Default types.Float64
}

func (m appliesWhenPlanFloat64) Description(context.Context) string {
	return "Plans this attribute from its siblings: its default where it applies (" + condsText(m.When) + "), null elsewhere."
}
func (m appliesWhenPlanFloat64) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}
func (m appliesWhenPlanFloat64) PlanModifyFloat64(ctx context.Context, req planmodifier.Float64Request, resp *planmodifier.Float64Response) {
	known, match := siblingMatchesPlan(req.Plan.Raw, req.Config.Raw, req.State.Raw, m.When)
	switch {
	case !known:
	case !match:
		if !req.ConfigValue.IsNull() && !req.ConfigValue.IsUnknown() {
			resp.Diagnostics.AddAttributeError(req.Path, "Attribute doesn't apply", appliesWhenText(req.Path, m.When))
		}
		resp.PlanValue = types.Float64Null()
	case req.ConfigValue.IsNull() && !m.Default.IsNull() && keptOut(req.State.Raw, req.StateValue, req.Config.Raw, m.When):
		// The API left it out of the last read although its stored siblings say it applies (an
		// alert whose policy was deleted reads its target as unknown), so sending the default
		// wouldn't bring it back: it stays out until the configuration names the siblings.
		resp.PlanValue = req.StateValue
	case req.ConfigValue.IsNull() && !m.Default.IsNull():
		resp.PlanValue = m.Default
	}
}

type appliesWhenConfigFloat64 struct {
	When []siblingCond
}

func (v appliesWhenConfigFloat64) Description(context.Context) string {
	return "Applies only when " + condsText(v.When) + "."
}
func (v appliesWhenConfigFloat64) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}
func (v appliesWhenConfigFloat64) ValidateFloat64(ctx context.Context, req validator.Float64Request, resp *validator.Float64Response) {
	appliesWhenRefuse(req.ConfigValue, req.Config.Raw, req.Path, v.When, &resp.Diagnostics)
}

// itemMatch names the ways to identify an item of a configured list whose id is not configured: each
// key is a set of fields, tried in order until one has every field known. The nested lists are matched
// the same way, across every parent, so an item that moves to another parent keeps its id.
type itemMatch struct {
	Keys     [][]string
	Children map[string]itemMatch
}

// itemPool is the prior state's items of one list path, each taken at most once. An item whose id a
// planned item names explicitly is reserved for it, so no other item takes it by key first.
type itemPool struct {
	items    []types.Object
	used     []bool
	reserved []bool
}

func newItemPool(items []types.Object, planned []types.Object) *itemPool {
	pool := &itemPool{items: items, used: make([]bool, len(items)), reserved: make([]bool, len(items))}
	for _, item := range planned {
		id := item.Attributes()["id"]
		if !knownValue(id) {
			continue
		}
		for index, prior := range items {
			if value, ok := prior.Attributes()["id"]; ok && value.Equal(id) {
				pool.reserved[index] = true
			}
		}
	}
	return pool
}

func knownValue(v attr.Value) bool { return v != nil && !v.IsNull() && !v.IsUnknown() }

func listObjects(v attr.Value) []types.Object {
	list, ok := v.(types.List)
	if !ok || list.IsNull() || list.IsUnknown() {
		return nil
	}
	out := make([]types.Object, 0, len(list.Elements()))
	for _, element := range list.Elements() {
		if object, ok := element.(types.Object); ok && !object.IsNull() && !object.IsUnknown() {
			out = append(out, object)
		}
	}
	return out
}

// take finds the prior item a planned one stands for: the one with its id when the id is known,
// otherwise the first free one that equals the planned item on the first key whose fields are all known.
func (p *itemPool) take(attrs map[string]attr.Value, keys [][]string) (types.Object, bool) {
	if id := attrs["id"]; knownValue(id) {
		return p.first([]string{"id"}, attrs, true)
	}
	for _, key := range keys {
		known := len(key) > 0
		for _, field := range key {
			known = known && knownValue(attrs[field])
		}
		if known {
			return p.first(key, attrs, false)
		}
	}
	return types.Object{}, false
}

func (p *itemPool) first(key []string, attrs map[string]attr.Value, explicit bool) (types.Object, bool) {
	for index, item := range p.items {
		if p.used[index] || (p.reserved[index] && !explicit) {
			continue
		}
		prior := item.Attributes()
		matches := true
		for _, field := range key {
			if value, ok := prior[field]; !ok || !value.Equal(attrs[field]) {
				matches = false
				break
			}
		}
		if matches {
			p.used[index] = true
			return item, true
		}
	}
	return types.Object{}, false
}

// matchPlannedList gives each planned item that matches a prior one the prior values of the
// attributes the plan leaves unknown (its id, and the optional values it does not configure, which
// the API keeps when a write omits them), so a reorder or a move updates items in place instead of
// replacing them.
//
// A top-level item that matches no prior one by id or key, typically a renamed one, takes the prior
// item at its own position when nothing else took that one: the prior item would otherwise be
// removed and recreated, losing what hangs off it (a catalog column's values).
func matchPlannedList(ctx context.Context, planned, prior attr.Value, match itemMatch, diags *diag.Diagnostics) attr.Value {
	return matchItemsAt(ctx, planned, newItemPool(listObjects(prior), listObjects(planned)), match, true, diags)
}

// A value it can't build fails the plan: planned without ids, the write would recreate every item.
func matchItems(ctx context.Context, planned attr.Value, pool *itemPool, match itemMatch, diags *diag.Diagnostics) attr.Value {
	return matchItemsAt(ctx, planned, pool, match, false, diags)
}

func matchItemsAt(ctx context.Context, planned attr.Value, pool *itemPool, match itemMatch, byPosition bool, diags *diag.Diagnostics) attr.Value {
	list, ok := planned.(types.List)
	if !ok || list.IsNull() || list.IsUnknown() {
		return planned
	}
	children := map[string]*itemPool{}
	for name := range match.Children {
		var all, named []types.Object
		for _, item := range pool.items {
			all = append(all, listObjects(item.Attributes()[name])...)
		}
		for _, item := range listObjects(list) {
			named = append(named, listObjects(item.Attributes()[name])...)
		}
		children[name] = newItemPool(all, named)
	}
	fill := func(attrs map[string]attr.Value, prior types.Object) {
		for name, value := range attrs {
			if priorValue, exists := prior.Attributes()[name]; exists && value.IsUnknown() {
				attrs[name] = priorValue
			}
		}
	}
	all := make([]map[string]attr.Value, len(list.Elements()))
	unmatched := make([]bool, len(list.Elements()))
	for index, element := range list.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() || object.IsUnknown() {
			continue
		}
		attrs := map[string]attr.Value{}
		for name, value := range object.Attributes() {
			attrs[name] = value
		}
		if prior, ok := pool.take(attrs, match.Keys); ok {
			fill(attrs, prior)
		} else {
			unmatched[index] = !knownValue(attrs["id"])
		}
		all[index] = attrs
	}
	if byPosition {
		for index, attrs := range all {
			if attrs == nil || !unmatched[index] || index >= len(pool.items) || pool.used[index] || pool.reserved[index] {
				continue
			}
			pool.used[index] = true
			fill(attrs, pool.items[index])
		}
	}
	elements := make([]attr.Value, 0, len(list.Elements()))
	for index, element := range list.Elements() {
		object, ok := element.(types.Object)
		attrs := all[index]
		if !ok || attrs == nil {
			elements = append(elements, element)
			continue
		}
		for name, childMatch := range match.Children {
			attrs[name] = matchItems(ctx, attrs[name], children[name], childMatch, diags)
		}
		matched, objectDiags := types.ObjectValue(object.AttributeTypes(ctx), attrs)
		diags.Append(objectDiags...)
		if objectDiags.HasError() {
			return planned
		}
		elements = append(elements, matched)
	}
	out, listDiags := types.ListValue(list.ElementType(ctx), elements)
	diags.Append(listDiags...)
	if listDiags.HasError() {
		return planned
	}
	return out
}

// withPlannedIDs gives each item of a configured list the id ModifyPlan matched it to, and only the
// id: the request still leaves out every value the configuration leaves out, which the API keeps.
// An item it can't pair with its planned one fails the write rather than sending it without its id.
func withPlannedIDs(ctx context.Context, request, planned types.List, match itemMatch, diags *diag.Diagnostics) types.List {
	if request.IsNull() || request.IsUnknown() {
		return request
	}
	requested, plannedItems := listObjects(request), listObjects(planned)
	if len(requested) != len(request.Elements()) || len(requested) != len(plannedItems) {
		diags.AddError("matching list items", fmt.Sprintf("the request has %d items and the plan %d, so their ids can't be paired. This is a provider bug.", len(request.Elements()), len(plannedItems)))
		return request
	}
	elements := make([]attr.Value, 0, len(requested))
	for index, object := range requested {
		attrs := map[string]attr.Value{}
		for name, value := range object.Attributes() {
			attrs[name] = value
		}
		plannedAttrs := plannedItems[index].Attributes()
		if id, ok := attrs["id"]; ok && id.IsNull() && knownValue(plannedAttrs["id"]) {
			attrs["id"] = plannedAttrs["id"]
		}
		for name, childMatch := range match.Children {
			child, childOK := attrs[name].(types.List)
			plannedChild, plannedOK := plannedAttrs[name].(types.List)
			if childOK && plannedOK {
				attrs[name] = withPlannedIDs(ctx, child, plannedChild, childMatch, diags)
			}
		}
		matched, objectDiags := types.ObjectValue(object.AttributeTypes(ctx), attrs)
		diags.Append(objectDiags...)
		if objectDiags.HasError() {
			return request
		}
		elements = append(elements, matched)
	}
	out, listDiags := types.ListValue(request.ElementType(ctx), elements)
	diags.Append(listDiags...)
	if listDiags.HasError() {
		return request
	}
	return out
}

// sendRemovedParts sends each part of an object the configuration takes out as an explicit null,
// when the update sends the object at all, so an API that merges the object into the stored one
// removes it. A part is taken out when it is set in state and either null in the plan, or unknown in
// the plan (an Optional and Computed part with no plan modifier) and unset in the configuration.
// Parts that are objects or maps in both are walked the same way, so an entry removed from a map
// inside the object, or a part removed from one of its entries, is sent as null too. wire names a
// part whose request key differs from its Terraform name.
// keys is the object's wire path in the body, such as chart and then settings.
func sendRemovedParts(body map[string]interface{}, keys []string, plan, config, state types.Object, wire map[string]string) {
	for _, key := range keys[:len(keys)-1] {
		body, _ = body[key].(map[string]interface{})
	}
	sent, ok := body[keys[len(keys)-1]].(map[string]interface{})
	if !ok || plan.IsNull() || plan.IsUnknown() || state.IsNull() || state.IsUnknown() {
		return
	}
	nullRemovedParts(sent, plan, config, state, wire)
}

func nullRemovedParts(sent map[string]interface{}, plan, config, state attr.Value, wire map[string]string) {
	planned, configured, stored := partsOf(plan), partsOf(config), partsOf(state)
	for name, was := range stored {
		if was == nil || was.IsNull() || was.IsUnknown() {
			continue
		}
		key := name
		if alt, ok := wire[name]; ok {
			key = alt
		}
		now, ok := planned[name]
		set := configured[name]
		if !ok || now == nil || now.IsNull() || (now.IsUnknown() && (set == nil || set.IsNull())) {
			sent[key] = nil
			continue
		}
		if now.IsUnknown() || partsOf(now) == nil || partsOf(was) == nil {
			continue
		}
		if inner, ok := stringKeyed(sent[key]); ok {
			nullRemovedParts(inner, now, set, was, nil)
			sent[key] = inner
		}
	}
}

// objectAt is the object below o at names, or a null object when o or a step on the way isn't one.
func objectAt(o types.Object, names ...string) types.Object {
	for _, name := range names {
		if o.IsNull() || o.IsUnknown() {
			return types.ObjectNull(nil)
		}
		next, ok := o.Attributes()[name].(types.Object)
		if !ok {
			return types.ObjectNull(nil)
		}
		o = next
	}
	return o
}

// partsOf is an object's attributes or a map's entries, nil for any other value.
func partsOf(v attr.Value) map[string]attr.Value {
	switch t := v.(type) {
	case types.Object:
		if t.IsNull() || t.IsUnknown() {
			return nil
		}
		return t.Attributes()
	case types.Map:
		if t.IsNull() || t.IsUnknown() {
			return nil
		}
		return t.Elements()
	}
	return nil
}

// stringKeyed is a request map with string keys (a map of strings or numbers included) as one that
// can also hold a null.
func stringKeyed(v interface{}) (map[string]interface{}, bool) {
	if m, ok := v.(map[string]interface{}); ok {
		return m, true
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Map || rv.Type().Key().Kind() != reflect.String {
		return nil, false
	}
	out := make(map[string]interface{}, rv.Len())
	for _, k := range rv.MapKeys() {
		out[k.String()] = rv.MapIndex(k).Interface()
	}
	return out, true
}

// keepListItemIDs plans the stored list, ids included, when the planned items equal the stored ones
// apart from their read-only "id": for a list the API recreates whole when it's sent, the write then
// leaves it out, so the items keep their ids and a plan made for another change doesn't name it.
// A part planned as known after apply that the configuration leaves unset matches too: a plan made
// for a change elsewhere in the resource plans every such computed part that way. A change to one of
// rewrittenBy (rewritten_by) makes the API rewrite the list itself when it isn't sent, so the list is
// sent then, as the configuration has it.
func keepListItemIDs(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, p path.Path, rewrittenBy ...path.Path) {
	if resp.Diagnostics.HasError() || req.Plan.Raw.IsNull() || req.State.Raw.IsNull() {
		return
	}
	var planned, stored, configured types.List
	if resp.Plan.GetAttribute(ctx, p, &planned).HasError() || req.State.GetAttribute(ctx, p, &stored).HasError() || req.Config.GetAttribute(ctx, p, &configured).HasError() {
		return
	}
	if planned.IsNull() || planned.IsUnknown() || stored.IsNull() || stored.IsUnknown() || configured.IsUnknown() {
		return
	}
	if clearRemovedItemParts(ctx, req, resp, p, planned, configured, stored) {
		// The list changes and is sent: the API gives its items new ids.
		return
	}
	for _, other := range rewrittenBy {
		var planned, stored attr.Value
		if resp.Plan.GetAttribute(ctx, other, &planned).HasError() || req.State.GetAttribute(ctx, other, &stored).HasError() {
			return
		}
		if planned == nil || planned.IsUnknown() || !planned.Equal(stored) {
			return
		}
	}
	plannedItems, storedItems, configuredItems := planned.Elements(), stored.Elements(), configured.Elements()
	if len(plannedItems) != len(storedItems) {
		return
	}
	for i := range plannedItems {
		plannedItem, ok := plannedItems[i].(types.Object)
		storedItem, ok2 := storedItems[i].(types.Object)
		if !ok || !ok2 || plannedItem.IsNull() || plannedItem.IsUnknown() || storedItem.IsNull() {
			return
		}
		var configuredAttrs map[string]attr.Value
		if i < len(configuredItems) {
			if configuredItem, ok := configuredItems[i].(types.Object); ok {
				configuredAttrs = configuredItem.Attributes()
			}
		}
		storedAttrs := storedItem.Attributes()
		for name, value := range plannedItem.Attributes() {
			if name == "id" && (value.IsNull() || value.IsUnknown()) {
				continue
			}
			if !plannedAsStored(ctx, value, configuredAttrs[name], storedAttrs[name]) {
				return
			}
		}
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, p, stored)...)
}

// clearRemovedItemParts plans as null each part of a list item that the configuration set before
// (rememberConfiguredItems) and now takes out, while the item still holds it. Terraform would plan
// such a part from state, or as known after apply, as it does one the API fills in, and the part
// would stay. Reports whether it cleared one.
func clearRemovedItemParts(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, p path.Path, planned, configured, stored types.List) bool {
	plannedItems, configuredItems, storedItems := planned.Elements(), configured.Elements(), stored.Elements()
	cleared := false
	for i := range plannedItems {
		if i >= len(configuredItems) || i >= len(storedItems) {
			break
		}
		configuredItem, ok := configuredItems[i].(types.Object)
		storedItem, ok2 := storedItems[i].(types.Object)
		if !ok || !ok2 || configuredItem.IsNull() || configuredItem.IsUnknown() || storedItem.IsNull() || storedItem.IsUnknown() {
			continue
		}
		configuredAttrs := configuredItem.Attributes()
		for name, was := range storedItem.Attributes() {
			set, ok := configuredAttrs[name]
			if !ok || !set.IsNull() || was == nil || was.IsNull() || was.IsUnknown() ||
				!recordedIn(ctx, req.Private, configuredItemsKey, fmt.Sprintf("%s.%d.%s", p.String(), i, name)) {
				continue
			}
			null, err := was.Type(ctx).ValueFromTerraform(ctx, tftypes.NewValue(was.Type(ctx).TerraformType(ctx), nil))
			if err != nil {
				continue
			}
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, p.AtListIndex(i).AtName(name), null)...)
			cleared = true
		}
	}
	return cleared
}

// plannedAsStored reports whether a planned value is the stored one: equal where it is known, and
// known after apply only where the configuration leaves it unset, so the stored value is a plan
// Terraform accepts for it. A configured value not known yet never matches.
func plannedAsStored(ctx context.Context, planned, configured, stored attr.Value) bool {
	if planned == nil || stored == nil {
		return false
	}
	p, err := planned.ToTerraformValue(ctx)
	if err != nil {
		return false
	}
	s, err := stored.ToTerraformValue(ctx)
	if err != nil {
		return false
	}
	c := tftypes.Value{}
	if configured != nil {
		if c, err = configured.ToTerraformValue(ctx); err != nil {
			return false
		}
	}
	return tfPlannedAsStored(p, c, s)
}

func tfPlannedAsStored(planned, configured, stored tftypes.Value) bool {
	if !planned.IsKnown() {
		return configured.IsNull()
	}
	if planned.IsFullyKnown() {
		return planned.Equal(stored)
	}
	if !stored.IsKnown() || stored.IsNull() || planned.IsNull() {
		return false
	}
	switch {
	case planned.Type().Is(tftypes.Object{}) || planned.Type().Is(tftypes.Map{}):
		var p, c, s map[string]tftypes.Value
		if planned.As(&p) != nil || stored.As(&s) != nil {
			return false
		}
		if configured.IsKnown() && !configured.IsNull() && configured.As(&c) != nil {
			return false
		}
		if len(p) != len(s) {
			return false
		}
		for k, v := range p {
			sv, ok := s[k]
			if !ok || !tfPlannedAsStored(v, c[k], sv) {
				return false
			}
		}
		return true
	case planned.Type().Is(tftypes.List{}) || planned.Type().Is(tftypes.Tuple{}):
		var p, c, s []tftypes.Value
		if planned.As(&p) != nil || stored.As(&s) != nil {
			return false
		}
		if configured.IsKnown() && !configured.IsNull() && configured.As(&c) != nil {
			return false
		}
		if len(p) != len(s) {
			return false
		}
		for i := range p {
			cv := tftypes.Value{}
			if i < len(c) {
				cv = c[i]
			}
			if !tfPlannedAsStored(p[i], cv, s[i]) {
				return false
			}
		}
		return true
	}
	return false
}
