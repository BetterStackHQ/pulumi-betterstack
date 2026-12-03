package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// A chart's settings belong to the configuration, except the parts the chart editor also writes
// (unit, decimal_places, legend): those keep the editor's value while the configuration never set
// them. A part the configuration set and then leaves out is removed from the chart, sent as null so
// the API removes it whether it replaces the settings or merges into them, and the next plan is
// empty. A change to the settings alone leaves the queries out of the update, so they keep their ids,
// while a chart type change, which makes the API rewrite queries it isn't sent, sends them.

const chartSettingsAddr = "betterstack_dashboard_chart.test"

func chartSettingsConfig(url, settings string) string {
	return providerConfig(url) + `resource "betterstack_dashboard_chart" "test" {
  dashboard_id = "1"
  chart_type   = "number_chart"
  name         = "test"
  settings     = ` + settings + `
  queries      = [{ query_type = "sql_expression", sql_query = "SELECT count(*) AS value FROM {{source}}" }]
}
`
}

// queriesKept fails a plan that changes the chart's queries or plans any part of them as unknown.
type queriesKept struct{}

func (queriesKept) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	for _, change := range req.Plan.ResourceChanges {
		if change.Address != chartSettingsAddr {
			continue
		}
		before, _ := change.Change.Before.(map[string]interface{})
		after, _ := change.Change.After.(map[string]interface{})
		unknown, _ := change.Change.AfterUnknown.(map[string]interface{})
		if !reflect.DeepEqual(before["queries"], after["queries"]) {
			resp.Error = fmt.Errorf("queries planned to change: %v -> %v", before["queries"], after["queries"])
		} else if marks, ok := unknown["queries"]; ok && fmt.Sprint(marks) != "false" && containsTrue(marks) {
			resp.Error = fmt.Errorf("queries planned as unknown: %v", marks)
		}
		return
	}
	resp.Error = fmt.Errorf("no planned change for %s", chartSettingsAddr)
}

func containsTrue(v interface{}) bool {
	switch t := v.(type) {
	case bool:
		return t
	case []interface{}:
		for _, e := range t {
			if containsTrue(e) {
				return true
			}
		}
	case map[string]interface{}:
		for _, e := range t {
			if containsTrue(e) {
				return true
			}
		}
	}
	return false
}

func TestAccChartSettingRemovedFromConfigurationIsRemoved(t *testing.T) {
	mock := newMockAPI(t)
	mock.AssignItemIDs("dashboard_chart", "queries")
	// The API merges the settings sent into the chart's (JSON Merge Patch): a setting left out stays,
	// and one sent as null is removed.
	var stored interface{}
	// attrs holds the settings written, or the stored ones when the write sent none, which merge as they are.
	mock.AfterWrite("dashboard_chart", func(attrs map[string]interface{}) {
		if sent, ok := attrs["settings"]; ok {
			stored = mergePatch(stored, sent)
		}
		attrs["settings"] = mergePatch(nil, stored)
	})
	editInChartEditor := func(settings map[string]interface{}) {
		stored = settings
		mock.SetFields("dashboard_chart", "dashboard_id", "1", map[string]interface{}{"settings": mergePatch(nil, settings)})
	}
	queryID := ""
	readQueryID := func(s *terraform.State) string {
		return s.RootModule().Resources[chartSettingsAddr].Primary.Attributes["queries.0.id"]
	}
	sentSettings := func() (map[string]interface{}, bool, error) {
		var body map[string]interface{}
		if err := json.Unmarshal(mock.LastRequestBody("dashboard_chart"), &body); err != nil {
			return nil, false, err
		}
		_, queries := body["queries"]
		settings, _ := body["settings"].(map[string]interface{})
		return settings, queries, nil
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: chartSettingsConfig(mock.URL(), `{ unit = "ms", decimal_places = 2 }`),
				Check: func(s *terraform.State) error {
					if queryID = readQueryID(s); queryID == "" {
						return fmt.Errorf("the query has no id")
					}
					return nil
				},
			},
			// The chart editor writes a legend the configuration never set: it stays.
			{
				PreConfig: func() {
					editInChartEditor(map[string]interface{}{"unit": "ms", "decimal_places": 2, "legend": "shown_below"})
				},
				RefreshState: true,
			},
			{Config: chartSettingsConfig(mock.URL(), `{ unit = "ms", decimal_places = 2 }`), PlanOnly: true},
			// decimal_places removed and unit changed in one apply.
			{
				Config: chartSettingsConfig(mock.URL(), `{ unit = "s" }`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(chartSettingsAddr, plancheck.ResourceActionUpdate),
						queriesKept{},
					},
				},
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						settings, queries, err := sentSettings()
						if err != nil {
							return err
						}
						if queries {
							return fmt.Errorf("the update sent the queries")
						}
						if value, ok := settings["decimal_places"]; !ok || value != nil {
							return fmt.Errorf("decimal_places wasn't sent as null: %v", settings)
						}
						if settings["unit"] != "s" || settings["legend"] != "shown_below" {
							return fmt.Errorf("the update sent %v", settings)
						}
						if id := readQueryID(s); id != queryID {
							return fmt.Errorf("the query's id changed from %s to %s", queryID, id)
						}
						return nil
					},
					resource.TestCheckNoResourceAttr(chartSettingsAddr, "settings.decimal_places"),
					resource.TestCheckResourceAttr(chartSettingsAddr, "settings.unit", "s"),
					resource.TestCheckResourceAttr(chartSettingsAddr, "settings.legend", "shown_below"),
				),
			},
			{Config: chartSettingsConfig(mock.URL(), `{ unit = "s" }`), PlanOnly: true},
			// An entry removed from a map inside the settings is sent as null too.
			{Config: chartSettingsConfig(mock.URL(), `{ unit = "s", series_colors = { a = "#111111", b = "#222222" } }`)},
			{
				Config: chartSettingsConfig(mock.URL(), `{ unit = "s", series_colors = { a = "#111111" } }`),
				Check: resource.ComposeTestCheckFunc(
					func(*terraform.State) error {
						settings, _, err := sentSettings()
						if err != nil {
							return err
						}
						colors, _ := settings["series_colors"].(map[string]interface{})
						if value, ok := colors["b"]; !ok || value != nil || colors["a"] != "#111111" {
							return fmt.Errorf("series_colors.b wasn't sent as null: %v", settings)
						}
						return nil
					},
					resource.TestCheckResourceAttr(chartSettingsAddr, "settings.series_colors.%", "1"),
				),
			},
			{Config: chartSettingsConfig(mock.URL(), `{ unit = "s", series_colors = { a = "#111111" } }`), PlanOnly: true},
			// A part removed from one entry of a map inside the settings is sent as null too.
			{Config: chartSettingsConfig(mock.URL(), `{ unit = "s", column_units = { a = { unit = "ms", custom_unit = true } } }`)},
			{
				Config: chartSettingsConfig(mock.URL(), `{ unit = "s", column_units = { a = { unit = "s" } } }`),
				Check: resource.ComposeTestCheckFunc(
					func(*terraform.State) error {
						settings, _, err := sentSettings()
						if err != nil {
							return err
						}
						units, _ := settings["column_units"].(map[string]interface{})
						a, _ := units["a"].(map[string]interface{})
						if value, ok := a["custom_unit"]; !ok || value != nil || a["unit"] != "s" {
							return fmt.Errorf("column_units.a.custom_unit wasn't sent as null: %v", settings)
						}
						return nil
					},
					resource.TestCheckNoResourceAttr(chartSettingsAddr, "settings.column_units.a.custom_unit"),
				),
			},
			{Config: chartSettingsConfig(mock.URL(), `{ unit = "s", column_units = { a = { unit = "s" } } }`), PlanOnly: true},
			{Config: chartSettingsConfig(mock.URL(), `{ unit = "s" }`)},
			{Config: chartSettingsConfig(mock.URL(), `{ unit = "s" }`), PlanOnly: true},
			// A removal alone is a change of its own.
			{
				Config: chartSettingsConfig(mock.URL(), `{}`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(chartSettingsAddr, plancheck.ResourceActionUpdate),
						queriesKept{},
					},
				},
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						settings, queries, err := sentSettings()
						if err != nil {
							return err
						}
						if queries {
							return fmt.Errorf("the update sent the queries")
						}
						if value, ok := settings["unit"]; !ok || value != nil {
							return fmt.Errorf("unit wasn't sent as null: %v", settings)
						}
						if id := readQueryID(s); id != queryID {
							return fmt.Errorf("the query's id changed from %s to %s", queryID, id)
						}
						return nil
					},
					resource.TestCheckNoResourceAttr(chartSettingsAddr, "settings.unit"),
					resource.TestCheckResourceAttr(chartSettingsAddr, "settings.legend", "shown_below"),
				),
			},
			{Config: chartSettingsConfig(mock.URL(), `{}`), PlanOnly: true},
			// A chart type change makes the API rewrite queries it isn't sent, so the update sends them.
			{
				Config: strings.Replace(chartSettingsConfig(mock.URL(), `{}`), `"number_chart"`, `"line_chart"`, 1),
				Check: func(*terraform.State) error {
					if _, queries, err := sentSettings(); err != nil || !queries {
						return fmt.Errorf("the update didn't send the queries (%v)", err)
					}
					return nil
				},
			},
			{Config: strings.Replace(chartSettingsConfig(mock.URL(), `{}`), `"number_chart"`, `"line_chart"`, 1), PlanOnly: true},
		},
	})
}

func chartQueryConfig(url, settings, query string) string {
	return providerConfig(url) + `resource "betterstack_dashboard_chart" "test" {
  dashboard_id = "1"
  chart_type   = "number_chart"
  name         = "test"
  settings     = ` + settings + `
  queries      = [{ query_type = "sql_expression", sql_query = "SELECT count(*) AS value FROM {{source}}"` + query + ` }]
}
`
}

// A part the configuration set on a query and then takes out is removed: the queries are sent
// without it (the API replaces them whole), whether the same apply changes a setting or not.
func TestAccChartQueryPartRemovedFromConfigurationIsRemoved(t *testing.T) {
	mock := newMockAPI(t)
	mock.AssignItemIDs("dashboard_chart", "queries")
	queriesSent := func() error {
		var body map[string]interface{}
		if err := json.Unmarshal(mock.LastRequestBody("dashboard_chart"), &body); err != nil {
			return err
		}
		queries, _ := body["queries"].([]interface{})
		if len(queries) != 1 {
			return fmt.Errorf("the update didn't send the queries: %v", body)
		}
		if query, _ := queries[0].(map[string]interface{}); query["name"] != nil {
			return fmt.Errorf("the update sent the removed name: %v", query)
		}
		return nil
	}
	named := `, name = "Errors"`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: chartQueryConfig(mock.URL(), `{ unit = "ms" }`, named)},
			// name taken out while a setting changes.
			{
				Config: chartQueryConfig(mock.URL(), `{ unit = "s" }`, ""),
				Check: resource.ComposeTestCheckFunc(
					func(*terraform.State) error { return queriesSent() },
					resource.TestCheckNoResourceAttr(chartSettingsAddr, "queries.0.name"),
				),
			},
			{Config: chartQueryConfig(mock.URL(), `{ unit = "s" }`, ""), PlanOnly: true},
			// name taken out on its own.
			{Config: chartQueryConfig(mock.URL(), `{ unit = "s" }`, named)},
			{
				Config: chartQueryConfig(mock.URL(), `{ unit = "s" }`, ""),
				Check: resource.ComposeTestCheckFunc(
					func(*terraform.State) error { return queriesSent() },
					resource.TestCheckNoResourceAttr(chartSettingsAddr, "queries.0.name"),
				),
			},
			{Config: chartQueryConfig(mock.URL(), `{ unit = "s" }`, ""), PlanOnly: true},
		},
	})
}

// An exploration's chart settings are a part of its chart, and an update merges them the same way
// (JSON Merge Patch): a setting the configuration set and then leaves out is sent as null inside
// chart.settings and removed, while a setting the chart editor wrote and the configuration never set
// (legend) stays.

const explorationSettingsAddr = "betterstack_exploration.test"

func explorationSettingsConfig(url, settings string) string {
	return providerConfig(url) + `resource "betterstack_exploration" "test" {
  name    = "test"
  chart   = { chart_type = "number_chart", settings = ` + settings + ` }
  queries = [{ query_type = "sql_expression", sql_query = "SELECT count(*) AS value FROM {{source}}" }]
}
`
}

func TestAccExplorationSettingRemovedFromConfigurationIsRemoved(t *testing.T) {
	mock := newMockAPI(t)
	mock.AssignItemIDs("exploration", "queries")
	var stored interface{}
	// The chart the last write left stored: a write that sent none leaves this same map in place.
	var lastChart map[string]interface{}
	mock.AfterWrite("exploration", func(attrs map[string]interface{}) {
		chart, _ := attrs["chart"].(map[string]interface{})
		if chart == nil {
			return
		}
		if reflect.ValueOf(chart).Pointer() != reflect.ValueOf(lastChart).Pointer() {
			if sent, ok := chart["settings"]; ok {
				stored = mergePatch(stored, sent)
			}
		}
		chart["settings"] = mergePatch(nil, stored)
		lastChart = chart
	})
	editInChartEditor := func(settings map[string]interface{}) {
		stored = settings
		chart := map[string]interface{}{"chart_type": "number_chart", "settings": mergePatch(nil, settings)}
		lastChart = chart
		mock.SetFields("exploration", "name", "test", map[string]interface{}{"chart": chart})
	}
	sentSettings := func() (map[string]interface{}, error) {
		var body map[string]interface{}
		if err := json.Unmarshal(mock.LastRequestBody("exploration"), &body); err != nil {
			return nil, err
		}
		chart, _ := body["chart"].(map[string]interface{})
		settings, _ := chart["settings"].(map[string]interface{})
		return settings, nil
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: explorationSettingsConfig(mock.URL(), `{ unit = "ms", decimal_places = 2, custom_unit = false }`)},
			// The chart editor writes a legend the configuration never set: it stays.
			{
				PreConfig: func() {
					editInChartEditor(map[string]interface{}{"unit": "ms", "decimal_places": 2, "custom_unit": false, "legend": "shown_below"})
				},
				RefreshState: true,
			},
			{Config: explorationSettingsConfig(mock.URL(), `{ unit = "ms", decimal_places = 2, custom_unit = false }`), PlanOnly: true},
			// decimal_places (a part the chart editor also writes) and custom_unit removed, unit changed, in one apply.
			{
				Config: explorationSettingsConfig(mock.URL(), `{ unit = "s" }`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(explorationSettingsAddr, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					func(*terraform.State) error {
						settings, err := sentSettings()
						if err != nil {
							return err
						}
						for _, name := range []string{"decimal_places", "custom_unit"} {
							if value, ok := settings[name]; !ok || value != nil {
								return fmt.Errorf("%s wasn't sent as null: %v", name, settings)
							}
						}
						if settings["unit"] != "s" {
							return fmt.Errorf("the update sent %v", settings)
						}
						if value, ok := settings["legend"]; ok && value == nil {
							return fmt.Errorf("the update cleared the legend the configuration never set: %v", settings)
						}
						return nil
					},
					resource.TestCheckNoResourceAttr(explorationSettingsAddr, "chart.settings.decimal_places"),
					resource.TestCheckNoResourceAttr(explorationSettingsAddr, "chart.settings.custom_unit"),
					resource.TestCheckResourceAttr(explorationSettingsAddr, "chart.settings.unit", "s"),
					resource.TestCheckResourceAttr(explorationSettingsAddr, "chart.settings.legend", "shown_below"),
					func(*terraform.State) error {
						settings, _ := stored.(map[string]interface{})
						if _, ok := settings["decimal_places"]; ok {
							return fmt.Errorf("the API still holds decimal_places: %v", settings)
						}
						if settings["legend"] != "shown_below" {
							return fmt.Errorf("the API lost the legend: %v", settings)
						}
						return nil
					},
				),
			},
			{Config: explorationSettingsConfig(mock.URL(), `{ unit = "s" }`), PlanOnly: true},
			// An entry removed from a map inside the settings is sent as null too.
			{Config: explorationSettingsConfig(mock.URL(), `{ unit = "s", series_colors = { a = "#111111", b = "#222222" } }`)},
			{
				Config: explorationSettingsConfig(mock.URL(), `{ unit = "s", series_colors = { a = "#111111" } }`),
				Check: resource.ComposeTestCheckFunc(
					func(*terraform.State) error {
						settings, err := sentSettings()
						if err != nil {
							return err
						}
						colors, _ := settings["series_colors"].(map[string]interface{})
						if value, ok := colors["b"]; !ok || value != nil || colors["a"] != "#111111" {
							return fmt.Errorf("series_colors.b wasn't sent as null: %v", settings)
						}
						return nil
					},
					resource.TestCheckResourceAttr(explorationSettingsAddr, "chart.settings.series_colors.%", "1"),
				),
			},
			{Config: explorationSettingsConfig(mock.URL(), `{ unit = "s", series_colors = { a = "#111111" } }`), PlanOnly: true},
			// A removal alone is a change of its own.
			{
				Config: explorationSettingsConfig(mock.URL(), `{}`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(explorationSettingsAddr, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					func(*terraform.State) error {
						settings, err := sentSettings()
						if err != nil {
							return err
						}
						if value, ok := settings["unit"]; !ok || value != nil {
							return fmt.Errorf("unit wasn't sent as null: %v", settings)
						}
						return nil
					},
					resource.TestCheckNoResourceAttr(explorationSettingsAddr, "chart.settings.unit"),
					resource.TestCheckResourceAttr(explorationSettingsAddr, "chart.settings.legend", "shown_below"),
				),
			},
			{Config: explorationSettingsConfig(mock.URL(), `{}`), PlanOnly: true},
		},
	})
}

// mergePatch applies a JSON Merge Patch (RFC 7396) to a copy of target.
func mergePatch(target, patch interface{}) interface{} {
	changes, ok := patch.(map[string]interface{})
	if !ok {
		return patch
	}
	merged := map[string]interface{}{}
	if existing, ok := target.(map[string]interface{}); ok {
		for k, v := range existing {
			merged[k] = v
		}
	}
	for k, v := range changes {
		if v == nil {
			delete(merged, k)
		} else {
			merged[k] = mergePatch(merged[k], v)
		}
	}
	return merged
}
