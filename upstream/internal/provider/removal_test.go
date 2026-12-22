package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Removing a setting is never silent: the plan shows it going away, or a warning says that Better Stack
// keeps the value for now. This plans every removal of every resource the way Terraform core does, from
// a state that holds every setting, so a new setting that would stay without a word fails here.
func TestARemovedSettingShowsInThePlanOrWarns(t *testing.T) {
	server := providerserver.NewProtocol6(New("test")())()
	schemas, err := server.GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for name, schema := range schemas.ResourceSchemas {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			server := offlineServer(t)
			attributes := removalAttrs(schema.Block.Attributes)
			roots := []string{""} // one nested attribute at a time, since some exclude each other
			for _, a := range attributes {
				if a.NestedType != nil && (a.Optional || a.Required) {
					roots = append(roots, a.Name)
				}
			}
			// A setting is silent only when no seed shows its removal: one of a boolean's two values is its
			// default. The second seed tries only what the first found silent.
			var silent map[string]bool
			for seed := 1; seed <= 2; seed++ {
				only, skip := silent, map[string]bool{}
				silent = map[string]bool{}
				for _, root := range roots {
					checkRemovals(t, server, name, schema.ValueType(), attributes, seed, root, skip, only, func(target string) { silent[target] = true })
				}
			}
			for target := range silent {
				t.Errorf("%s: removing %s plans no change to it and doesn't warn", name, target)
			}
		})
	}
}

func checkRemovals(t *testing.T, server tfprotov6.ProviderServer, name string, typ tftypes.Type, attributes removalAttrs, seed int, root string, skip, only map[string]bool, silent func(target string)) {
	values := map[string]removalValue{}
	for _, a := range attributes {
		values[a.Name] = filled(a, seed)
		// A deprecated name for another setting holds the same value, which the other keeps.
		if skip[a.Name] || a.Deprecated || (a.NestedType != nil && a.Name != root && !a.Required) {
			values[a.Name] = tftypes.NewValue(a.ValueType(), nil)
		}
	}
	state := tftypes.NewValue(typ, values)
	full := configOf(attributes, state)
	private := appliedRecord(t, name, full)
	plan := func(config removalValue, private []byte) (*tfprotov6.PlanResourceChangeResponse, removalValue, []string) {
		return plannedRemoval(t, server, name, typ, attributes, state, config, private)
	}

	_, _, said := plan(full, private)
	for _, message := range said {
		if m := regexp.MustCompile(`(\w+) applies only when`).FindStringSubmatch(message); m != nil && !skip[m[1]] {
			skip[m[1]] = true
			checkRemovals(t, server, name, typ, attributes, seed, root, skip, only, silent)
			return
		}
	}
	if warned := removalWarnings(said); len(warned) > 0 {
		t.Errorf("an unchanged configuration warns: %v", warned)
	}

	for _, a := range attributes {
		if mine := a.NestedType != nil && a.Name == root; skip[a.Name] || (root == "" && a.NestedType != nil && (a.Optional || a.Required)) || (root != "" && !mine) {
			continue
		}
		// Each removal is planned on its own, in parallel: a large schema takes long to plan.
		var wg sync.WaitGroup
		var mu sync.Mutex
		slots := make(chan struct{}, runtime.NumCPU())
		for _, target := range removable(removalAttrs{a}, nil) {
			was, ok := valueAt(full, target.path)
			if !ok || was.IsNull() || (only != nil && !only[target.name()]) {
				continue
			}
			wg.Add(1)
			slots <- struct{}{}
			go func() {
				defer func() { <-slots; wg.Done() }()
				checkRemoval(t, server, name, typ, attributes, state, full, private, target, was, seed, func(target string) { mu.Lock(); defer mu.Unlock(); silent(target) })
			}()
		}
		wg.Wait()
		items, ok := valueAt(full, []string{a.Name})
		if only != nil || !ok || a.NestedType == nil || len(itemsOf(items)) != 2 {
			continue
		}
		for what, changed := range map[string][]removalValue{
			"removing the first item": itemsOf(items)[1:], "removing the last item": itemsOf(items)[:1],
			"reordering the items": {itemsOf(items)[1], itemsOf(items)[0]},
			"adding an item":       {filledItem(a, seed+5), itemsOf(items)[0], itemsOf(items)[1]},
		} {
			_, _, said := plan(withValueAt(full, []string{a.Name}, tftypes.NewValue(items.Type(), changed)), private)
			if warned := removalWarnings(said); len(warned) > 0 {
				t.Errorf("%s of %s warns %v", what, a.Name, warned)
			}
		}
	}
}

// checkRemoval plans one setting's removal and reports it silent when the plan neither shows it nor warns.
func checkRemoval(t *testing.T, server tfprotov6.ProviderServer, name string, typ tftypes.Type, attributes removalAttrs, state, full removalValue, private []byte, target removalTarget, was removalValue, seed int, silent func(target string)) {
	source := resourceSource(t, name)
	top := target.path[0]
	if len(target.path) == 1 && slices.Contains(quotedIn(source, `resourcevalidator\.(?:AtLeastOneOf|ExactlyOneOf)\(((?:path\.MatchRoot\("[^"]+"\),?\s*)+)\)`), top) {
		return // one of settings that at least one of is required: setting another takes over
	}
	null := tftypes.NewValue(was.Type(), nil)
	if len(target.path) == 1 {
		for _, a := range attributes {
			if a.Name == top && a.Type != nil && a.Type.Is(tftypes.DynamicPseudoType) {
				null = tftypes.NewValue(tftypes.DynamicPseudoType, nil) // as Terraform sends an unset free-form value
			}
		}
	}
	config := withValueAt(full, target.path, null)
	if len(target.path) == 1 {
		// A setting another one fills in goes with it, or the other keeps it set.
		for _, filler := range quotedIn(source, `"`+top+`":\s+schema\.\w+\{[^\n]*keepFilledString\{fillers: \[\]string\{([^}]*)\}`) {
			if v, ok := valueAt(config, []string{filler}); ok {
				config = withValueAt(config, []string{filler}, tftypes.NewValue(v.Type(), nil))
			}
		}
	}
	response, planned, said := plannedRemoval(t, server, name, typ, attributes, state, config, private)
	if slices.ContainsFunc(said, func(s string) bool { return strings.HasPrefix(s, "ERROR") }) || len(response.RequiresReplace) > 0 {
		return // refused, or created again without it
	}
	held, _ := valueAt(state, target.path)
	next, there := valueAt(planned, target.path)
	shown := !there || !next.IsKnown() || !next.Equal(held)
	warned := slices.ContainsFunc(removalWarnings(said), func(s string) bool { return strings.Contains(s, target.name()) })
	if !shown && !warned && !createOnly(t, server, name, typ, attributes, state, full, target, seed, private) {
		silent(target.name())
	}
	if len(removalWarnings(said)) == 0 {
		return // only a record of what was configured warns
	}
	if _, _, said := plannedRemoval(t, server, name, typ, attributes, state, config, nil); len(removalWarnings(said)) > 0 {
		t.Errorf("removing %s warns without a record that the configuration set it", target.name())
	}
}

// resourceSource is the generated code of a resource, where the test reads what each apply records.
func resourceSource(t *testing.T, name string) []byte {
	file := "resource_" + strings.TrimPrefix(name, "betterstack_") + ".go"
	source, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		// A preview resource's file, built only with the preview tag.
		source, err = os.ReadFile("preview_" + file)
	}
	if err != nil {
		t.Error(err)
	}
	return source
}

// quotedIn is every quoted name in the first group of each match of expression.
func quotedIn(source []byte, expression string) (names []string) {
	for _, m := range regexp.MustCompile(expression).FindAllSubmatch(source, -1) {
		for _, n := range regexp.MustCompile(`"([^"]+)"`).FindAllSubmatch(m[1], -1) {
			names = append(names, string(n[1]))
		}
	}
	return
}

// appliedRecord is the private state an apply of config leaves, from the same code.
func appliedRecord(t *testing.T, name string, config removalValue) []byte {
	source := resourceSource(t, name)
	quoted := func(expression string) []string { return quotedIn(source, expression) }
	configured, items, parts := []string{}, []string{}, map[string]interface{}{}
	for attribute, value := range entriesOf(config) {
		if value.IsNull() {
			continue
		}
		if slices.Contains(quoted(`(?:Remembered|KeptOnRemoval) = \[\]string\{([^}]*)\}`), attribute) {
			configured = append(configured, attribute)
			if value.Type().Is(tftypes.Object{}) {
				for part, v := range entriesOf(value) {
					if !v.IsNull() {
						configured = append(configured, attribute+"."+part)
					}
				}
			}
		}
		if slices.Contains(quoted(`rememberConfiguredItems\(ctx, req.Config, resp.Private, \[\]string\{([^}]*)\}`), attribute) {
			for i, item := range itemsOf(value) {
				for part, v := range entriesOf(item) {
					if !v.IsNull() {
						items = append(items, fmt.Sprintf("%s.%d.%s", attribute, i, part))
					}
				}
			}
		}
		if p := configuredParts(value); p != true && p != nil {
			parts[attribute] = p
		}
	}
	record := map[string][]byte{}
	for key, value := range map[string]interface{}{"configured": configured, "configured_items": items, configuredPartsKey: parts} {
		if key == configuredPartsKey && !strings.Contains(string(source), "rememberConfiguredParts(") {
			continue
		}
		record[key], _ = json.Marshal(value)
	}
	private, _ := json.Marshal(record)
	return private
}

// createOnly reports whether changing the setting creates the resource again, or is refused (a team):
// removing it can't change the resource, and the documentation says so.
func createOnly(t *testing.T, server tfprotov6.ProviderServer, name string, typ tftypes.Type, attributes removalAttrs, state, full removalValue, target removalTarget, seed int, private []byte) bool {
	was, _ := valueAt(full, target.path)
	other := filledScalar("", was.Type(), seed+5)
	response, _, said := plannedRemoval(t, server, name, typ, attributes, state, withValueAt(full, target.path, other), private)
	return len(response.RequiresReplace) > 0 || slices.ContainsFunc(said, func(s string) bool { return strings.HasPrefix(s, "ERROR") })
}

func plannedRemoval(t *testing.T, server tfprotov6.ProviderServer, name string, typ tftypes.Type, attributes removalAttrs, state, config removalValue, private []byte) (*tfprotov6.PlanResourceChangeResponse, removalValue, []string) {
	// t.Error, not t.Fatal: removals are planned off the test's goroutine.
	failed := func(err error) (*tfprotov6.PlanResourceChangeResponse, removalValue, []string) {
		t.Error(err)
		return &tfprotov6.PlanResourceChangeResponse{}, tftypes.NewValue(typ, nil), []string{"ERROR " + err.Error()}
	}
	values := [3]*tfprotov6.DynamicValue{}
	for i, v := range []removalValue{state, config, proposedState(attributes, state, config)} {
		d, err := tfprotov6.NewDynamicValue(typ, v)
		if err != nil {
			return failed(err)
		}
		values[i] = &d
	}
	response, err := server.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{TypeName: name, PriorState: values[0], Config: values[1], ProposedNewState: values[2], PriorPrivate: private})
	if err != nil {
		return failed(err)
	}
	var said []string
	for _, d := range response.Diagnostics {
		said = append(said, d.Severity.String()+" "+d.Summary+". "+d.Detail)
	}
	planned := tftypes.NewValue(typ, nil)
	if response.PlannedState != nil {
		if planned, err = response.PlannedState.Unmarshal(typ); err != nil {
			return failed(err)
		}
	}
	return response, planned, said
}

func removalWarnings(said []string) (warned []string) {
	for _, s := range said {
		if strings.HasPrefix(s, "WARNING Removing ") {
			warned = append(warned, s)
		}
	}
	return
}

// offlineServer is a configured provider whose API refuses every request.
func offlineServer(t *testing.T) tfprotov6.ProviderServer {
	server := providerserver.NewProtocol6(New("test")())()
	schemas, err := server.GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	typ := schemas.Provider.ValueType()
	settings := map[string]removalValue{}
	for name, t := range typ.(tftypes.Object).AttributeTypes {
		settings[name] = tftypes.NewValue(t, nil)
	}
	settings["api_token"], settings["endpoint"] = tftypes.NewValue(tftypes.String, "x"), tftypes.NewValue(tftypes.String, "http://127.0.0.1:1")
	settings["team_id"], settings["api_retry_max"] = tftypes.NewValue(tftypes.String, "t123"), tftypes.NewValue(tftypes.Number, 0)
	config, err := tfprotov6.NewDynamicValue(typ, tftypes.NewValue(typ, settings))
	if err != nil {
		t.Fatal(err)
	}
	if r, err := server.ConfigureProvider(context.Background(), &tfprotov6.ConfigureProviderRequest{Config: &config, TerraformVersion: "1.9.0"}); err != nil || len(r.Diagnostics) > 0 {
		t.Fatal(err, r)
	}
	return server
}

// removalTarget is an optional setting or part: its path, where #0 is an item and @k1 a map key.
type removalTarget struct {
	path []string
	set  bool
}

// name is its path as a warning writes it.
func (r removalTarget) name() string {
	out := ""
	for _, step := range r.path {
		switch {
		case step[0] == '#' && r.set:
			out += fmt.Sprintf("[%d]", anyItem)
		case step[0] == '#':
			out += "[" + step[1:] + "]"
		case step[0] == '@':
			out += `["` + step[1:] + `"]`
		default:
			out += "." + step
		}
	}
	return partName(strings.TrimPrefix(out, "."))
}

func removable(attributes removalAttrs, at []string) (out []removalTarget) {
	return removableIn(attributes, at, false)
}

func removableIn(attributes removalAttrs, at []string, set bool) (out []removalTarget) {
	for _, a := range attributes {
		p := append(slices.Clone(at), a.Name)
		if a.Optional {
			out = append(out, removalTarget{p, set})
		}
		if a.NestedType == nil || !(a.Optional || a.Required) {
			continue
		}
		inSet := set
		switch a.NestedType.Nesting {
		case tfprotov6.SchemaObjectNestingModeSet:
			p, inSet = append(slices.Clone(p), "#0"), true
		case tfprotov6.SchemaObjectNestingModeList:
			p = append(slices.Clone(p), "#0")
		case tfprotov6.SchemaObjectNestingModeMap:
			p = append(slices.Clone(p), "@k1")
		}
		out = append(out, removableIn(a.NestedType.Attributes, p, inSet)...)
	}
	return
}

func filledItem(a *tfprotov6.SchemaAttribute, seed int) removalValue {
	items := tftypes.NewValue(a.ValueType(), []removalValue{filledObject(a, seed)})
	only := removalAttrs{a}
	whole := tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{a.Name: items.Type()}}, map[string]removalValue{a.Name: items})
	return itemsOf(entriesOf(configOf(only, whole))[a.Name])[0]
}

type (
	removalValue = tftypes.Value
	removalAttrs = []*tfprotov6.SchemaAttribute
)

// filled is a value for an attribute: two items a list, two keys a map, and every part set.
func filled(a *tfprotov6.SchemaAttribute, n int) removalValue {
	if a.NestedType != nil {
		t := a.ValueType()
		switch a.NestedType.Nesting {
		case tfprotov6.SchemaObjectNestingModeSingle:
			return filledObject(a, n)
		case tfprotov6.SchemaObjectNestingModeMap:
			return tftypes.NewValue(t, map[string]removalValue{"k1": filledObject(a, n), "k2": filledObject(a, n+2)})
		case tfprotov6.SchemaObjectNestingModeSet:
			return tftypes.NewValue(t, []removalValue{filledObject(a, n), filledObject(a, n+2)})
		default:
			return tftypes.NewValue(t, []removalValue{filledObject(a, n), filledObject(a, n+2)})
		}
	}
	return filledScalar(a.Name, a.Type, n)
}

// filledPart is a nested attribute's value with one item: two at every level grow too large to plan.
func filledPart(a *tfprotov6.SchemaAttribute, n int) removalValue {
	if a.NestedType == nil {
		return filled(a, n)
	}
	t := a.ValueType()
	switch a.NestedType.Nesting {
	case tfprotov6.SchemaObjectNestingModeSingle:
		return filledObject(a, n)
	case tfprotov6.SchemaObjectNestingModeMap:
		return tftypes.NewValue(t, map[string]removalValue{"k1": filledObject(a, n)})
	}
	return tftypes.NewValue(t, []removalValue{filledObject(a, n)})
}

func elementObject(a *tfprotov6.SchemaAttribute) tftypes.Type {
	switch t := a.ValueType().(type) {
	case tftypes.List:
		return t.ElementType
	case tftypes.Set:
		return t.ElementType
	case tftypes.Map:
		return t.ElementType
	}
	return a.ValueType()
}

func filledObject(a *tfprotov6.SchemaAttribute, n int) removalValue {
	m := map[string]removalValue{}
	for _, c := range a.NestedType.Attributes {
		m[c.Name] = filledPart(c, n)
	}
	return tftypes.NewValue(elementObject(a), m)
}

func filledScalar(name string, t tftypes.Type, n int) removalValue {
	switch {
	case t.Is(tftypes.String):
		if name == "team_id" { // another team than the provider's
			return tftypes.NewValue(t, fmt.Sprintf("t45%d", n))
		}
		return tftypes.NewValue(t, fmt.Sprintf("v%d", n))
	case t.Is(tftypes.Number):
		return tftypes.NewValue(t, int64(100+n))
	case t.Is(tftypes.Bool):
		return tftypes.NewValue(t, n%2 == 0)
	case t.Is(tftypes.DynamicPseudoType):
		return tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{"k": tftypes.String}}, map[string]removalValue{"k": tftypes.NewValue(tftypes.String, fmt.Sprintf("v%d", n))})
	}
	switch tt := t.(type) {
	case tftypes.List:
		return tftypes.NewValue(t, []removalValue{filledScalar("", tt.ElementType, n), filledScalar("", tt.ElementType, n+1)})
	case tftypes.Set:
		return tftypes.NewValue(t, []removalValue{filledScalar("", tt.ElementType, n), filledScalar("", tt.ElementType, n+1)})
	case tftypes.Map:
		return tftypes.NewValue(t, map[string]removalValue{"k1": filledScalar("", tt.ElementType, n), "k2": filledScalar("", tt.ElementType, n+1)})
	case tftypes.Object:
		m := map[string]removalValue{}
		for k, e := range tt.AttributeTypes {
			m[k] = filledScalar(k, e, n)
		}
		return tftypes.NewValue(t, m)
	}
	panic(t.String())
}

func entriesOf(v removalValue) map[string]removalValue {
	m, c := map[string]removalValue{}, map[string]removalValue{}
	_ = v.As(&m)
	for k, e := range m {
		c[k] = e
	}
	return c
}

func itemsOf(v removalValue) []removalValue {
	var l []removalValue
	_ = v.As(&l)
	return append([]removalValue{}, l...)
}

func configOf(as removalAttrs, v removalValue) removalValue {
	if v.IsNull() || !v.IsKnown() {
		return v
	}
	m := entriesOf(v)
	for _, a := range as {
		if !a.Optional && !a.Required {
			m[a.Name] = tftypes.NewValue(a.ValueType(), nil)
		} else if a.NestedType != nil {
			m[a.Name] = eachObject(a, m[a.Name], func(_ string, o removalValue) removalValue { return configOf(a.NestedType.Attributes, o) })
		}
	}
	return tftypes.NewValue(v.Type(), m)
}

func eachObject(a *tfprotov6.SchemaAttribute, v removalValue, f func(string, removalValue) removalValue) removalValue {
	if v.IsNull() || !v.IsKnown() {
		return v
	}
	switch a.NestedType.Nesting {
	case tfprotov6.SchemaObjectNestingModeSingle:
		return f("", v)
	case tfprotov6.SchemaObjectNestingModeMap:
		m := entriesOf(v)
		for k := range m {
			m[k] = f(k, m[k])
		}
		return tftypes.NewValue(v.Type(), m)
	}
	l := itemsOf(v)
	for i := range l {
		l[i] = f(fmt.Sprint(i), l[i])
	}
	return tftypes.NewValue(v.Type(), l)
}

func proposedState(as removalAttrs, prior, config removalValue) removalValue {
	pm, cm, out := entriesOf(prior), entriesOf(config), map[string]removalValue{}
	for _, a := range as {
		p, ok := pm[a.Name]
		if !ok {
			p = tftypes.NewValue(a.ValueType(), nil)
		}
		c := cm[a.Name]
		switch {
		case a.Computed && c.IsNull():
			out[a.Name] = p
			if a.Optional && a.NestedType != nil && holdsNonComputed(a, p) {
				out[a.Name] = c
			}
		case a.NestedType != nil:
			out[a.Name] = proposedNestedState(a, p, c)
		default:
			out[a.Name] = c
		}
	}
	return tftypes.NewValue(config.Type(), out)
}

func holdsNonComputed(a *tfprotov6.SchemaAttribute, v removalValue) bool {
	found := false
	eachObject(a, v, func(_ string, o removalValue) removalValue {
		m := entriesOf(o)
		for _, c := range a.NestedType.Attributes {
			if m[c.Name].IsNull() {
				continue
			}
			if !c.Computed || (c.NestedType != nil && holdsNonComputed(c, m[c.Name])) {
				found = true
			}
		}
		return o
	})
	return found
}

func proposedNestedState(a *tfprotov6.SchemaAttribute, p, c removalValue) removalValue {
	if c.IsNull() || !c.IsKnown() {
		return c
	}
	as := a.NestedType.Attributes
	null := func() removalValue { return tftypes.NewValue(elementObject(a), nil) }
	switch a.NestedType.Nesting {
	case tfprotov6.SchemaObjectNestingModeSingle:
		return proposedState(as, p, c)
	case tfprotov6.SchemaObjectNestingModeMap:
		pm := entriesOf(p)
		return eachObject(a, c, func(k string, o removalValue) removalValue {
			if q, ok := pm[k]; ok {
				return proposedState(as, q, o)
			}
			return proposedState(as, null(), o)
		})
	case tfprotov6.SchemaObjectNestingModeSet:
		pl := itemsOf(p)
		used := map[int]bool{}
		return eachObject(a, c, func(_ string, o removalValue) removalValue {
			for i, q := range pl {
				if !used[i] && validPrior(as, q, o) {
					used[i] = true
					return proposedState(as, q, o)
				}
			}
			return proposedState(as, null(), o)
		})
	}
	pl := itemsOf(p)
	i := -1
	return eachObject(a, c, func(_ string, o removalValue) removalValue {
		i++
		if i < len(pl) {
			return proposedState(as, pl[i], o)
		}
		return proposedState(as, null(), o)
	})
}

func validPrior(as removalAttrs, p, c removalValue) bool {
	pm, cm := entriesOf(p), entriesOf(c)
	for _, a := range as {
		x, y := pm[a.Name], cm[a.Name]
		if x.Equal(y) || (a.Computed && y.IsNull()) {
			continue
		}
		if a.NestedType != nil && a.NestedType.Nesting == tfprotov6.SchemaObjectNestingModeSingle && !x.IsNull() && !y.IsNull() && validPrior(a.NestedType.Attributes, x, y) {
			continue
		}
		return false
	}
	return true
}

func valueAt(v removalValue, path []string) (removalValue, bool) {
	for _, s := range path {
		if v.IsNull() || !v.IsKnown() {
			return v, true
		}
		if strings.HasPrefix(s, "#") {
			l := itemsOf(v)
			i := int(s[1] - '0')
			if i >= len(l) {
				return removalValue{}, false
			}
			v = l[i]
			continue
		}
		m := entriesOf(v)
		n, ok := m[strings.TrimPrefix(s, "@")]
		if !ok {
			return removalValue{}, false
		}
		v = n
	}
	return v, true
}

func withValueAt(v removalValue, path []string, to removalValue) removalValue {
	if len(path) == 0 {
		return to
	}
	s := path[0]
	if strings.HasPrefix(s, "#") {
		l := itemsOf(v)
		i := int(s[1] - '0')
		l[i] = withValueAt(l[i], path[1:], to)
		return tftypes.NewValue(v.Type(), l)
	}
	m := entriesOf(v)
	m[strings.TrimPrefix(s, "@")] = withValueAt(m[strings.TrimPrefix(s, "@")], path[1:], to)
	return tftypes.NewValue(v.Type(), m)
}

// A set has no order, so each configured item must be held against a record of its own: an item that
// never set a part, next to one that did, is not a removal, while a part gone from one of them is.
func TestASetItemIsHeldAgainstItsOwnRecord(t *testing.T) {
	item := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"id": tftypes.String, "scope": tftypes.String}}
	set := func(items ...[2]interface{}) tftypes.Value {
		var values []tftypes.Value
		for _, i := range items {
			values = append(values, tftypes.NewValue(item, map[string]tftypes.Value{"id": tftypes.NewValue(tftypes.String, i[0]), "scope": tftypes.NewValue(tftypes.String, i[1])}))
		}
		return tftypes.NewValue(tftypes.Set{ElementType: item}, values)
	}
	applied := []interface{}{map[string]interface{}{"id": true, "scope": true}, map[string]interface{}{"id": true}}
	// The API filled a scope the second item never set.
	stored := set([2]interface{}{"1", "prod"}, [2]interface{}{"2", "filled"})
	at := path.Root("items")
	if removed := removedParts(applied, set([2]interface{}{"1", "prod"}, [2]interface{}{"2", nil}), stored, stored, at); len(removed) != 0 {
		t.Errorf("an unchanged configuration warns about %v", removed)
	}
	if removed := removedParts(applied, set([2]interface{}{"2", nil}, [2]interface{}{"1", "prod"}), stored, stored, at); len(removed) != 0 {
		t.Errorf("the same items in another order warn about %v", removed)
	}
	if removed := removedParts(applied, set([2]interface{}{"1", nil}, [2]interface{}{"2", nil}), stored, stored, at); len(removed) != 1 || removed[0].String() != at.AtListIndex(anyItem).AtName("scope").String() {
		t.Errorf("removing the first item's scope warns about %v, not once about scope from an item of items", removed)
	}
	if name := partName(at.AtListIndex(anyItem).AtName("scope").String()); name != "scope from an item of items" {
		t.Errorf("a set item's part is named %q", name)
	}
}
