package provider

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The API requires action_type on a branching escalation policy step, which it used to fill in: a
// configuration written before (an imported policy, one moved from the legacy provider) leaves it
// out. Such a step keeps the value of the stored step at its position, when that step holds every
// value it sets, and sends it on the next write. Any other branching step without it (a new one, or
// one a reorder, insert or removal moved) is refused at plan, before anything is sent.
func TestAccARequiredWhenFieldTheConfigurationLeavesOut(t *testing.T) {
	const addr = "betterstack_escalation_policy.test"
	window := `{ type = "time_branching", wait_before = 0, timezone = "Europe/Prague", days = ["mon"], time_from = "09:00", time_to = "17:00", escalation_policy_id = "777" }`
	matching := `{ type = "metadata_branching", wait_before = 0, metadata_key = "env", metadata_values = [{ type = "String", value = "prod" }] }`
	weekend := `{ type = "time_branching", wait_before = 0, timezone = "Europe/Prague", days = ["sat"], time_from = "00:00", time_to = "23:59"%s }`
	paging := `{ type = "escalation", wait_before = 0, severity_id = "1", step_members = [{ type = "current_on_call" }] }`
	missing := func(index int, kind string) *regexp.Regexp {
		return regexp.MustCompile(fmt.Sprintf(`steps\[%d\]\.action_type is required when type is\s+%s\.\s+Set it to\s+escalate_to_policy,\s+resolve_incident,\s+remove_incident\s+or\s+do_not_escalate`, index, kind))
	}

	mock := newMockAPI(t)
	if err := mock.SeedRecord("escalation_policy", map[string]string{}, "1", map[string]interface{}{
		"name": "routing", "repeat_count": 0, "repeat_delay": 0,
		"steps": []interface{}{
			map[string]interface{}{"type": "time_branching", "wait_before": 0, "timezone": "Europe/Prague", "days": []interface{}{"mon"}, "time_from": "09:00", "time_to": "17:00", "action_type": "escalate_to_policy", "escalation_policy_id": "777"},
			map[string]interface{}{"type": "metadata_branching", "wait_before": 0, "metadata_key": "env", "metadata_values": []interface{}{map[string]interface{}{"type": "String", "value": "prod"}}, "action_type": "do_not_escalate"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	policy := func(name string, steps ...string) string {
		return providerConfig(mock.URL()) + "import {\n to = " + addr + "\n id = \"1\"\n}\n" +
			fmt.Sprintf("resource \"betterstack_escalation_policy\" \"test\" {\n name = %q\n steps = [%s]\n}\n", name, strings.Join(steps, ", "))
	}
	// sent is each step's type and action_type, as the last write sent them.
	sent := func(want ...string) resource.TestCheckFunc {
		return func(*terraform.State) error {
			var body struct {
				Steps []map[string]interface{} `json:"steps"`
			}
			if err := json.Unmarshal(mock.LastRequestBody("escalation_policy"), &body); err != nil {
				return err
			}
			got := make([]string, 0, len(body.Steps))
			for _, step := range body.Steps {
				got = append(got, fmt.Sprintf("%v:%v", step["type"], step["action_type"]))
			}
			if strings.Join(got, " ") != strings.Join(want, " ") {
				return fmt.Errorf("sent %v, want %v", got, want)
			}
			return nil
		}
	}
	writes := func() int {
		count := 0
		for _, request := range mock.Requests() {
			if !strings.HasPrefix(request, "GET ") {
				count++
			}
		}
		return count
	}
	var before int
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			// Imported with the steps as the legacy provider wrote them: nothing to change.
			{
				Config: policy("routing", window, matching),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionNoop)},
				},
			},
			// Another change sends each step's stored action_type.
			{Config: policy("renamed", window, matching), Check: sent("time_branching:escalate_to_policy", "metadata_branching:do_not_escalate")},
			{Config: policy("renamed", window, matching), PlanOnly: true},
			// Moved by a reorder, an insert before or a removal before, a step is refused, and nothing is sent.
			{PreConfig: func() { before = writes() }, Config: policy("renamed", matching, window), ExpectError: missing(0, "metadata_branching")},
			{Config: policy("renamed", fmt.Sprintf(weekend, `, action_type = "resolve_incident"`), window, matching), ExpectError: missing(1, "time_branching")},
			{Config: policy("renamed", matching), ExpectError: missing(0, "metadata_branching")},
			// A new branching step without one is refused too.
			{Config: policy("renamed", window, matching, fmt.Sprintf(weekend, "")), ExpectError: missing(2, "time_branching")},
			// Added after them with its own, the steps keep theirs.
			{
				Config: policy("renamed", window, matching, fmt.Sprintf(weekend, `, action_type = "resolve_incident"`), paging),
				Check: resource.ComposeTestCheckFunc(
					func(*terraform.State) error {
						if before+1 != writes() {
							return fmt.Errorf("%d writes after the refused plans, want 1", writes()-before)
						}
						return nil
					},
					sent("time_branching:escalate_to_policy", "metadata_branching:do_not_escalate", "time_branching:resolve_incident", "escalation:<nil>"),
				),
			},
			{Config: policy("renamed", window, matching, fmt.Sprintf(weekend, `, action_type = "resolve_incident"`), paging), PlanOnly: true},
		},
	})
}

// A new policy's branching step without action_type is refused at plan, before anything is sent;
// one that sets it is created as written.
func TestAccARequiredWhenFieldOnANewObject(t *testing.T) {
	mock := newMockAPI(t)
	policy := func(action string) string {
		return providerConfig(mock.URL()) + fmt.Sprintf(`resource "betterstack_escalation_policy" "test" {
 name  = "new"
 steps = [
   { type = "escalation", wait_before = 0, severity_id = "1", step_members = [{ type = "current_on_call" }] },
   { type = "metadata_branching", wait_before = 0, metadata_key = "env", metadata_values = [{ type = "String", value = "prod" }]%s },
 ]
}
`, action)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: policy(""), ExpectError: regexp.MustCompile(`steps\[1\]\.action_type is required when type is\s+metadata_branching`)},
			{
				PreConfig: func() {
					if requests := mock.Requests(); len(requests) != 0 {
						t.Errorf("the refused plan sent %v", requests)
					}
				},
				Config: policy(`, action_type = "do_not_escalate"`),
			},
			{Config: policy(`, action_type = "do_not_escalate"`), PlanOnly: true},
		},
	})
}

// A step added beside an old one that leaves out some of its settings (here days, which the API
// would default to every day) holds the old step's values, but takes nothing from it: inserted after,
// it is refused itself; inserted before, the old step has moved and is refused. An exact copy is
// refused the same way, and nothing is sent.
func TestAccARequiredWhenANearCopyIsAdded(t *testing.T) {
	const addr = "betterstack_escalation_policy.test"
	weekdays := `{ type = "time_branching", wait_before = 0, timezone = "Europe/Prague", days = ["mon", "tue", "wed", "thu", "fri"], time_from = "09:00", time_to = "17:00" }`
	everyDay := `{ type = "time_branching", wait_before = 0, timezone = "Europe/Prague", time_from = "09:00", time_to = "17:00" }`
	missing := func(index int) *regexp.Regexp {
		return regexp.MustCompile(fmt.Sprintf(`steps\[%d\]\.action_type is required when type is time_branching`, index))
	}

	mock := newMockAPI(t)
	if err := mock.SeedRecord("escalation_policy", map[string]string{}, "1", map[string]interface{}{
		"name": "routing", "repeat_count": 0, "repeat_delay": 0,
		"steps": []interface{}{
			map[string]interface{}{"type": "time_branching", "wait_before": 0, "timezone": "Europe/Prague", "days": []interface{}{"mon", "tue", "wed", "thu", "fri"}, "time_from": "09:00", "time_to": "17:00", "action_type": "remove_incident"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	policy := func(steps ...string) string {
		return providerConfig(mock.URL()) + "import {\n to = " + addr + "\n id = \"1\"\n}\n" +
			fmt.Sprintf("resource \"betterstack_escalation_policy\" \"test\" {\n name = \"routing\"\n steps = [%s]\n}\n", strings.Join(steps, ", "))
	}
	writes := func() int {
		count := 0
		for _, request := range mock.Requests() {
			if !strings.HasPrefix(request, "GET ") {
				count++
			}
		}
		return count
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: policy(weekdays),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionNoop)},
				},
			},
			{Config: policy(weekdays, everyDay), ExpectError: missing(1)},
			{Config: policy(everyDay, weekdays), ExpectError: missing(1)},
			{Config: policy(weekdays, weekdays), ExpectError: missing(1)},
			{
				PreConfig: func() {
					if count := writes(); count != 0 {
						t.Errorf("the refused plans sent %d writes", count)
					}
				},
				Config:   policy(weekdays),
				PlanOnly: true,
			},
		},
	})
}
