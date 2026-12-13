package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// A Cloud resource without a team_id is created in the provider's team. A later change of the provider's
// team never moves it: the plan is refused, also when another change replaces the resource, until the
// configuration names the team, and then nothing changes.
func TestAccACloudResourceStaysInItsTeamWhenTheProvidersChanges(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	network := map[string]interface{}{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodPost:
			json.NewDecoder(r.Body).Decode(&network)
			calls = append(calls, fmt.Sprintf("create in %v", network["team_id"]))
			network["id"], network["created_at"], network["updated_at"] = "n1", "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z"
			w.WriteHeader(http.StatusCreated)
		case http.MethodDelete:
			calls = append(calls, "delete")
			network = map[string]interface{}{}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if network["id"] == nil {
			http.Error(w, `{"error":{"code":"not_found"}}`, http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(network)
	}))
	defer srv.Close()
	config := func(provider, team, prefix string) string {
		if team != "" {
			team = fmt.Sprintf("  team_id = %q\n", team)
		}
		if provider != "" {
			provider = fmt.Sprintf("  team_id = %q\n", provider)
		}
		return fmt.Sprintf("provider \"betterstack\" {\n  api_token = \"test-token\"\n  endpoint = %q\n%s}\n", srv.URL, provider) +
			fmt.Sprintf("resource \"betterstack_network\" \"n\" {\n  name = \"internal\"\n  ip_prefix = %q\n  ip_prefix_length = 24\n%s}\n", prefix, team)
	}
	refused := regexp.MustCompile(`(?s)It is in team t123, and the provider's team_id is t456.*Set team_id = "t123"`)
	// With no team anywhere, the plan says so before a replacement deletes the network.
	missing := regexp.MustCompile("The network needs a team")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: config("", "", "10.0.0.0"), ExpectError: missing},
			{Config: config("t123", "", "10.0.0.0"), Check: resource.TestCheckResourceAttr("betterstack_network.n", "team_id", "t123")},
			{Config: config("t123", "", "10.0.0.0"), PlanOnly: true},
			{Config: config("", "", "10.0.0.0"), ExpectError: missing},
			{Config: config("", "", "10.1.0.0"), ExpectError: missing},
			{Config: config("t456", "", "10.0.0.0"), ExpectError: refused},
			{Config: config("t456", "", "10.1.0.0"), ExpectError: refused},
			{
				Config: config("t456", "t123", "10.0.0.0"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("betterstack_network.n", plancheck.ResourceActionNoop),
				}},
				Check: func(*terraform.State) error {
					mu.Lock()
					defer mu.Unlock()
					if got := strings.Join(calls, ", "); got != "create in t123" {
						return fmt.Errorf("calls: %s, want one create in t123", got)
					}
					return nil
				},
			},
		},
	})
}

// A provider team that another resource outputs is known only during the apply, so the plan can't call it missing.
func TestAccACloudResourceWaitsForAProviderTeamKnownAfterApply(t *testing.T) {
	var sent interface{}
	var network map[string]interface{}
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			json.NewDecoder(r.Body).Decode(&network)
			sent = network["team_id"]
			network["id"], network["created_at"], network["updated_at"] = "n1", "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z"
			w.WriteHeader(http.StatusCreated)
		}
		if r.Method == http.MethodDelete {
			network = nil
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if network == nil {
			http.Error(w, `{"error":{"code":"not_found"}}`, http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(network)
	}))
	defer srv.Close()
	// Another trigger creates the team's resource again, so its output is unknown in the plan.
	config := func(trigger string) string {
		return fmt.Sprintf("resource \"terraform_data\" \"team\" {\n  input = \"t123\"\n  triggers_replace = %q\n}\nprovider \"betterstack\" {\n  api_token = \"test-token\"\n  endpoint = %q\n  team_id = terraform_data.team.output\n}\n", trigger, srv.URL) +
			"resource \"betterstack_network\" \"n\" {\n  name = \"internal\"\n  ip_prefix = \"10.0.0.0\"\n  ip_prefix_length = 24\n}\n"
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{{
			Config: config("a"),
			Check: func(*terraform.State) error {
				mu.Lock()
				defer mu.Unlock()
				if sent != "t123" {
					return fmt.Errorf("the create sent team_id %v, want t123", sent)
				}
				return nil
			},
		}, {
			// Once the network exists, the new team could be another one, where a replacement would move it.
			Config: config("b"), ExpectError: regexp.MustCompile(`(?s)The network could move to another team.*Set\s+team_id\s+=\s+"t123"`),
		}},
	})
}
