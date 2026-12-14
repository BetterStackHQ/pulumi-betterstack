package provider

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// mergeWebhookTemplates makes the mock API change an outgoing webhook's template as the Uptime API does:
// a write that sends it changes the saved template in place, or creates one under a new id. A part
// sent changes, a part sent as null clears it (a method back to post), and a part left out stays. The
// template is returned only as the read-only custom_webhook_template record, without the password.
func mergeWebhookTemplates(mock *MockAPI, next int) {
	mock.AfterWrite("incidents_outgoing_webhook_integration", func(attrs map[string]interface{}) {
		sent, ok := attrs["custom_webhook_template_attributes"].(map[string]interface{})
		if !ok {
			return
		}
		delete(attrs, "custom_webhook_template_attributes")
		saved, _ := attrs["custom_webhook_template"].(map[string]interface{})
		if saved == nil {
			next++
			saved = map[string]interface{}{"id": strconv.Itoa(next), "http_method": "post"}
		}
		for _, part := range []string{"http_method", "headers_template", "body_template", "auth_username"} {
			value, ok := sent[part]
			switch {
			case !ok:
			case value == nil && part == "http_method":
				saved[part] = "post"
			case value == nil:
				delete(saved, part)
			default:
				saved[part] = value
			}
		}
		attrs["custom_webhook_template"] = saved
	})
}

// After a create, an update or a clear, state holds the saved template and its id, and the next plan
// is empty. A part the configuration takes out is sent as null, so the API clears it. A write that
// leaves the template out (a rename) keeps it.
func TestAccWebhookTemplateStateMatchesTheAPI(t *testing.T) {
	mock := newMockAPI(t)
	mergeWebhookTemplates(mock, 1000)
	addr := "betterstack_incidents_outgoing_webhook_integration.test"
	webhook := func(name, template string) string {
		return providerConfig(mock.URL()) + `resource "betterstack_incidents_outgoing_webhook_integration" "test" {
  name         = "` + name + `"
  url          = "https://example.com/hook"
  trigger_type = "incident_change"
` + template + `}
`
	}
	full := webhook("w", `  custom_webhook_template_attributes = {
    http_method      = "post"
    headers_template = [{ name = "X-Test", value = "1" }]
    body_template    = "{\"a\":1}"
    auth_username    = "user"
    auth_password    = "pass"
  }
`)
	body := webhook("w", `  custom_webhook_template_attributes = {
    http_method      = "post"
    headers_template = [{ name = "X-Test", value = "1" }]
    body_template    = "{\"a\":2}"
    auth_username    = "user"
    auth_password    = "pass"
  }
`)
	cleared := webhook("w", `  custom_webhook_template_attributes = {
    http_method = "post"
  }
`)
	renamed := webhook("w2", `  custom_webhook_template_attributes = {
    http_method = "post"
  }
`)
	update := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)}}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: full, Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(addr, "custom_webhook_template_attributes.id", "1001"),
				resource.TestCheckResourceAttr(addr, "custom_webhook_template.body_template", "{\"a\":1}"),
				resource.TestCheckResourceAttr(addr, "custom_webhook_template.headers_template.0.name", "X-Test"),
				resource.TestCheckResourceAttr(addr, "custom_webhook_template.auth_username", "user"),
			)},
			{Config: full, PlanOnly: true},
			{Config: body, ConfigPlanChecks: update, Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(addr, "custom_webhook_template_attributes.id", "1001"),
				resource.TestCheckResourceAttr(addr, "custom_webhook_template.body_template", "{\"a\":2}"),
			)},
			{Config: body, PlanOnly: true},
			{Config: cleared, ConfigPlanChecks: update, Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(addr, "custom_webhook_template_attributes.id", "1001"),
				resource.TestCheckResourceAttr(addr, "custom_webhook_template.http_method", "post"),
				resource.TestCheckNoResourceAttr(addr, "custom_webhook_template.body_template"),
				resource.TestCheckNoResourceAttr(addr, "custom_webhook_template.auth_username"),
				resource.TestCheckNoResourceAttr(addr, "custom_webhook_template.headers_template.#"),
			)},
			{Config: cleared, PlanOnly: true},
			// A rename doesn't send the template, so the saved one and its id stay.
			{Config: renamed, ConfigPlanChecks: update, Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(addr, "custom_webhook_template_attributes.id", "1001"),
				resource.TestCheckResourceAttr(addr, "custom_webhook_template.http_method", "post"),
				func(*terraform.State) error {
					var sent map[string]interface{}
					if err := json.Unmarshal(mock.LastRequestBody("incidents_outgoing_webhook_integration"), &sent); err != nil {
						return err
					}
					if _, ok := sent["custom_webhook_template_attributes"]; ok {
						t.Errorf("a rename sent the template: %v", sent)
					}
					return nil
				},
			)},
			{Config: renamed, PlanOnly: true},
		},
	})
}

// While an imported template isn't updated yet, its parts the configuration leaves out hold what the
// API read. A rename doesn't send the template, and a change to it sends those parts as read, so
// neither clears anything on the server.
func TestAccImportedWebhookTemplateKeepsWhatItRead(t *testing.T) {
	mock := newMockAPI(t)
	mergeWebhookTemplates(mock, 2000)
	addr := "betterstack_incidents_outgoing_webhook_integration.test"
	webhook := func(name, template string) string {
		return `resource "betterstack_incidents_outgoing_webhook_integration" "test" {
  name         = "` + name + `"
  url          = "https://example.com/hook"
  trigger_type = "incident_change"
` + template + `}
`
	}
	created := providerConfig(mock.URL()) + webhook("w", `  custom_webhook_template_attributes = {
    http_method      = "post"
    headers_template = [{ name = "X-Test", value = "1" }]
    body_template    = "{\"a\":1}"
  }
`)
	forget := providerConfig(mock.URL()) + "removed {\n from = " + addr + "\n lifecycle {\n destroy = false\n }\n}\n"
	imported := func(name, body string) string {
		return providerConfig(mock.URL()) + "import {\n to = " + addr + "\n id = \"1\"\n}\n" + webhook(name, `  custom_webhook_template_attributes = {
    http_method = "post"
`+body+`  }
`)
	}
	update := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)}}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: created},
			{Config: forget},
			{Config: imported("w", ""), ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionNoop)}}},
			{Config: imported("w2", ""), ConfigPlanChecks: update, ExpectNonEmptyPlan: true, Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(addr, "custom_webhook_template_attributes.id", "2001"),
				resource.TestCheckResourceAttr(addr, "custom_webhook_template.headers_template.0.name", "X-Test"),
				func(*terraform.State) error {
					var sent map[string]interface{}
					if err := json.Unmarshal(mock.LastRequestBody("incidents_outgoing_webhook_integration"), &sent); err != nil {
						return err
					}
					if _, ok := sent["custom_webhook_template_attributes"]; ok {
						t.Errorf("a rename sent the imported template: %v", sent)
					}
					return nil
				},
			)},
			// That update ends the import, so the configuration now holds the template: the next plan
			// clears the parts it leaves out, as for any template (configuredPartsOnly).
			{Config: imported("w2", ""), PlanOnly: true, ExpectNonEmptyPlan: true},
			{Config: forget},
			{Config: imported("w2", "    body_template = \"{\\\"a\\\":2}\"\n"), ConfigPlanChecks: update, ExpectNonEmptyPlan: true, Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(addr, "custom_webhook_template_attributes.id", "2001"),
				resource.TestCheckResourceAttr(addr, "custom_webhook_template.body_template", "{\"a\":2}"),
				resource.TestCheckResourceAttr(addr, "custom_webhook_template.headers_template.0.name", "X-Test"),
			)},
			{Config: imported("w2", "    body_template = \"{\\\"a\\\":2}\"\n"), PlanOnly: true, ExpectNonEmptyPlan: true},
			{Config: forget},
		},
	})
}
