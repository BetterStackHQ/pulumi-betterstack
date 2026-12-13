package provider

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// The API stores a zone under one name and may return it under the other: the versions before
// IANA IDs return the Rails name ("Tokyo" for "Asia/Tokyo"), the current ones the IANA ID. A
// configuration may spell the zone either way, top-level or in an escalation policy's steps: after
// a create or an import the plan is empty, and stays empty.
func TestAccATimeZoneUnderEitherNamePlansNoChange(t *testing.T) {
	topLevel := func(field string) func(map[string]interface{}, func(interface{}) interface{}) {
		return func(attrs map[string]interface{}, spell func(interface{}) interface{}) {
			attrs[field] = spell(attrs[field])
		}
	}
	inSteps := func(attrs map[string]interface{}, spell func(interface{}) interface{}) {
		steps, _ := attrs["steps"].([]interface{})
		for _, step := range steps {
			if m, ok := step.(map[string]interface{}); ok {
				m["wait_until_timezone"] = spell(m["wait_until_timezone"])
			}
		}
	}
	cases := []struct {
		tfType, record, body string
		respell              func(map[string]interface{}, func(interface{}) interface{})
	}{
		{"betterstack_monitor", "monitor", "url = \"https://example.com\"\n maintenance_timezone = %q\n", topLevel("maintenance_timezone")},
		{"betterstack_heartbeat", "heartbeat", "name = \"example\"\n period = 60\n grace = 60\n maintenance_timezone = %q\n", topLevel("maintenance_timezone")},
		{"betterstack_status_page", "status_page", "company_name = \"example\"\n subdomain = \"example-page\"\n timezone = %q\n", topLevel("timezone")},
		{"betterstack_escalation_policy", "escalation_policy", "name = \"example\"\n steps = [{ type = \"escalation\", wait_until_time = \"08:00\", wait_until_timezone = %q, severity_id = \"1\", step_members = [{ type = \"current_on_call\" }] }]\n", inSteps},
	}
	// Each way the API may answer: the Rails name for the IANA ID, or the IANA ID for the Rails name.
	answers := map[string]map[string]string{"returns the Rails name": {"Asia/Tokyo": "Tokyo"}, "returns the IANA ID": {"Tokyo": "Asia/Tokyo"}}
	for _, tc := range cases {
		for answer, renames := range answers {
			for _, zone := range []string{"Asia/Tokyo", "Tokyo"} {
				t.Run(tc.tfType+"/"+answer+"/"+zone, func(t *testing.T) {
					mock := newMockAPI(t)
					respell := tc.respell
					mock.AfterWrite(tc.record, func(attrs map[string]interface{}) {
						respell(attrs, func(v interface{}) interface{} {
							if s, ok := v.(string); ok {
								if other, ok := renames[s]; ok {
									return other
								}
							}
							return v
						})
					})
					addr := tc.tfType + ".test"
					res := fmt.Sprintf("resource %q \"test\" {\n %s}\n", tc.tfType, fmt.Sprintf(tc.body, zone))
					created := providerConfig(mock.URL()) + res
					forget := providerConfig(mock.URL()) + "removed {\n from = " + addr + "\n lifecycle {\n destroy = false\n }\n}\n"
					imported := providerConfig(mock.URL()) + "import {\n to = " + addr + "\n id = \"1\"\n}\n" + res
					resource.Test(t, resource.TestCase{
						ProtoV6ProviderFactories: testProviderFactories,
						Steps: []resource.TestStep{
							{Config: created},
							{Config: created, PlanOnly: true},
							{Config: forget},
							{
								Config: imported,
								ConfigPlanChecks: resource.ConfigPlanChecks{
									PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionNoop)},
								},
							},
							{Config: imported, PlanOnly: true},
							// A real change still plans as one, and leaves nothing to plan after it.
							{
								Config: providerConfig(mock.URL()) + strings.Replace(res, zone, "Europe/Prague", 1),
								ConfigPlanChecks: resource.ConfigPlanChecks{
									PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)},
								},
							},
							{Config: providerConfig(mock.URL()) + strings.Replace(res, zone, "Europe/Prague", 1), PlanOnly: true},
							{Config: forget},
						},
					})
				})
			}
		}
	}
}
