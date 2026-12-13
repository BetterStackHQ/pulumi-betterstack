package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// A schema shaped like the released attributes that gained a type: a map of strings that was a
// dynamic value, a list of objects with a map of strings, a dynamic value that stays dynamic, and
// an object whose own attributes are value and type.
func upgradeTestSchema() schema.Schema {
	return schema.Schema{
		Version: 1,
		Attributes: map[string]schema.Attribute{
			"id":       schema.StringAttribute{Computed: true},
			"cache_id": schema.StringAttribute{Optional: true, Computed: true},
			"proxy_id": schema.StringAttribute{Optional: true, Computed: true},
			"metadata": schema.MapAttribute{Optional: true, ElementType: types.StringType},
			"pools": schema.ListNestedAttribute{Computed: true, NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
				"name":   schema.StringAttribute{Computed: true},
				"labels": schema.MapAttribute{Computed: true, ElementType: types.StringType},
			}}},
			"details": schema.DynamicAttribute{Computed: true},
			"pair": schema.SingleNestedAttribute{Optional: true, Attributes: map[string]schema.Attribute{
				"value": schema.StringAttribute{Optional: true},
				"type":  schema.ListAttribute{Optional: true, ElementType: types.StringType},
			}},
		},
	}
}

func upgradeTestState(t *testing.T, raw string) tftypes.Value {
	t.Helper()
	return upgradeTestStateRenaming(t, raw, nil)
}

func upgradeTestStateRenaming(t *testing.T, raw string, renames map[string]string) tftypes.Value {
	t.Helper()
	ctx := context.Background()
	s := upgradeTestSchema()
	upgraders := typedStateUpgraders(ctx, s, renames)
	if len(upgraders) != 1 {
		t.Fatalf("a version 1 schema reads one earlier version, got %d", len(upgraders))
	}
	stateType := s.Type().TerraformType(ctx)
	resp := resource.UpgradeStateResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(stateType, nil)}}
	upgraders[0].StateUpgrader(ctx, resource.UpgradeStateRequest{RawState: &tfprotov6.RawState{JSON: []byte(raw)}}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("upgrade failed: %v", resp.Diagnostics)
	}
	return resp.State.Raw
}

func attribute(t *testing.T, value tftypes.Value, path ...interface{}) tftypes.Value {
	t.Helper()
	p := tftypes.NewAttributePath()
	for _, step := range path {
		switch s := step.(type) {
		case string:
			p = p.WithAttributeName(s)
		case int:
			p = p.WithElementKeyInt(s)
		}
	}
	found, _, err := tftypes.WalkAttributePath(value, p)
	if err != nil {
		t.Fatalf("%v: %v", p, err)
	}
	return found.(tftypes.Value)
}

func stringMap(t *testing.T, value tftypes.Value) map[string]string {
	t.Helper()
	var elements map[string]tftypes.Value
	if err := value.As(&elements); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for key, element := range elements {
		var s string
		if err := element.As(&s); err != nil {
			t.Fatal(err)
		}
		out[key] = s
	}
	return out
}

// The state a released provider wrote for a free-form attribute holds a dynamic wrapper, which reads
// as the typed value.
func TestUpgradeTypedStateUnwrapsDynamicValues(t *testing.T) {
	state := upgradeTestState(t, `{
		"id": "3",
		"metadata": {"value": {"app": "shop", "env": "production"}, "type": ["object", {"app": "string", "env": "string"}]},
		"pools": [{"name": "default", "labels": {"value": {"role": "web"}, "type": ["object", {"role": "string"}]}}],
		"details": {"value": {"from": "AM1"}, "type": ["object", {"from": "string"}]},
		"removed_attribute": "kept out"
	}`)
	if got := stringMap(t, attribute(t, state, "metadata")); got["app"] != "shop" || got["env"] != "production" || len(got) != 2 {
		t.Fatalf("metadata: %v", got)
	}
	if got := stringMap(t, attribute(t, state, "pools", 0, "labels")); got["role"] != "web" || len(got) != 1 {
		t.Fatalf("labels: %v", got)
	}
	if details := attribute(t, state, "details"); details.IsNull() {
		t.Fatal("a dynamic attribute keeps its wrapped value")
	}
}

// State written after the attribute had its type, and empty or null values, read unchanged.
func TestUpgradeTypedStateKeepsTypedValues(t *testing.T) {
	state := upgradeTestState(t, `{
		"id": "3",
		"metadata": {"type": "web", "value": "shop"},
		"pools": [{"name": "default", "labels": {}}],
		"details": null,
		"pair": {"value": "x", "type": ["a", "b"]}
	}`)
	if got := stringMap(t, attribute(t, state, "metadata")); got["type"] != "web" || got["value"] != "shop" {
		t.Fatalf("a map whose keys are type and value is a map: %v", got)
	}
	var pairValue string
	if err := attribute(t, state, "pair", "value").As(&pairValue); err != nil || pairValue != "x" {
		t.Fatalf("an object with value and type attributes is that object: %q %v", pairValue, err)
	}
	if got := stringMap(t, attribute(t, state, "pools", 0, "labels")); len(got) != 0 {
		t.Fatalf("labels: %v", got)
	}
	state = upgradeTestState(t, `{"id": "3", "metadata": {"value": {}, "type": ["object", {}]}, "pools": null}`)
	if got := attribute(t, state, "metadata"); got.IsNull() {
		t.Fatal("an empty object stays an empty map")
	}
}

func stringAttribute(t *testing.T, state tftypes.Value, name string) string {
	t.Helper()
	var got string
	if err := attribute(t, state, name).As(&got); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return got
}

// A renamed attribute reads an earlier state's value under its old name, which the old name keeps too,
// so a configuration that still sets the old name plans no change.
func TestUpgradeTypedStateReadsRenamedAttribute(t *testing.T) {
	renames := map[string]string{"cache_id": "proxy_id"}
	state := upgradeTestStateRenaming(t, `{"id": "3", "proxy_id": "17642217"}`, renames)
	if got := stringAttribute(t, state, "cache_id"); got != "17642217" {
		t.Fatalf("cache_id: %q", got)
	}
	if got := stringAttribute(t, state, "proxy_id"); got != "17642217" {
		t.Fatalf("proxy_id: %q", got)
	}
	// A state that already has the new name keeps its value.
	state = upgradeTestStateRenaming(t, `{"id": "3", "cache_id": "a", "proxy_id": "b"}`, renames)
	if got := stringAttribute(t, state, "cache_id"); got != "a" {
		t.Fatalf("cache_id: %q", got)
	}
}
