package provider

// Reading state that an earlier release of this provider wrote. A release that had no type for an
// attribute (a free-form object, Terraform's dynamic type) stored its value with the value's type
// beside it, as {"value": {...}, "type": ["object", {...}]}. Once the attribute has a type, such as
// a map of strings, that wrapper no longer decodes, and Terraform refuses the whole state. A resource
// that gave an attribute a type raises its schema version (terraform_projection state_version), and
// every earlier version is read here: each wrapped value where the schema now has a type is replaced
// by the value inside it. A resource that renamed an attribute (a parent's terraform_old_name:) passes
// the new name's old name in renames, and an earlier state's value under the old name is read into the
// new one too. Nothing here knows a resource.

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// typedStateUpgraders reads every state version below the schema's own with upgradeTypedState.
func typedStateUpgraders(ctx context.Context, s schema.Schema, renames map[string]string) map[int64]resource.StateUpgrader {
	upgraders := map[int64]resource.StateUpgrader{}
	for version := int64(0); version < s.Version; version++ {
		upgraders[version] = resource.StateUpgrader{StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
			upgradeTypedState(ctx, s, renames, req, resp)
		}}
	}
	return upgraders
}

func upgradeTypedState(ctx context.Context, s schema.Schema, renames map[string]string, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
	if req.RawState == nil || len(req.RawState.JSON) == 0 {
		resp.Diagnostics.AddError("Unable to Upgrade Resource State", "The saved state has no JSON to read.")
		return
	}
	stateType := s.Type().TerraformType(ctx)
	upgraded, err := unwrapTypedStateJSON(req.RawState.JSON, stateType, renames)
	if err != nil {
		resp.Diagnostics.AddError("Unable to Upgrade Resource State", "The saved state isn't valid JSON: "+err.Error())
		return
	}
	// As when the version matches: an attribute a later release removed is left out of the state.
	value, err := tftypes.ValueFromJSONWithOpts(upgraded, stateType, tftypes.ValueFromJSONOpts{IgnoreUndefinedAttributes: true})
	if err != nil {
		resp.Diagnostics.AddError("Unable to Upgrade Resource State", "The saved state doesn't match the resource's attributes: "+err.Error())
		return
	}
	resp.State.Raw = value
}

// unwrapTypedStateJSON returns the state JSON with each dynamic wrapper replaced by its value
// wherever stateType has a type. Numbers keep their exact digits.
func unwrapTypedStateJSON(raw []byte, stateType tftypes.Type, renames map[string]string) ([]byte, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var state interface{}
	if err := decoder.Decode(&state); err != nil {
		return nil, err
	}
	if object, ok := state.(map[string]interface{}); ok {
		for name, old := range renames {
			if object[name] == nil {
				object[name] = object[old]
			}
		}
	}
	return json.Marshal(unwrapDynamic(state, stateType))
}

func unwrapDynamic(value interface{}, t tftypes.Type) interface{} {
	if t == nil || t.Is(tftypes.DynamicPseudoType) {
		return value
	}
	if inner, ok := dynamicWrapper(value, t); ok {
		value = inner
	}
	switch typed := t.(type) {
	case tftypes.Object:
		if object, ok := value.(map[string]interface{}); ok {
			for name, attributeType := range typed.AttributeTypes {
				if v, ok := object[name]; ok {
					object[name] = unwrapDynamic(v, attributeType)
				}
			}
		}
	case tftypes.Map:
		if object, ok := value.(map[string]interface{}); ok {
			for key, v := range object {
				object[key] = unwrapDynamic(v, typed.ElementType)
			}
		}
	case tftypes.List:
		value = unwrapDynamicItems(value, func(int) tftypes.Type { return typed.ElementType })
	case tftypes.Set:
		value = unwrapDynamicItems(value, func(int) tftypes.Type { return typed.ElementType })
	case tftypes.Tuple:
		value = unwrapDynamicItems(value, func(i int) tftypes.Type {
			if i < len(typed.ElementTypes) {
				return typed.ElementTypes[i]
			}
			return nil
		})
	}
	return value
}

func unwrapDynamicItems(value interface{}, itemType func(int) tftypes.Type) interface{} {
	items, ok := value.([]interface{})
	if !ok {
		return value
	}
	for i, item := range items {
		items[i] = unwrapDynamic(item, itemType(i))
	}
	return items
}

// dynamicWrapper is the value inside {"value": ..., "type": [...]}, the form Terraform stores a
// dynamic object, map or list in. A typed value never has that form: a map of strings can't hold a
// list under "type", and an object whose only attributes are value and type is kept as it is.
func dynamicWrapper(value interface{}, t tftypes.Type) (interface{}, bool) {
	wrapper, ok := value.(map[string]interface{})
	if !ok || len(wrapper) != 2 {
		return nil, false
	}
	inner, hasValue := wrapper["value"]
	if _, typeIsList := wrapper["type"].([]interface{}); !hasValue || !typeIsList {
		return nil, false
	}
	if object, ok := t.(tftypes.Object); ok {
		_, ownValue := object.AttributeTypes["value"]
		_, ownType := object.AttributeTypes["type"]
		if ownValue && ownType && len(object.AttributeTypes) == 2 {
			return nil, false
		}
	}
	return inner, true
}
