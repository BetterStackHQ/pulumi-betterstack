package provider

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// filledCases are the attributes the API sets by itself: from another one the configuration may
// send instead (alias, fills: in the schema), such as the group a dashboard created with
// resource_group_name lands in, or without this object's request (no alias,
// terraform_kept_until_removed:), such as a monitor's expiration settings copied across its domain.
// filled is the value the API sets, configured one the configuration sets, each as HCL and as state.
var filledCases = []struct {
	resource, target, alias, filled, filledState, configured string
	filledAPI                                                interface{}
}{
	{"dashboard", "dashboard_group_id", "resource_group_name", "\"example\"", "filled-example", "\"configured\"", nil},
	{"monitor", "expiration_escalation_policy_id", "", "example", "example", "\"configured\"", "example"},
	{"monitor", "ssl_expiration", "", "1", "1", "2", 1},
	{"monitor", "domain_expiration", "", "1", "1", "2", 1},
	{"status_page", "logo_url", "logo_remote_url", "\"example\"", "filled-example", "\"configured\"", nil},
	{"status_page", "dark_logo_url", "dark_logo_remote_url", "\"example\"", "filled-example", "\"configured\"", nil},
}

// A second apply keeps what the API set, and removing what set it clears it: planned as a plain
// optional attribute, the target would plan null and the update would send that null, undoing the
// value while every later plan shows nothing.
func TestAccFilledAttributeStaysUntilRemoved(t *testing.T) {
	for _, fc := range filledCases {
		fc := fc
		var tc *smokeCase
		for i := range smokeCases {
			if smokeCases[i].name == fc.resource {
				tc = &smokeCases[i]
			}
		}
		if tc == nil {
			t.Fatalf("no smoke case for %s", fc.resource)
		}
		t.Run(fc.resource+"."+fc.target, func(t *testing.T) {
			mock := newMockAPI(t)
			if tc.seed != nil {
				if err := tc.seed(mock); err != nil {
					t.Fatal(err)
				}
			}
			mock.InjectItemFields(tc.name, tc.computedFields)
			with := func(line string) string {
				end := strings.LastIndex(tc.createConfig, "}")
				return providerConfig(mock.URL()) + tc.createConfig[:end] + "  " + line + "\n" + tc.createConfig[end:]
			}
			without := providerConfig(mock.URL()) + tc.createConfig
			var steps []resource.TestStep
			if fc.alias != "" {
				if tc.settle != nil {
					mock.InjectOnCreate(tc.name, tc.settle)
				}
				mock.AfterWrite(fc.resource, func(attrs map[string]interface{}) {
					if v, ok := attrs[fc.alias].(string); ok && v != "" {
						attrs[fc.target] = fc.filledState
						delete(attrs, fc.alias)
					}
				})
				aliased := with(fc.alias + " = " + fc.filled)
				steps = []resource.TestStep{
					{Config: aliased},
					{Config: aliased, PlanOnly: true, ExpectNonEmptyPlan: false},
					{Config: aliased, Check: resource.TestCheckResourceAttr(tc.addr, fc.target, fc.filledState)},
				}
			} else {
				settle := map[string]interface{}{}
				for k, v := range tc.settle {
					settle[k] = v
				}
				settle[fc.target] = fc.filledAPI
				mock.InjectOnCreate(tc.name, settle)
				configured := with(fc.target + " = " + fc.configured)
				steps = []resource.TestStep{
					{Config: without},
					{Config: without, PlanOnly: true, ExpectNonEmptyPlan: false},
					{Config: without, Check: resource.TestCheckResourceAttr(tc.addr, fc.target, fc.filledState)},
					{Config: configured},
				}
			}
			steps = append(steps,
				resource.TestStep{
					Config: without,
					ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(tc.addr, plancheck.ResourceActionUpdate),
					}},
					Check: resource.TestCheckNoResourceAttr(tc.addr, fc.target),
				},
				resource.TestStep{Config: without, PlanOnly: true, ExpectNonEmptyPlan: false},
			)
			resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: testProviderFactories, Steps: steps})
		})
	}
}
