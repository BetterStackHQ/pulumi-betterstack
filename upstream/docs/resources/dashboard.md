---
page_title: "betterstack_dashboard Resource - terraform-provider-betterstack"
subcategory: "Telemetry"
description: |-
  A dashboard of charts visualizing logs, metrics, and traces.
---

# betterstack_dashboard (Resource)

A dashboard of charts visualizing logs, metrics, and traces.

-> Replaces `logtail_dashboard`. Existing state moves over with a `moved {}` block; see the [migration guide](../guides/migration.md).

## Example Usage

### Put a dashboard in a group, with variables

```terraform
resource "betterstack_dashboard_group" "services" {
  name = "Services"
}

resource "betterstack_dashboard" "checkout" {
  name               = "Checkout service"
  dashboard_group_id = betterstack_dashboard_group.services.id
  refresh_interval   = 60
  date_range_from    = "now-1h"
  date_range_to      = "now"
  variables = [
    { name = "environment", variable_type = "string", values = ["production"], default_values = ["production"] },
    { name = "level", variable_type = "select_with_sql", sql_definition = "coalesce(label('level'), label('severity_text'), label('severity'))", allow_multiple_values = true },
  ]
}
```

### Set up the PostgreSQL template for a source

```terraform
resource "betterstack_source" "orders_db" {
  name     = "Orders database"
  platform = "postgresql"
}

data "betterstack_dashboard_template" "postgresql" {
  name = "PostgreSQL"
}

resource "betterstack_dashboard" "orders_db" {
  name                = "Orders database"
  template_id         = data.betterstack_dashboard_template.postgresql.id
  source_id           = betterstack_source.orders_db.id
  resource_group_name = "Databases"
}
```

## Schema

### Required

- `name` (String) Dashboard name.

### Optional

- `dashboard_group_id` (String) Group this dashboard belongs to. Remove the argument or set it to `0` to clear it from its group.
- `refresh_interval` (Number) How often the dashboard refreshes its charts, in seconds. `0` turns automatic refresh off. Defaults to `30`.
- `date_range_from` (String) Start of the time range the dashboard opens with, for example `now-3h`. Defaults to `now-3h`.
- `date_range_to` (String) End of the time range the dashboard opens with, for example `now`. Defaults to `now`.
- `source_eligibility_sql` (String, Computed) SQL that decides which sources this dashboard's charts can read. Returned when you get one dashboard.
- `team_id` (String) Team that owns the dashboard, such as `t123`. Defaults to the provider's `team_id`. Set it to create this object in another team. Changing it replaces the resource, because an object can't move to another team.
- `variables` (Attributes List, Computed) The dashboard's variables, which chart queries use by name, such as `{{source}}`. Returned when you get one dashboard. See [Query variables](https://betterstack.com/docs/logs/dashboards/variables/). (see [below for nested schema](#nestedatt--variables))
  - Built-in variables: A new dashboard has the built-in `start_time`, `end_time` and `source` variables, or the template's own variables when it's created from one. A built-in `time`, `start_time`, `end_time` or `source` variable the dashboard already has keeps its own type. Charts fill `{{start_time}}` and `{{end_time}}` with the dashboard's time range, `date_range_from` to `date_range_to` until a viewer picks another, in place of the `values` these two variables hold.
  - Creating: The variables you send are added to the new dashboard. A variable named like one the dashboard starts with, built-in or from the template, changes it as an update would. The template's other variables stay.
  - Updating: An update replaces all variables, so a variable you leave out is removed, except the built-in ones.
  - Fields you leave out: For a variable that already exists, any of `variable_type`, `default_values`, `sql_definition`, `structured_value` and `allow_multiple_values` you leave out keeps its value, and `null` clears any of them except `variable_type`.
  - `values`: A variable's `values` aren't kept between updates, so send them again. A `source` variable keeps its sources when you leave out both `values` and `structured_value`.
  - Empty `values`: A `select_value` variable gets the first of its `default_values`, and a `string`, `number`, `boolean` or `sql_expression` variable gets all of them. A `select_with_sql` variable whose `sql_definition` is new or changed gets the first option its SQL returns.
  - Changing `variable_type`: The old `default_values`, `sql_definition` and `structured_value` are cleared.
  - `sql_definition`: Only `select_with_sql` variables accept a `sql_definition`. A new or changed `sql_definition` or filter `sql` runs against the selected source, and the change is refused when the query fails.
  - Dates: An ISO 8601 date in a `date` or `datetime` variable is saved in `values` as a Unix timestamp in microseconds.
- `template_id` (String, Forces replacement) ID of the dashboard template to create the dashboard from, as [List dashboard templates](https://betterstack.com/docs/logs/api/dashboards/templates/) lists it. The dashboard starts with the template's charts, sections, alerts, variables and settings. The `name`, `refresh_interval`, `date_range_from`, `date_range_to` and `source_eligibility_sql` you send replace the template's. Better Stack never returns it, so Terraform keeps the value you set.
- `source_id` (String, Forces replacement) ID of the source or application to set the new dashboard up for, as [List sources](https://betterstack.com/docs/logs/api/list-all-existing-sources/) or [List applications](https://betterstack.com/docs/errors/api/applications/list/) lists it. For a `rum` dashboard, `source_id` is an application's ID. Better Stack never returns it, so Terraform keeps the value you set.
- `product` (String, Forces replacement) The product the dashboard belongs to. Defaults to `telemetry`, and it can't be changed after create.
  - `telemetry`: A dashboard over logs, metrics and traces.
  - `rum`: A Real User Monitoring dashboard.
- `resource_group_name` (String, Forces replacement) Name of the dashboard group to put the new dashboard in. Your group with that name is used, or created when there's none. Send it instead of `dashboard_group_id`. Better Stack never returns it, so Terraform keeps the value you set.

### Read-Only

- `id` (String) The ID of this dashboard.
- `dashboard_group_name` (String) Name of the group this dashboard belongs to. `null` when it's in none, or when your role can't view the group's dashboards.
- `charts` (Attributes List) A summary of each chart on the dashboard, ordered top to bottom, then left to right. Returned when you get one dashboard. Use [Get dashboard chart](https://betterstack.com/docs/logs/api/charts/get/) for a chart's queries and settings. (see [below for nested schema](#nestedatt--charts))
- `sections` (Attributes List) Sections on the dashboard. Returned when you get one dashboard. (see [below for nested schema](#nestedatt--sections))
- `has_overlaps` (Boolean) Whether any charts overlap on the grid. Returned when you get one dashboard.
- `created_at` (String (RFC 3339)) When the dashboard was created.
- `updated_at` (String (RFC 3339)) When the dashboard was last updated.
- `url` (String) Link to this dashboard's page in the Better Stack web app.
- `team_name` (String) Name of the team that owns the dashboard.

<a id="nestedatt--variables"></a>
### Nested Schema for `variables`

Optional:

- `name` (String) The name of the variable, used as `{{name}}` in queries.
- `variable_type` (String) The type of the variable, `source`, `date`, `datetime`, `string`, `number`, `sql_expression`, `select_value`, `boolean`, `select_with_sql` or `select_predefined_sql`.
- `values` (List of String) The variable's current values as strings, or an empty list when it has none. For a `source` variable, the IDs of the selected sources.
- `default_values` (List of String) The variable's default values as strings, or an empty list when it has none.
- `sql_definition` (String) The SQL expression whose distinct values are the options of a `select_with_sql` variable, such as `label('service')`. The expression runs against the metrics of the variable's source over the selected range. A logs source's metrics hold its logs' labels, so read a field with `label()`, not from `raw`.
- `structured_value` (Attributes) The variable's other settings, such as the selected sources of a `source` variable in `canonicalSourceIds` and its services in `serviceIds`, or the saved filters of a `select_predefined_sql` variable. Left out when not set. (see [below for nested schema](#nestedatt--variables--structured_value))
- `allow_multiple_values` (Boolean) Whether a `select_value` or `select_with_sql` variable accepts more than one value at a time.
- `source_ids` (List of String) The IDs of the sources a `source` variable selects. Each must be one of your sources.
- `filters` (Attributes List) The saved filters of a `select_predefined_sql` variable. (see [below for nested schema](#nestedatt--variables--filters))
- `selected_label` (String) The label of the selected filter of a `select_predefined_sql` variable. When not sent, the first filter is selected. A label that matches none of `filters` is refused.

<a id="nestedatt--variables--structured_value"></a>
### Nested Schema for `variables.structured_value`

Optional:

- `selected_label` (String) Label of the selected value.
- `canonical_source_ids` (List of String) Sources picked with their data type, as `<source_id>:<type>` such as `1729445:exceptions`. Source IDs on their own, such as `1729445`, go in `values`.
- `service_ids` (List of String) Selected services of a source variable.
- `filters` (Attributes List) Saved filters, each a label and the SQL that lists its values. (see [below for nested schema](#nestedatt--variables--structured_value--filters))

<a id="nestedatt--variables--structured_value--filters"></a>
### Nested Schema for `variables.structured_value.filters`

Optional:

- `label` (String) The filter's label, shown in the variable's menu.
- `sql` (String) A complete query that returns one column with the filter's options.

<a id="nestedatt--variables--filters"></a>
### Nested Schema for `variables.filters`

Optional:

- `label` (String) The filter's label, shown in the variable's menu.
- `sql` (String) A complete query that returns one column with the filter's options.

<a id="nestedatt--charts"></a>
### Nested Schema for `charts`

Optional:

- `id` (String) The chart's ID.
- `chart_type` (String) The chart's type, `line_chart`, `table_chart`, `bar_chart`, `number_chart`, `heatmap_chart`, `anomalies_chart`, `pie_chart`, `scatter_chart`, `gauge_chart`, `tail_chart`, `static_text_chart`, `map_chart`, `text_chart`, `funnel_chart`, `funnel_trend_chart` or `hierarchy_chart`.
- `name` (String) The chart's name.
- `x` (Number) The chart's horizontal position on the 12-column grid, from `0` at the left.
- `y` (Number) The chart's vertical position on the grid, from `0` at the top.
- `w` (Number) The chart's width in grid columns, from `1` to `12`.
- `h` (Number) The chart's height in grid rows.

<a id="nestedatt--sections"></a>
### Nested Schema for `sections`

Optional:

- `id` (String) The section's ID.
- `name` (String) The section's name.
- `y` (Number) The section's vertical position on the grid, from `0` at the top. A section spans the full width.
- `collapsed` (Boolean) Whether the section is collapsed.

-> A dashboard's [charts](https://betterstack.com/docs/logs/api/charts/list/), [sections](https://betterstack.com/docs/logs/api/dashboard-sections/list/), [chart alerts](https://betterstack.com/docs/logs/api/alerts/list/) and [chart comments](https://betterstack.com/docs/logs/api/chart-comments/list/) are separate resources. The dashboard's versions are a separate list too.

-> Telemetry's and RUM's dashboards are both served on telemetry.betterstack.com and rum.betterstack.com. `product` says which one a dashboard belongs to.

-> Dashboard templates are a separate resource. List them via [List dashboard templates](https://betterstack.com/docs/logs/api/dashboards/templates/).

## Import

Import an existing dashboard by its ID. Get the ID from the [`betterstack_dashboard` data source](../data-sources/dashboard.md), which finds it by `dashboard_group_id` or `name`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_dashboard.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_dashboard.example 12345
```
