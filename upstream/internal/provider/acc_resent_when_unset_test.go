package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// rotationAPI replaces the whole rotation on every write, as the app does: working hours left out are
// cleared, so people are paged around the clock, and an end left out is set from the start.
type rotationAPI struct {
	mu       sync.Mutex
	rotation map[string]interface{}
	writes   int
	sent     map[string]interface{}
}

func (a *rotationAPI) replace(sent map[string]interface{}) {
	a.rotation = map[string]interface{}{"timezone": nil, "working_hours": []interface{}{}, "end_rotations_at": "2030-02-02T00:00:00Z", "effective_timezone": "UTC", "team_id": "t1"}
	if start, _ := sent["start_rotations_at"].(string); strings.HasPrefix(start, "2032") {
		a.rotation["end_rotations_at"] = "2034-02-02T00:00:00Z"
	}
	for name, value := range sent {
		if value != nil && !strings.HasPrefix(name, "apply_from") {
			a.rotation[name] = value
		}
	}
}

func (a *rotationAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if !strings.HasSuffix(r.URL.Path, "/rotation") {
		_, _ = w.Write([]byte(`{"data":[]}`))
		return
	}
	switch r.Method {
	case http.MethodPost:
		sent := map[string]interface{}{}
		_ = json.NewDecoder(r.Body).Decode(&sent)
		before := a.rotation
		a.replace(sent)
		// The API's rule: nothing of a rotation that ends before its change applies would be generated.
		if from, _ := sent["apply_from"].(string); from != "" && from[:10] >= a.rotation["end_rotations_at"].(string)[:10] {
			a.rotation = before
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(`{"errors":{"apply_from":"must be before end_rotations_at"}}`))
			return
		}
		a.writes++
		a.sent = sent
		w.WriteHeader(http.StatusCreated)
	case http.MethodDelete:
		a.rotation = nil
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if a.rotation == nil {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"errors":"This on-call schedule has no rotation."}`))
		return
	}
	_ = json.NewEncoder(w).Encode(a.rotation)
}

const rotationAddr = "betterstack_on_call_rotation.test"

func rotationConfig(url string, lines ...string) string {
	return providerConfig(url) + "resource \"betterstack_on_call_rotation\" \"test\" {\n id = \"1\"\n users = [\"a@example.com\"]\n rotation_interval = \"day\"\n" + strings.Join(lines, "\n") + "\n}\n"
}

const (
	rotationStart = "start_rotations_at = \"2028-02-02T00:00:00Z\""
	rotationDaily = "rotation_length = 1"
	rotationHours = "working_hours = [{ day = \"monday\", start_time = \"09:00\", end_time = \"17:00\" }]"
)

func rotationPlans(action plancheck.ResourceActionType) resource.ConfigPlanChecks {
	return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(rotationAddr, action)}}
}

// Working hours taken out of the configuration are planned and sent as none, and stay gone.
func TestAccRemovedWorkingHoursPlanAsCleared(t *testing.T) {
	api := &rotationAPI{}
	server := httptest.NewServer(api)
	defer server.Close()
	with := rotationConfig(server.URL, rotationStart, rotationDaily, rotationHours)
	without := rotationConfig(server.URL, rotationStart, rotationDaily)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: with, Check: resource.TestCheckResourceAttr(rotationAddr, "working_hours.#", "1")},
			{Config: with, PlanOnly: true},
			{Config: without, PlanOnly: true, ExpectNonEmptyPlan: true, ConfigPlanChecks: resource.ConfigPlanChecks{PostApplyPostRefresh: []plancheck.PlanCheck{plannedCount{"working_hours", 0}}}},
			{Config: without, ConfigPlanChecks: rotationPlans(plancheck.ResourceActionUpdate), Check: resource.TestCheckResourceAttr(rotationAddr, "working_hours.#", "0")},
			{Config: without, PlanOnly: true},
		},
	})
}

// Hours and an end no configuration set plan no change, and a later change keeps both. A start moved
// past the end lets the API pick the end anew.
func TestAccARotationKeepsWhatNoConfigurationSet(t *testing.T) {
	api := &rotationAPI{}
	server := httptest.NewServer(api)
	defer server.Close()
	plain := rotationConfig(server.URL, rotationStart, rotationDaily)
	longer := rotationConfig(server.URL, rotationStart, "rotation_length = 2")
	moved := rotationConfig(server.URL, "start_rotations_at = \"2032-02-02T00:00:00Z\"", "rotation_length = 2")
	inWebApp := func() {
		api.mu.Lock()
		defer api.mu.Unlock()
		api.rotation["working_hours"] = []interface{}{map[string]interface{}{"day": "monday", "start_time": "09:00", "end_time": "17:00"}}
		api.rotation["end_rotations_at"] = "2029-02-02T00:00:00Z"
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: plain},
			{PreConfig: inWebApp, Config: plain, ConfigPlanChecks: rotationPlans(plancheck.ResourceActionNoop)},
			{Config: longer, ConfigPlanChecks: rotationPlans(plancheck.ResourceActionUpdate), Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(rotationAddr, "working_hours.#", "1"),
				resource.TestCheckResourceAttr(rotationAddr, "end_rotations_at", "2029-02-02T00:00:00Z"),
			)},
			{Config: longer, PlanOnly: true},
			{Config: rotationConfig(server.URL, "start_rotations_at = \"2028-02-03T00:00:00Z\"", "rotation_length = 2"), Check: resource.TestCheckResourceAttr(rotationAddr, "end_rotations_at", "2029-02-02T00:00:00Z")},
			{Config: moved, Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(rotationAddr, "working_hours.#", "1"),
				resource.TestCheckResourceAttr(rotationAddr, "end_rotations_at", "2034-02-02T00:00:00Z"),
			)},
			{Config: moved, PlanOnly: true},
		},
	})
	if api.writes != 4 {
		t.Errorf("%d writes, want 4: the create and three changes", api.writes)
	}
}

// The API refuses a change that applies from the rotation's end or later, so such a change lets the API
// pick a new end, as it did before the provider sent the end back. An earlier one keeps the end.
func TestAccARotationChangedFromAfterItsEndGetsANewOne(t *testing.T) {
	for name, c := range map[string]struct{ from, end string }{
		"after the end":                     {"2029-03-02T00:00:00Z", "2030-02-02T00:00:00Z"},
		"at the end":                        {"2029-02-02T00:00:00Z", "2030-02-02T00:00:00Z"},
		"after the end, without an offset":  {"2029-03-02 09:00", "2030-02-02T00:00:00Z"},
		"before the end":                    {"2029-01-02T00:00:00Z", "2029-02-02T00:00:00Z"},
		"before the end, without an offset": {"2029-01-02 09:00", "2029-02-02T00:00:00Z"},
	} {
		t.Run(name, func(t *testing.T) {
			api := &rotationAPI{}
			server := httptest.NewServer(api)
			defer server.Close()
			from := "apply_from = \"" + c.from + "\""
			endInAPI := func() {
				api.mu.Lock()
				defer api.mu.Unlock()
				api.rotation["end_rotations_at"] = "2029-02-02T00:00:00Z"
			}
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testProviderFactories,
				Steps: []resource.TestStep{
					{Config: rotationConfig(server.URL, rotationStart, rotationDaily)},
					{PreConfig: endInAPI, Config: rotationConfig(server.URL, rotationStart, "rotation_length = 2", from), Check: resource.TestCheckResourceAttr(rotationAddr, "end_rotations_at", c.end)},
					{Config: rotationConfig(server.URL, rotationStart, "rotation_length = 2", from), PlanOnly: true},
					// Taken out of the configuration, the date isn't sent, so it doesn't decide either.
					{PreConfig: endInAPI, Config: rotationConfig(server.URL, rotationStart, "rotation_length = 3"), Check: resource.TestCheckResourceAttr(rotationAddr, "end_rotations_at", "2029-02-02T00:00:00Z")},
				},
			})
		})
	}
}

// An update planned from a state older than the web app's change (a Pulumi update, or -refresh=false)
// still keeps it.
func TestAccARotationKeepsWhatTheStateHasNotSeen(t *testing.T) {
	api := &rotationAPI{}
	server := httptest.NewServer(api)
	defer server.Close()
	plain := rotationConfig(server.URL, rotationStart, rotationDaily)
	longer := rotationConfig(server.URL, rotationStart, "rotation_length = 2")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		AdditionalCLIOptions:     &resource.AdditionalCLIOptions{Plan: resource.PlanOptions{NoRefresh: true}},
		Steps: []resource.TestStep{
			{Config: plain},
			{PreConfig: func() {
				api.mu.Lock()
				defer api.mu.Unlock()
				api.rotation["working_hours"] = []interface{}{map[string]interface{}{"day": "monday", "start_time": "09:00", "end_time": "17:00"}}
				api.rotation["end_rotations_at"] = "2029-02-02T00:00:00Z"
			}, Config: longer},
		},
	})
	if hours, _ := api.sent["working_hours"].([]interface{}); len(hours) != 1 || api.sent["end_rotations_at"] != "2029-02-02T00:00:00Z" {
		t.Errorf("the update sent %v", api.sent)
	}
}

// A rotation whose end has passed has no coming shifts, so a change lets the API pick a new end.
func TestAccARotationDoesNotKeepAPastEnd(t *testing.T) {
	api := &rotationAPI{}
	server := httptest.NewServer(api)
	defer server.Close()
	plain := rotationConfig(server.URL, rotationStart, rotationDaily)
	longer := rotationConfig(server.URL, rotationStart, "rotation_length = 2")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: plain},
			{PreConfig: func() {
				api.mu.Lock()
				defer api.mu.Unlock()
				api.rotation["end_rotations_at"] = "2020-02-02T00:00:00Z"
			}, Config: plain, ConfigPlanChecks: rotationPlans(plancheck.ResourceActionNoop)},
			{Config: longer, Check: resource.TestCheckResourceAttr(rotationAddr, "end_rotations_at", "2030-02-02T00:00:00Z")},
			{Config: longer, PlanOnly: true},
		},
	})
}

// An empty list in the configuration leaves nothing to clear when its line goes, so hours set in the
// web app after that stay.
func TestAccARotationKeepsHoursAddedAfterAnEmptyListWasRemoved(t *testing.T) {
	api := &rotationAPI{}
	server := httptest.NewServer(api)
	defer server.Close()
	plain := rotationConfig(server.URL, rotationStart, rotationDaily)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: rotationConfig(server.URL, rotationStart, rotationDaily, "working_hours = []")},
			{Config: plain, ConfigPlanChecks: rotationPlans(plancheck.ResourceActionNoop)},
			{PreConfig: func() {
				api.mu.Lock()
				defer api.mu.Unlock()
				api.rotation["working_hours"] = []interface{}{map[string]interface{}{"day": "monday", "start_time": "09:00", "end_time": "17:00"}}
			}, Config: plain, ConfigPlanChecks: rotationPlans(plancheck.ResourceActionNoop), Check: resource.TestCheckResourceAttr(rotationAddr, "working_hours.#", "1")},
		},
	})
}

// Hours cleared in the web app and then taken out of the configuration are no longer the
// configuration's: hours set in the web app later stay.
func TestAccARotationKeepsHoursAddedAfterTheOthersWereCleared(t *testing.T) {
	api := &rotationAPI{}
	server := httptest.NewServer(api)
	defer server.Close()
	plain := rotationConfig(server.URL, rotationStart, rotationDaily)
	set := func(hours ...interface{}) func() {
		return func() {
			api.mu.Lock()
			defer api.mu.Unlock()
			api.rotation["working_hours"] = append([]interface{}{}, hours...)
		}
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: rotationConfig(server.URL, rotationStart, rotationDaily, rotationHours)},
			{PreConfig: set(), Config: plain, ConfigPlanChecks: rotationPlans(plancheck.ResourceActionNoop)},
			{PreConfig: set(map[string]interface{}{"day": "friday", "start_time": "09:00", "end_time": "17:00"}), Config: plain,
				ConfigPlanChecks: rotationPlans(plancheck.ResourceActionNoop), Check: resource.TestCheckResourceAttr(rotationAddr, "working_hours.#", "1")},
		},
	})
}

// With an older state, the end the rotation has now decides, not the one in the state.
func TestAccARotationKeepsTheEndItHasNow(t *testing.T) {
	api := &rotationAPI{}
	server := httptest.NewServer(api)
	defer server.Close()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		AdditionalCLIOptions:     &resource.AdditionalCLIOptions{Plan: resource.PlanOptions{NoRefresh: true}},
		Steps: []resource.TestStep{
			{Config: rotationConfig(server.URL, rotationStart, rotationDaily)},
			{PreConfig: func() {
				api.mu.Lock()
				defer api.mu.Unlock()
				api.rotation["end_rotations_at"] = "2033-02-02T00:00:00Z"
			},
				Config: rotationConfig(server.URL, "start_rotations_at = \"2031-02-02T00:00:00Z\"", rotationDaily),
				Check:  resource.TestCheckResourceAttr(rotationAddr, "end_rotations_at", "2033-02-02T00:00:00Z")},
		},
	})
}

// A rotation the app reads as missing (its shifts were edited by hand) is sent what the plan shows.
func TestAccARotationThatReadsAsMissingGetsThePlannedValues(t *testing.T) {
	api := &rotationAPI{}
	server := httptest.NewServer(api)
	defer server.Close()
	plain := rotationConfig(server.URL, rotationStart, rotationDaily)
	longer := rotationConfig(server.URL, rotationStart, "rotation_length = 2")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		AdditionalCLIOptions:     &resource.AdditionalCLIOptions{Plan: resource.PlanOptions{NoRefresh: true}},
		Steps: []resource.TestStep{
			{Config: plain},
			{PreConfig: func() { api.mu.Lock(); defer api.mu.Unlock(); api.rotation = nil }, Config: longer},
		},
	})
	if api.sent["end_rotations_at"] != "2030-02-02T00:00:00Z" {
		t.Errorf("the update sent %v", api.sent)
	}
}

type plannedCount struct {
	attribute string
	items     int
}

func (c plannedCount) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	for _, change := range req.Plan.ResourceChanges {
		after, _ := change.Change.After.(map[string]interface{})
		items, ok := after[c.attribute].([]interface{})
		if !ok || len(items) != c.items {
			resp.Error = fmt.Errorf("planned %s is %v, want %d items", c.attribute, after[c.attribute], c.items)
		}
	}
}
