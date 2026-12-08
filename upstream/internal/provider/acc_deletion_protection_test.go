package provider

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// deletion_protection lives in Terraform state only. While it says true, the plan refuses to destroy
// or replace the object; once an apply has turned it off, the delete goes out with force=true, so
// the API's guard on a source that holds data lets it through. No request ever carries the field.
func TestAccDeletionProtectionRefusesDestroyAndReplace(t *testing.T) {
	mock := newMockAPI(t)
	config := func(protected bool, region string) string {
		return providerConfig(mock.URL()) + fmt.Sprintf(
			"resource \"betterstack_source\" \"test\" {\n name = \"prod-logs\"\n platform = \"ruby\"\n data_region = %q\n deletion_protection = %t\n}\n",
			region, protected)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: config(true, "us_east")},
			{
				Config:      providerConfig(mock.URL()),
				ExpectError: refusal("source", "prod-logs"),
			},
			{
				Config:      config(true, "germany"),
				ExpectError: refusal("source", "prod-logs"),
			},
			// Turning it off is its own apply; the replacement and the destroy then go through.
			{Config: config(false, "us_east")},
			{Config: config(false, "germany")},
		},
		CheckDestroy: func(*terraform.State) error {
			deletes := 0
			for _, request := range mock.Requests() {
				if !strings.HasPrefix(request, "DELETE ") {
					continue
				}
				deletes++
				if !strings.Contains(request, "force=true") {
					return fmt.Errorf("delete without force=true: %s", request)
				}
			}
			if deletes != 2 {
				return fmt.Errorf("expected the replacement's and the final destroy's deletes, got %d", deletes)
			}
			if body := string(mock.LastRequestBody("source")); strings.Contains(body, "deletion_protection") {
				return fmt.Errorf("a request carried deletion_protection: %s", body)
			}
			return nil
		},
	})
}

// An imported object starts protected, as a created one does: a config that leaves the attribute out
// plans no change after the import, and a destroy is refused.
func TestAccDeletionProtectionIsOnAfterImport(t *testing.T) {
	mock := newMockAPI(t)
	addr := "betterstack_source.test"
	source := "resource \"betterstack_source\" \"test\" {\n name = \"prod-logs\"\n platform = \"ruby\"\n}\n"
	imported := providerConfig(mock.URL()) + "import {\n to = " + addr + "\n id = \"1\"\n}\n" + source
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			// The mock numbers records from 1, so the source made here is "1".
			{Config: providerConfig(mock.URL()) + source},
			// Forget it without deleting it, as if Terraform had never created it.
			{Config: providerConfig(mock.URL()) + "removed {\n from = " + addr + "\n lifecycle {\n destroy = false\n }\n}\n"},
			{
				Config: imported,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionNoop)},
				},
				Check: resource.TestCheckResourceAttr(addr, "deletion_protection", "true"),
			},
			{Config: imported, PlanOnly: true},
			{
				Config:      providerConfig(mock.URL()),
				ExpectError: regexp.MustCompile(`Deletion protection is on for source "prod-logs"`),
			},
			{Config: providerConfig(mock.URL()) + "removed {\n from = " + addr + "\n lifecycle {\n destroy = false\n }\n}\n"},
		},
	})
}

// A replacement the plan does not show as one (a tainted object, terraform apply -replace) and a
// pulumi destroy never reach the plan checks, so the delete refuses on its own and sends nothing.
func TestAccDeletionProtectionRefusesATaintedReplace(t *testing.T) {
	mock := newMockAPI(t)
	addr := "betterstack_source.test"
	source := providerConfig(mock.URL()) + "resource \"betterstack_source\" \"test\" {\n name = \"prod-logs\"\n platform = \"ruby\"\n}\n"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: source},
			{
				Config:      source,
				Taint:       []string{addr},
				ExpectError: regexp.MustCompile(`(?s)Deletion protection is on for source "prod-logs", so it was not deleted`),
			},
			{Config: providerConfig(mock.URL()) + "removed {\n from = " + addr + "\n lifecycle {\n destroy = false\n }\n}\n"},
		},
		CheckDestroy: func(*terraform.State) error {
			for _, request := range mock.Requests() {
				if strings.HasPrefix(request, "DELETE ") {
					return fmt.Errorf("a protected source was deleted: %s", request)
				}
			}
			return nil
		},
	})
}

// Turning deletion_protection off or on changes Terraform state only, so it sends no request: an
// update the API refuses (here every PATCH) can't keep a resource protected.
func TestAccDeletionProtectionAloneSendsNothing(t *testing.T) {
	mock := newMockAPI(t)
	config := func(protected bool) string {
		return providerConfig(mock.URL()) + fmt.Sprintf(
			"resource \"betterstack_source\" \"test\" {\n name = \"prod-logs\"\n platform = \"ruby\"\n deletion_protection = %t\n}\n", protected)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: config(true)},
			{
				PreConfig: func() { mock.FailRequest("PATCH", "/api/v5/sources/1", 422, `{"errors":"Platform can't be changed"}`) },
				Config:    config(false),
				Check:     resource.TestCheckResourceAttr("betterstack_source.test", "deletion_protection", "false"),
			},
			{Config: config(true), Check: resource.TestCheckResourceAttr("betterstack_source.test", "deletion_protection", "true")},
			{Config: config(false)},
		},
		CheckDestroy: func(*terraform.State) error {
			for _, request := range mock.Requests() {
				if strings.HasPrefix(request, "PATCH ") {
					return fmt.Errorf("a deletion_protection change sent a request: %s", request)
				}
			}
			return nil
		},
	})
}

// Removing a line with a default in the same apply is a change: the default is still sent.
func TestAccDeletionProtectionOffWithARemovedDefaultSendsTheDefault(t *testing.T) {
	mock := newMockAPI(t)
	config := func(protected bool, paused string) string {
		return providerConfig(mock.URL()) + fmt.Sprintf(
			"resource \"betterstack_source\" \"test\" {\n name = \"prod-logs\"\n platform = \"ruby\"\n deletion_protection = %t\n%s}\n", protected, paused)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: config(true, " ingesting_paused = true\n")},
			{
				Config: config(false, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("betterstack_source.test", "ingesting_paused", "false"),
					func(*terraform.State) error {
						for _, request := range mock.Requests() {
							if strings.HasPrefix(request, "PATCH ") {
								return nil
							}
						}
						return fmt.Errorf("the removed ingesting_paused line sent no request: %v", mock.Requests())
					},
				),
			},
		},
	})
}

// A value that comes from another resource is unknown until apply: it is a change, and is sent.
func TestAccDeletionProtectionOffWithAnUnknownNameSendsTheUpdate(t *testing.T) {
	mock := newMockAPI(t)
	base := providerConfig(mock.URL())
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: base + "resource \"betterstack_source\" \"test\" {\n name = \"prod-logs\"\n platform = \"ruby\"\n}\n"},
			{
				Config: base + "resource \"betterstack_source\" \"other\" {\n name = \"other-logs\"\n platform = \"ruby\"\n deletion_protection = false\n}\n" +
					"resource \"betterstack_source\" \"test\" {\n name = \"logs-${betterstack_source.other.id}\"\n platform = \"ruby\"\n deletion_protection = false\n}\n",
				Check: func(*terraform.State) error {
					for _, request := range mock.Requests() {
						if strings.HasPrefix(request, "PATCH /api/v5/sources/1") {
							return nil
						}
					}
					return fmt.Errorf("the name from another resource sent no update: %v", mock.Requests())
				},
			},
		},
	})
}

// An apply that turns deletion_protection off together with a change the API refuses fails, but
// state records protection as off: the next destroy goes through without editing state.
func TestAccDeletionProtectionOffSurvivesARefusedUpdate(t *testing.T) {
	mock := newMockAPI(t)
	config := func(protected bool, name string) string {
		return providerConfig(mock.URL()) + fmt.Sprintf(
			"resource \"betterstack_source\" \"test\" {\n name = %q\n platform = \"ruby\"\n deletion_protection = %t\n}\n", name, protected)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: config(true, "prod-logs")},
			{
				PreConfig:   func() { mock.FailRequest("PATCH", "/api/v5/sources/1", 422, `{"errors":"Name is invalid"}`) },
				Config:      config(false, "bad name"),
				ExpectError: regexp.MustCompile(`Name is invalid`),
			},
			// The refused name stays at its prior value and protection is off: nothing left to plan.
			{Config: config(false, "prod-logs"), PlanOnly: true},
			{Config: providerConfig(mock.URL())},
		},
		CheckDestroy: func(*terraform.State) error {
			for _, request := range mock.Requests() {
				if strings.HasPrefix(request, "DELETE ") {
					return nil
				}
			}
			return fmt.Errorf("the source was not deleted: %v", mock.Requests())
		},
	})
}

// refusal matches the plan error for a protected object, word for word: Terraform wraps a long detail
// across lines, so only the whitespace between words may differ.
func refusal(noun, name string) *regexp.Regexp {
	sentence := fmt.Sprintf("This plan destroys %s %q which is an irreversible action. Set deletion_protection = false and apply to allow destroying it.", noun, name)
	words := strings.Fields(sentence)
	for i, w := range words {
		words[i] = regexp.QuoteMeta(w)
	}
	return regexp.MustCompile(fmt.Sprintf(`(?s)Deletion protection is on for %s %q.*`, regexp.QuoteMeta(noun), name) + strings.Join(words, `\s+`))
}

// A monitor holds no ingested data, but its uptime history goes with it, so it refuses the same way.
func TestAccDeletionProtectionRefusesMonitorDestroy(t *testing.T) {
	mock := newMockAPI(t)
	config := func(protected bool) string {
		return providerConfig(mock.URL()) + fmt.Sprintf(
			"resource \"betterstack_monitor\" \"test\" {\n monitor_type = \"status\"\n url = \"https://example.com\"\n pronounceable_name = \"api\"\n deletion_protection = %t\n}\n",
			protected)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: config(true)},
			{Config: providerConfig(mock.URL()), ExpectError: refusal("monitor", "api")},
			{Config: config(false)},
		},
	})
}
