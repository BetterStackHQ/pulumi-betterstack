---
page_title: "betterstack_alert Resource - terraform-provider-betterstack"
subcategory: "Telemetry"
description: |-
  An alert on a dashboard chart or a saved exploration that opens an incident when its condition is met.
---

# betterstack_alert (Resource)

An alert on a dashboard chart or a saved exploration that opens an incident when its condition is met.

## Example Usage

```terraform
resource "betterstack_source" "app" {
  name     = "Production app"
  platform = "ubuntu"
}

resource "betterstack_dashboard" "app" {
  name = "Production app"
}

resource "betterstack_dashboard_chart" "errors" {
  dashboard_id = betterstack_dashboard.app.id
  chart_type   = "line_chart"
  name         = "Errors"
  queries = [{
    query_type = "sql_expression"
    sql_query  = "SELECT {{time}} AS time, sumIf(logs_count, lower(coalesce(label('level'), label('severity_text'), label('severity'))) = 'error') AS value FROM {{source}} WHERE dt >= {{start_time}} AND dt < {{end_time}} GROUP BY time"
  }]
}

resource "betterstack_alert" "error_spike" {
  dashboard_id         = betterstack_dashboard.app.id
  chart_id             = betterstack_dashboard_chart.errors.id
  name                 = "Error spike"
  alert_type           = "threshold"
  operator             = "higher_than"
  value                = 100
  source_variable      = "source:${betterstack_source.app.id}:logs"
  aggregation_interval = 300
  check_period         = 60
  confirmation_period  = 300
  recovery_period      = 300
  email                = true
  push                 = true
}
```

## Schema

Configure exactly one of these: `dashboard_id` with `chart_id`, or `exploration_id`. The provider checks this when it plans the resource, before it creates or replaces anything.

### Required

- `name` (String) Alert name. Until you rename the alert, its name follows the chart's name.
- `alert_type` (String) Alert type. An update can change it.
  - `threshold`: Fires when the value crosses a threshold.
  - `relative`: Compares the value with the previous period as a percentage change.
  - `anomaly_rrcf`: Uses machine learning anomaly detection. Table charts don't accept it.

### Optional

- `dashboard_id` (String, Forces replacement) Dashboard of the chart this alert watches. `null` for an alert on an exploration. Set it with `chart_id` for an alert on a dashboard chart, or set `exploration_id` instead. Can't be changed after the alert is created. At least one of `dashboard_id` or `exploration_id` must be configured.
- `chart_id` (String, Forces replacement) Chart this alert watches, on the dashboard in `dashboard_id`. `null` for an alert on an exploration. Can't be changed after the alert is created.
- `exploration_id` (String, Forces replacement) Exploration this alert watches. `null` for an alert on a dashboard chart. Set it instead of `dashboard_id` and `chart_id` for an alert on an exploration. Can't be changed after the alert is created. At least one of `dashboard_id` or `exploration_id` must be configured.
- `operator` (String, Computed) How the value is compared. Required for threshold and relative alerts. `anomaly_rrcf` alerts don't use it, and it's left out of their responses.
  - `equal`: A `threshold` alert fires when the value equals `value` or `string_value`.
  - `not_equal`: A `threshold` alert fires when the value differs from `value` or `string_value`.
  - `higher_than`: A `threshold` alert fires when the value is above `value`.
  - `higher_than_or_equal`: A `threshold` alert fires when the value is at or above `value`.
  - `lower_than`: A `threshold` alert fires when the value is below `value`.
  - `lower_than_or_equal`: A `threshold` alert fires when the value is at or below `value`.
  - `increases_by`: A `relative` alert fires when the value rises by `value` percent or more.
  - `decreases_by`: A `relative` alert fires when the value falls by `value` percent or more.
  - `changes_by`: A `relative` alert fires when the value rises or falls by `value` percent or more.
- `team_id` (String) Team that owns the alert's dashboard or exploration, such as `t123`. Defaults to the provider's `team_id`. Set it to create this object in another team. Changing it replaces the resource, because an object can't move to another team.
- `value` (Number) The threshold for `threshold` alerts, or the percentage change for `relative` alerts. `0` is a valid value. `null` when the alert compares `string_value`. Creating a threshold or relative alert needs `value` or `string_value`. Left out for `anomaly_rrcf` alerts. An alert on a table chart compares the number of rows the table returns, never the values in them.
- `string_value` (String) The exact text a `threshold` alert compares, instead of `value`, with `equal` or `not_equal` only. When it's set, `value` isn't needed and is `null`. Returned for threshold alerts only.
- `paused` (Boolean) Whether the alert is paused. Defaults to `false`.
- `query_period` (Number, Computed) The time window of data each check looks at, in seconds. Defaults to `aggregation_interval`, then `check_period`, then 60. An update that sends only `query_period` lowers a longer `aggregation_interval` to match.
- `confirmation_period` (Number) How long the condition must hold before an incident starts, in seconds, from `0` to `86400`. `0` starts it at once. Defaults to `60`.
- `recovery_period` (Number) Seconds the value must stay recovered before the incident resolves on its own, or `null` to never resolve it automatically. Defaults to `60`. Set it to `-1` to clear it.
- `aggregation_interval` (Number, Computed) The size of the buckets the data is aggregated into before each bucket is evaluated, in seconds. Defaults to `query_period`, then `check_period`, then 60. Can't be longer than `query_period`. Tail and table charts and `anomaly_rrcf` alerts accept any `aggregation_interval`. An update that sends only `aggregation_interval` raises a shorter `query_period` to match.
- `check_period` (Number, Computed) How often the alert is checked, in seconds. Not returned for `anomaly_rrcf` alerts. A create that leaves it out checks every `aggregation_interval`, or on a tail chart at an interval that grows with `query_period`.
- `series_names` (List of String, Computed) The series the alert is limited to. An empty list means every series. Can't be combined with `series_names_except`. Setting either one replaces both. Alerts on table charts ignore `series_names`, so filter the rows in the chart's SQL instead.
- `series_names_except` (List of String, Computed) The series the alert ignores while it watches every other series. Can't be combined with `series_names`, so it's empty when `series_names` is used. Setting either one replaces both. Alerts on table charts ignore `series_names_except`.
- `source_variable` (String, Computed) The sources the alert runs on, as `source:` followed by comma-separated source IDs from [List sources](https://betterstack.com/docs/logs/api/list-all-existing-sources/), each with the data it reads, such as `source:123:logs` or `source:123:spans`, or `null` when none is set. The answer always names the type. Put services in parentheses after the entry, such as `source:123:logs(api)`. An entry whose source was removed is returned as it was saved. With the `source_variable` and `platforms_single_source` modes, the value must start with `source:`.
  - On a dashboard chart: An ID sent without a type reads the source's metrics, or on a `tail_chart` its events.
  - On an exploration: An ID sent without a type reads the source's events.
- `source_mode` (String) How the alert picks its sources. Defaults to `source_variable`.
  - `source_variable`: Runs on the sources in `source_variable`.
  - `platforms_single_source`: Runs on the one source in `source_variable`, limited to `source_platforms`.
  - `platforms_all_sources`: Runs on every source that matches `source_platforms`.
- `source_platforms` (List of String) Platforms that limit the sources and services the alert runs on, for the `platforms_single_source` and `platforms_all_sources` source modes. Defaults to `[]`.
- `escalation_target` (Attributes, Computed) Where the incident is routed. Can be the string `current_team`, which is the default, an object with `policy_id` and `policy_name`, or an object with `team_id` and `team_name`. The string `unknown` means the target can't be found or no longer exists. Name a policy by ID, by name or both, and a team by `team_id`. An empty object routes to the current team too. A request is refused when it names both a policy and a team, names one that doesn't exist, or gives a policy name several policies share without an ID. Defaults to `current_team`. (see [below for nested schema](#nestedatt--escalation_target))
- `incident_cause` (String) A custom description for the incidents the alert starts, in Markdown, or `null` when none is set. Accepts the same template variables as `incident_name`, such as `{{current_value}}` and `{{threshold_value}}`.
- `incident_name` (String) A custom name for the incidents the alert starts, in plain text, or `null` when none is set. Accepts template variables such as `{{alert_name}}`, `{{series_name}}`, `{{current_value}}`, `{{threshold_value}}`, `{{team_name}}`, the chart's variables and the columns its query returns.
- `incident_per_series` (Boolean) Whether each series that breaches the condition starts its own incident, rather than one incident for the whole alert. An alert on a table chart always starts one incident for the whole table. Defaults to `false`.
- `additional_conditions` (Attributes List, Computed) Up to 4 more conditions on top of the alert's own. A series fires only when it breaches the alert's own condition and every other condition that covers it, in the same time bucket. A condition limited to other series counts as met when any of its own series breaches it. Anomaly detection can't be an additional condition. An empty list removes them all. (see [below for nested schema](#nestedatt--additional_conditions))
- `variable_values` (Attributes List, Computed) Values this alert sets for the template variables of its dashboard or exploration. Each `name` must be a variable defined there. Source variables aren't accepted, so use `source_mode` and `source_variable` instead. (see [below for nested schema](#nestedatt--variable_values))
- `on_missing_data` (String) What a check does when the query returns no data. Can't be sent for `anomaly_rrcf` alerts, and is left out of their responses. Defaults to `dont_fire` on threshold and relative alerts. Anomaly alerts don't accept it.
  - `treat_as_zero`: Checks the missing data as if the value were 0.
  - `dont_fire`: Starts no incident for missing data.
  - `treat_as_previous`: Checks the missing data as if it had the previous value.
  - `start_incident`: Starts an incident when the query returns no data.
- `anomaly_sensitivity` (Number) How far a value must deviate from its prediction to trigger the alert, for `anomaly_rrcf` alerts only. Shown as **Significance** in the web app. A higher value needs a larger deviation, so the alert fires less often. Left out for threshold and relative alerts. Defaults to `5.0` on `anomaly_rrcf` alerts. Threshold and relative alerts don't accept it.
- `anomaly_trigger` (String) Which direction of anomaly fires the alert, for `anomaly_rrcf` alerts only. Left out of the response on threshold and relative alerts. Defaults to `any` on `anomaly_rrcf` alerts. Threshold and relative alerts don't accept it.
  - `any`: Fires on values above or below the prediction.
  - `higher`: Fires on values above the prediction.
  - `lower`: Fires on values below the prediction.
- `shown_interval` (Number, Computed) Interval in seconds the anomaly chart shows, for `anomaly_rrcf` alerts only. One of 30, 60, 120, 300, 600, 1800, 3600, 7200, 10800, 21600, 43200 or 86400. Left out of the response on threshold and relative alerts. Defaults to 10800 when an anomaly alert is created.
- `anomaly_training_range_days` (Number) Days of history the anomaly model is first trained on, from 1 to 30. For `anomaly_rrcf` alerts only. Left out of the response on threshold and relative alerts. Defaults to `7` on `anomaly_rrcf` alerts. Threshold and relative alerts don't accept it.
- `call` (Boolean) Trigger phone-call alerts. Left out of responses when the alert routes to an escalation policy. Sending `true` is refused on a plan without phone call alerts, unless the alert already has them on. Defaults to `false` on create. An alert that routes to an escalation policy doesn't use it.
- `sms` (Boolean) Trigger SMS alerts. Left out of responses when the alert routes to an escalation policy. Sending `true` is refused on a plan without SMS alerts, unless the alert already has them on. Defaults to `false` on create. An alert that routes to an escalation policy doesn't use it.
- `email` (Boolean) Trigger e-mail alerts. Left out of responses when the alert routes to an escalation policy. Defaults to `false` on create. An alert that routes to an escalation policy doesn't use it.
- `push` (Boolean) Trigger mobile push alerts. Left out of responses when the alert routes to an escalation policy. Sending `true` is refused on a plan without push notifications, unless the alert already has them on. Defaults to `false` on create. An alert that routes to an escalation policy doesn't use it.
- `critical_alert` (Boolean) Trigger critical push alerts that bypass silent mode. Left out of responses when the alert routes to an escalation policy. Sending `true` is refused on a plan without critical alerts, unless the alert already has them on. Defaults to `false` on create. An alert that routes to an escalation policy doesn't use it.
- `metadata` (Map of List of String) Custom incident metadata, where each key you choose holds a list of strings. The metadata is added to the alert's incidents. An update replaces all the metadata. An empty object clears the metadata, which then reads back as `null`.

### Read-Only

- `id` (String) The ID of this alert.
- `dashboard_name` (String) Name of the dashboard this alert's chart is on. `null` for an alert on an exploration, or when your role can't view the dashboard.
- `chart_name` (String) Name of the chart this alert watches. Until you name the chart, a name generated from its query is returned. `null` for an alert on an exploration, or when your role can't view the dashboard.
- `exploration_name` (String) Name of the exploration this alert watches. Until you name the exploration, a name generated from its query is returned. `null` for an alert on a dashboard chart, or when your role can't view the exploration.
- `paused_reason` (String) Why the alert is paused. `Manually paused` for an alert paused by hand, or a sentence that says why Better Stack paused it. `null` when the alert isn't paused.
- `created_at` (String (RFC 3339)) When the alert was created.
- `updated_at` (String (RFC 3339)) When the alert was last updated.
- `url` (String) Link to this alert in the Better Stack web app, on its chart's editor.

<a id="nestedatt--escalation_target"></a>
### Nested Schema for `escalation_target`

Optional:

- `policy_id` (String) Escalation policy ID.
- `policy_name` (String) Escalation policy name.
- `team_id` (String) Team ID, such as `t123`.

Read-Only:

- `team_name` (String) Team name.

<a id="nestedatt--additional_conditions"></a>
### Nested Schema for `additional_conditions`

Optional:

- `alert_type` (String) The type of the condition, `threshold` or `relative`.
- `operator` (String) The comparison the condition makes, from the same values as `operator`.
- `value` (Number) Threshold value. `null` when the condition compares `string_value`.
- `string_value` (String) Threshold value for a string series. `null` when the condition compares `value`.
- `series_names` (List of String) The series the condition is limited to. An empty list means every series.
- `series_names_except` (List of String) The series the condition ignores while it watches every other series.

<a id="nestedatt--variable_values"></a>
### Nested Schema for `variable_values`

Optional:

- `name` (String) The name of a variable on the alert's dashboard or exploration.
- `selected_label` (String) For a `select_predefined_sql` variable, the label of the filter the alert uses.
- `values` (List of String) The values the alert uses for the variable, as strings.

-> To pause an alert, update it with `paused: true`.

## Import

Import an existing alert by its ID. Get the ID from the [`betterstack_alert` data source](../data-sources/alert.md), which finds it by `dashboard_id`, `chart_id`, `exploration_id` or `name`. `terraform query` with the [`betterstack_alert` list resource](../list-resources/alert.md) lists them all, ready to import.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_alert.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_alert.example 12345
```
