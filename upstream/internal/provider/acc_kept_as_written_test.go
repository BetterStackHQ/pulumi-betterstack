package provider

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// Telemetry stores a chart query's source reference in its own form: a reference next to SQL that
// reads `{{source}}` becomes `source`, and a source written by id becomes its table name. Written
// either way, the chart plans no change after the apply, while a source changed in the configuration
// or outside Terraform still plans one.
func TestAccSourceReferenceInTheAPIsFormPlansNoChange(t *testing.T) {
	const sql = "SELECT {{time}} AS time, count(*) AS value FROM %s GROUP BY time"
	cases := map[string]struct{ source, from string }{
		"beside the dashboard's source": {"source:12", "{{source}}"},
		"by id":                         {"source:12", "{{source:12}}"},
		"by table name":                 {"source:table_12:metrics", "{{source:table_12:metrics}}"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			mock := newMockAPI(t)
			mock.AssignItemIDs("dashboard_chart", "queries")
			var answered []interface{} // the queries as the API answered the last write
			mock.AfterWrite("dashboard_chart", func(attrs map[string]interface{}) {
				queries, _ := attrs["queries"].([]interface{})
				defer func() {
					answered = nil
					for _, item := range queries {
						copied := map[string]interface{}{}
						for k, v := range item.(map[string]interface{}) {
							copied[k] = v
						}
						answered = append(answered, copied)
					}
				}()
				for _, item := range queries {
					query, _ := item.(map[string]interface{})
					text, _ := query["sql_query"].(string)
					for _, id := range []string{"12", "34"} {
						text = strings.ReplaceAll(text, "{{source:"+id+"}}", "{{source:table_"+id+":metrics}}")
						if query["source_variable"] == "source:"+id {
							query["source_variable"] = "source:table_" + id + ":metrics"
						}
					}
					query["sql_query"] = text
					if strings.Contains(text, "{{source}}") {
						query["source_variable"] = "source"
					}
				}
			})
			chart := func(source, from string) string {
				return providerConfig(mock.URL()) + `resource "betterstack_dashboard_chart" "test" {
  dashboard_id = "1"
  chart_type   = "line_chart"
  name         = "test"
  queries = [{ query_type = "sql_expression", source_variable = "` + source + `", sql_query = "` + strings.ReplaceAll(sql, "%s", from) + `" }]
}
`
			}
			addr := "betterstack_dashboard_chart.test"
			restore := func(queries []interface{}) {
				mock.SetFields("dashboard_chart", "dashboard_id", "1", map[string]interface{}{"queries": queries})
			}
			editInWebApp := func() {
				restore([]interface{}{map[string]interface{}{
					"id": "99", "query_type": "sql_expression", "source_variable": "source:other", "sql_query": strings.ReplaceAll(sql, "%s", "{{source:other}}"),
				}})
			}
			written := chart(tc.source, tc.from)
			moved := chart(strings.ReplaceAll(tc.source, "12", "34"), strings.ReplaceAll(tc.from, "12", "34"))
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testProviderFactories,
				Steps: []resource.TestStep{
					{Config: written},
					{Config: written, PlanOnly: true},
					// Changed outside Terraform (in the web app), the query plans back, and a refresh
					// stores the change.
					{PreConfig: editInWebApp, RefreshState: true, ExpectNonEmptyPlan: true},
					// Undone in the web app, the query reads back as the API answered the write.
					{PreConfig: func() { restore(answered) }, RefreshState: true},
					{Config: written, PlanOnly: true},
					{
						PreConfig: editInWebApp,
						Config:    written,
						ConfigPlanChecks: resource.ConfigPlanChecks{
							PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)},
						},
					},
					{Config: written, PlanOnly: true},
					// An update that doesn't send the queries keeps them as written.
					{Config: strings.Replace(written, `"test"
  queries`, `"renamed"
  queries`, 1)},
					{Config: strings.Replace(written, `"test"
  queries`, `"renamed"
  queries`, 1), PlanOnly: true},
					// Another source in the configuration plans a change, and nothing after it.
					{
						Config: moved,
						ConfigPlanChecks: resource.ConfigPlanChecks{
							PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(addr, plancheck.ResourceActionUpdate)},
						},
					},
					{Config: moved, PlanOnly: true},
				},
			})
		})
	}
}
