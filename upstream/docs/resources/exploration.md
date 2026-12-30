---
page_title: "betterstack_exploration Resource - terraform-provider-betterstack"
subcategory: "Telemetry"
description: |-
  A saved exploration, which is a chart with its queries and variables over logs, metrics, or traces.
---

# betterstack_exploration (Resource)

A saved exploration, which is a chart with its queries and variables over logs, metrics, or traces.

-> Replaces `logtail_exploration`. Existing state moves over with a `moved {}` block; see the [migration guide](../guides/migration.md).

## Example Usage

### Chart the error rate

```terraform
resource "betterstack_exploration" "errors" {
  name  = "Error Rate Analysis"
  chart = { chart_type = "line_chart" }
  queries = [{
    query_type = "sql_expression"
    sql_query  = "SELECT {{time}} AS time, count(*) AS value FROM {{source}} WHERE dt BETWEEN {{start_time}} AND {{end_time}} AND JSONExtract(raw, 'level', 'Nullable(String)') = 'error' GROUP BY time"
  }]
}
```

### Keep an exploration in a group

```terraform
resource "betterstack_exploration_group" "production" {
  name = "Production Monitoring"
}

resource "betterstack_exploration" "grouped_errors" {
  name                 = "Error Rate Analysis"
  exploration_group_id = betterstack_exploration_group.production.id
  chart                = { chart_type = "line_chart" }
  queries = [{
    query_type = "sql_expression"
    sql_query  = "SELECT {{time}} AS time, count(*) AS value FROM {{source}} WHERE dt BETWEEN {{start_time}} AND {{end_time}} AND JSONExtract(raw, 'level', 'Nullable(String)') = 'error' GROUP BY time"
  }]
}
```

## Schema

### Required

- `name` (String) Exploration name. Until you name the exploration, a name generated from its query is returned. The chart is named after the exploration, so you never send a chart name.
- `chart` (Attributes) Chart settings. `chart_type` is required on create. A funnel's `settings` accept `funnel_unit_name`, the word the chart counts in. The chart's name comes from the exploration's name. Returned without an `id`. (see [below for nested schema](#nestedatt--chart))
- `queries` (Attributes List) The chart's queries, oldest first. Updating an exploration replaces all of its queries. Each query accepts only the keys its `query_type` uses. A `sql_expression` query uses `sql_query` and `source_variable`. A `tail_query` uses `where_condition` and `source_variable`. A `static_text` query uses `static_text`, and a `funnel_query` uses `funnel_query`. A key another type uses, or more than one query on a chart other than `line_chart`, is refused. (see [below for nested schema](#nestedatt--queries))

### Optional

- `date_range_from` (String) Start of the default date range, such as `now-3h`. A funnel's range starts at `now-7d` by default. Once set, it can't be cleared. Defaults to `now-3h`.
- `date_range_to` (String) End of the default date range, such as `now`. Once set, it can't be cleared. Defaults to `now`.
- `exploration_group_id` (String) Group this exploration belongs to. Remove the argument or set it to `"0"` to clear it from its group.
- `team_id` (String) Team that owns the exploration, such as `t123`. Defaults to the provider's `team_id`. Set it to create this object in another team. Changing it replaces the resource, because an object can't move to another team.
- `variables` (Attributes List, Computed) Template variables, which the queries use by name. See [Query variables](https://betterstack.com/docs/logs/dashboards/variables/). An update replaces all variables, so a variable you leave out is removed, except the built-in `time`, `start_time`, `end_time` and `source` variables, which always exist. For a variable that already exists, any of `default_values`, `sql_definition` and `structured_value` you leave out keeps its value, unless `variable_type` changes, which clears them. `allow_multiple_values` you leave out keeps its value too. A variable sent without `values` gets empty `values`, except a `source` variable, which keeps its sources when you leave out both `values` and `structured_value`. `sql_definition` applies only to `select_with_sql` variables. `allow_multiple_values` is saved only for `select_value` and `select_with_sql` variables. A `select_with_sql` variable whose `sql_definition` is new or changed gets the first option its SQL returns. An ISO 8601 date in a `date` or `datetime` variable is saved in `values` as a Unix timestamp in microseconds. A new or changed `sql_definition` or filter `sql` runs against the selected source, and the change is refused when the query fails. A `source` variable's values are the IDs of your sources. In a `rum` exploration, pick each source as its web events, `<table_name>:web_events`. A funnel reads one source, picked in its `source` variable or in `source_id`. A funnel's `source` variable that picks one source by ID reads the source as `source_id` does. (see [below for nested schema](#nestedatt--variables))
- `source_id` (String, Computed) ID of the source the exploration reads. On create, `source_id` becomes the exploration's `source` variable. Send either `source_id` or a `source` variable, not both. A funnel needs a source in one of them. On update, `source_id` switches the variable the first query gets its source from, such as `source` or `logs`. The variable keeps its name and ID, and the exploration keeps its alerts and other variables. When you also send `variables`, the switched variable joins that list under its name, so `variables` can't also hold a variable with that name or named `source`. Better Stack never returns it, so Terraform keeps the value you set.
- `source_type` (String, Computed) The data the exploration reads from the `source_id` source. Accepted only with `source_id`. When left out, a funnel reads the first of web events, logs and spans that the source has, and any other chart the first of logs, spans, metrics and web events. A funnel can't read metrics. Valid values: `web_events`, `logs`, `spans`, `metrics`. Better Stack never returns it, so Terraform keeps the value you set.
- `product` (String, Computed) The Explore the exploration lives in. Leave it out on create to put the exploration in Telemetry's Explore. A funnel that reads only web events goes in RUM's Explore instead. Changing it moves the exploration to the other Explore.
  - `telemetry`: Telemetry's Explore.
  - `rum`: RUM's Explore, which reads an application's web events only.

### Read-Only

- `id` (String) The ID of this exploration.
- `exploration_group_name` (String) Name of the group this exploration belongs to. `null` when it's in none, or when your role can't view the group's explorations.
- `created_at` (String (RFC 3339)) When the exploration was created.
- `updated_at` (String (RFC 3339)) When the exploration was last updated.
- `url` (String) Link to this exploration's page in the Better Stack web app.
- `team_name` (String) Name of the team that owns the exploration.

<a id="nestedatt--chart"></a>
### Nested Schema for `chart`

Optional:

- `chart_type` (String) Chart type. A funnel chart can only be switched to a funnel trend chart, which shows the funnel over time, and back.
  - `line_chart`: Accepts `sql_expression` and `tail_query` queries.
  - `table_chart`: Accepts `sql_expression` queries.
  - `bar_chart`: Accepts `sql_expression` and `tail_query` queries.
  - `number_chart`: Accepts `sql_expression` and `tail_query` queries.
  - `heatmap_chart`: Accepts `sql_expression` queries.
  - `anomalies_chart`: Accepts `tail_query` queries.
  - `pie_chart`: Accepts `sql_expression` queries.
  - `scatter_chart`: Accepts `sql_expression` queries.
  - `gauge_chart`: Accepts `sql_expression` and `tail_query` queries.
  - `tail_chart`: Accepts `tail_query` queries.
  - `static_text_chart`: Accepts a `static_text` query.
  - `map_chart`: Accepts `sql_expression` queries.
  - `text_chart`: Accepts `sql_expression` and `tail_query` queries.
  - `funnel_chart`: Accepts a `funnel_query` query.
  - `funnel_trend_chart`: Accepts a `funnel_query` query.
  - `hierarchy_chart`: Accepts `sql_expression` queries.
- `description` (String) The chart's description, or `null` when it has none.
- `settings` (Attributes) Display settings for the chart type, such as unit, axes, legend, stacking and decimal places. An update changes only the settings it sends and keeps the others. (see [below for nested schema](#nestedatt--chart--settings))

Read-Only:

- `name` (String) The chart's name. Until you name the exploration, `name` holds a generated name instead.

<a id="nestedatt--chart--settings"></a>
### Nested Schema for `chart.settings`

Optional:

- `unit` (String) Unit the values are shown in, such as `percent`, `bytes` or `ms`. A `percent` value is a 0 to 1 ratio, so 0.75 shows as 75%. Thresholds, `y_axis_min`, `y_axis_max` and a gauge's `min` and `max` are ratios too. Table charts use `column_units` instead.
- `custom_unit` (Boolean) Whether `unit` is your own suffix, shown after the value as written and never scaled.
- `decimal_places` (Number) Number of decimal places shown.
- `time_column` (String) Column on the X axis, `time` by default. For a category bar chart it's the grouping column.
- `x_axis_type` (String) How the X axis is read. Usually `time`, `value` or `category`.
- `y_axis_type` (String) How the Y axis of a scatter chart is read. Usually `value` or `category`.
- `series_column` (String) Column that splits the data into series. On a heatmap it's the Y axis column.
- `value_columns` (List of String) Result columns that hold the values to chart.
- `point_size_column` (String) Column that sets each point's size on a scatter chart.
- `location_column` (String) Column holding the location on a map chart.
- `location_label` (String) What a map chart's tooltip names, either the closest city or country or the value as sent. Usually `automatic` or `original_value`.
- `label_column` (String) Column that names each hexagon on a hierarchy chart.
- `group_by_columns` (List of String) Up to two columns a hierarchy chart groups its hexagons by.
- `palette` (String) Color scale of a hierarchy chart. Usually `green_to_red` or `red_to_green`.
- `min_value` (Number) Lowest value of a hierarchy chart's color scale.
- `max_value` (Number) Highest value of a hierarchy chart's color scale.
- `link_template` (String) Link a hierarchy chart opens when you click a hexagon, with `{{column}}` placeholders.
- `y_axis_min` (Number) Lowest value on the Y axis.
- `y_axis_max` (Number) Highest value on the Y axis.
- `y_axis_auto_range` (String) How a line chart fits its Y axis when no bounds are set. Usually `include_zero` or `fit_data`.
- `y_axis_scale` (String) Scale of the Y axis. Usually `linear` or `log`.
- `min` (Number) Lower bound of a gauge.
- `max` (Number) Upper bound of a gauge, the goal value.
- `treat_missing_values` (String) How gaps in the data are drawn. Usually `connected`, `disconnected`, `zero` or `previous`.
- `stacking` (String) How series are stacked. Usually `dont_stack`, `stack` or `stack_to_100`.
- `orientation` (String) Direction of the bars on a bar chart. Usually `vertical` or `horizontal`.
- `legend` (String) Where the legend is shown. Usually `hidden`, `shown_below`, `shown_below_with_statistics` or `shown_right`.
- `series_colors` (Map of String) Color of each series on a line, bar, scatter, pie or funnel chart, keyed by its `series_name`, as a hex color such as `#22c55e`.
- `series_order` (List of String) Order the series are shown in, by name.
- `show_previous_period` (Boolean) Whether a line chart also shows the previous period.
- `color_mode` (String) How a number chart colors its value, or a gauge its arc and value. Usually `auto`, `high_green`, `high_red` or `specific_words`. A gauge accepts `auto`, `high_green` or `high_red`.
- `color_upper_threshold` (Number) Upper threshold of a number chart's or gauge's colors.
- `color_lower_threshold` (Number) Lower threshold of a number chart's or gauge's colors.
- `color_green_words` (String) Values a number chart shows in green, separated by commas.
- `color_yellow_words` (String) Values a number chart shows in yellow, separated by commas.
- `color_red_words` (String) Values a number chart shows in red, separated by commas.
- `column_units` (Attributes Map) Unit of each table column, by column name. (see [below for nested schema](#nestedatt--chart--settings--column_units))
- `percentage_highlight_columns` (List of String) Table columns holding ratios from 0 to 1, shown with a bar.
- `series_unit` (String) Unit of a heatmap's Y axis labels.
- `series_custom_unit` (Boolean) Whether `series_unit` is your own suffix.
- `heatmap_color_mode` (String) How a heatmap colors its cells. Usually `gradient` or `categorized`.
- `value_categories` (Attributes Map) Label and color of each cell value of a categorized heatmap. (see [below for nested schema](#nestedatt--chart--settings--value_categories))
- `column_widths` (Map of Number) Width of each table column, by column name, as the chart editor saves it.
- `table_width` (Number) Width of the table the `column_widths` were saved for.
- `guessed_series_colors` (Map of String) Colors the chart picked for its series, keyed by `series_name`.
- `label` (String) A legend placement the chart editor saves next to `legend`, such as `shown_below`. Charts ignore it and place the legend by `legend`.
- `text` (String) Markdown text of a text chart.
- `row_templates` (Map of String) Live tail row format of each source, by source ID.
- `sampling` (Number) Percentage of data the chart samples.
- `fresh` (Boolean) Whether the chart skips cached results.
- `funnel_unit_name` (String) Word a funnel chart counts in, such as `people`.
- `filtered_series` (List of String) Series the chart shows, by name.
- `filtered_releases` (List of String) Releases the chart shows.
- `force_source_series` (Boolean) Whether the chart shows one series per source.
- `treat_zero_values` (String) How zero values are drawn, `keep` or `drop_disconnected`. Defaults to `keep`.
- `projection` (String) Map projection of a map chart, such as `mercator`.
- `published_format` (String) Format a published chart is served in, `json` by default.
- `published_cache_for` (Number) Seconds a published chart's results are cached, 3 by default.
- `y_axis_annotations` (Attributes List) Horizontal lines drawn at values on the Y axis, each with a label and color. (see [below for nested schema](#nestedatt--chart--settings--y_axis_annotations))
- `x_axis_annotations` (Attributes List) Vertical lines drawn at values on the X axis, each with a label and color. A value is a time or a number, as the X axis reads it. (see [below for nested schema](#nestedatt--chart--settings--x_axis_annotations))

<a id="nestedatt--chart--settings--column_units"></a>
### Nested Schema for `chart.settings.column_units`

Optional:

- `unit` (String) Unit the column's values are shown in, such as `auto`, `percent` or `bytes`. A `percent` value is a 0 to 1 ratio, so 0.75 shows as 75%.
- `custom_unit` (Boolean) Whether `unit` is your own suffix, shown after the value as written and never scaled.

<a id="nestedatt--chart--settings--value_categories"></a>
### Nested Schema for `chart.settings.value_categories`

Optional:

- `label` (String) Text shown for the value.
- `color` (String) Color of the cells with the value, as a hex color such as `#22c55e`.

<a id="nestedatt--chart--settings--y_axis_annotations"></a>
### Nested Schema for `chart.settings.y_axis_annotations`

Optional:

- `value` (Number) The Y axis value the line is drawn at.
- `label` (String) Text shown next to the line.
- `color` (String) The line's color, as a hex color such as `#22c55e`. Left out, the line is gray.

<a id="nestedatt--chart--settings--x_axis_annotations"></a>
### Nested Schema for `chart.settings.x_axis_annotations`

Optional:

- `value` (String) The X axis value the line is drawn at, a time or a number.
- `label` (String) Text shown next to the line.
- `color` (String) The line's color, as a hex color such as `#22c55e`. Left out, the line is gray.

<a id="nestedatt--queries"></a>
### Nested Schema for `queries`

Optional:

- `query_type` (String) Query type. A read-only query can't be edited, only replaced with a writable one. Responses can also hold `promql_query`, `promql_v2_query` and `promql_via_llm` for queries made in the web app.
  - `sql_expression`: A query written in SQL. You can write it through the API.
  - `tail_query`: The filter of a tail chart. You can write it through the API.
  - `static_text`: The text of a `static_text_chart`. You can write it through the API.
  - `pql_expression`: A query written in PQL. Read-only.
  - `tail_query_builder`: A tail chart's query made in the query builder. Read-only.
  - `query_builder`: A query made in the query builder. Read-only.
  - `funnel_query`: A funnel's one query. You can write it through the API.
- `name` (String) The query's name.
- `sql_query` (String) The SQL the query runs. Present for `sql_expression`, `pql_expression`, `query_builder`, `tail_query_builder` and `funnel_query` queries, and omitted when not set. Read-only except for `sql_expression`. The sources it names are returned by source ID and type, such as `{{source:123:logs}}`.
- `pql_query` (String) The PQL the query is written in. Present only for `pql_expression` queries.
- `where_condition` (String) The query's filter. Present only for `tail_query` and `tail_query_builder` queries, and omitted when not set.
- `static_text` (String) The query's Markdown content. Present only for `static_text` queries, and omitted when not set.
- `source_variable` (String) The sources the query reads, as a `source` variable's name such as `source`, or `source:` followed by comma-separated source IDs from [List sources](https://betterstack.com/docs/logs/api/list-all-existing-sources/), each with the data it reads, such as `source:123:logs` or `source:123:spans`. The answer always names the type. An ID sent without one reads the source's events. Put services in parentheses after the entry, such as `source:123:logs(api)`. An entry whose source was removed is returned as it was saved. An `sql_expression` query reads the source its `FROM` names, such as `{{source:123:exceptions}}`. When its `FROM` reads `{{source}}` and sources are sent here, its SQL is rewritten to read them. Defaults to `source` on create.
- `x_axis` (Attributes List) X-axis blocks of a `query_builder` or `tail_query_builder` query. Read-only. (see [below for nested schema](#nestedatt--queries--x_axis))
- `y_axis` (Attributes List) Y-axis blocks of a `query_builder` or `tail_query_builder` query. Read-only. (see [below for nested schema](#nestedatt--queries--y_axis))
- `point_size` (Attributes List) Point size blocks of a `query_builder` or `tail_query_builder` query. Read-only. (see [below for nested schema](#nestedatt--queries--point_size))
- `coordinates` (Attributes List) Coordinate blocks of a `query_builder` or `tail_query_builder` query. Read-only. (see [below for nested schema](#nestedatt--queries--coordinates))
- `filters` (Attributes List) Filter blocks of a `query_builder` or `tail_query_builder` query. Read-only. (see [below for nested schema](#nestedatt--queries--filters))
- `where` (Attributes List) Where blocks of a `query_builder` or `tail_query_builder` query. Read-only. (see [below for nested schema](#nestedatt--queries--where))
- `group_by` (Attributes List) Grouping blocks of a `query_builder` or `tail_query_builder` query. Read-only. (see [below for nested schema](#nestedatt--queries--group_by))
- `having` (Attributes List) Having blocks of a `query_builder` or `tail_query_builder` query. Read-only. (see [below for nested schema](#nestedatt--queries--having))
- `order_by` (Attributes List) Ordering blocks of a `query_builder` or `tail_query_builder` query. Read-only. (see [below for nested schema](#nestedatt--queries--order_by))
- `funnel_query` (Attributes) A funnel's steps, session field and breakdown. Present only for `funnel_query` queries. An update changes only the fields you send. (see [below for nested schema](#nestedatt--queries--funnel_query))

Read-Only:

- `id` (String) The query's ID.

<a id="nestedatt--queries--x_axis"></a>
### Nested Schema for `queries.x_axis`

Optional:

- `explore_block_type` (String) What the block reads, such as `count`, `field`, `json_value`, `json_value_from_column`, `special_column`, `virtual_field` or `search`.
- `value` (String) The column or field the block reads, such as `dt`.
- `type` (String) The value's data type, such as `datetime`.
- `name` (String) The name the block is shown with. The editor shows `value` when it's empty.
- `measure` (String) The aggregation applied to the value, such as `avg`, `count`, `uniq`, `max`, `min`, `sum` or `p95`.
- `value_type` (String) `rate` to chart the value's rate of change.
- `operator` (String) The comparison of a filter block.
- `operator_symbol` (String) The filter block's comparison written as a symbol.
- `condition_value` (String) The value a filter block compares against.
- `series_name` (String) The name a Y-axis or coordinates block's series is shown as.
- `logical_operator` (String) How a filter block joins the filters before it, `and` or `or`. Defaults to `and`.
- `direction` (String) The sort direction of an order block, `asc` or `desc`.
- `interval_seconds` (Number) The time bucket size in seconds, for a time block on the X axis.
- `kind` (String) `metric` for an aggregated value, or `label` for a raw dimension.
- `schema` (String) The source's storage layout, `row_based` or `column_based`.

<a id="nestedatt--queries--y_axis"></a>
### Nested Schema for `queries.y_axis`

Optional:

- `explore_block_type` (String) What the block reads, such as `count`, `field`, `json_value`, `json_value_from_column`, `special_column`, `virtual_field` or `search`.
- `value` (String) The column or field the block reads, such as `dt`.
- `type` (String) The value's data type, such as `datetime`.
- `name` (String) The name the block is shown with. The editor shows `value` when it's empty.
- `measure` (String) The aggregation applied to the value, such as `avg`, `count`, `uniq`, `max`, `min`, `sum` or `p95`.
- `value_type` (String) `rate` to chart the value's rate of change.
- `operator` (String) The comparison of a filter block.
- `operator_symbol` (String) The filter block's comparison written as a symbol.
- `condition_value` (String) The value a filter block compares against.
- `series_name` (String) The name a Y-axis or coordinates block's series is shown as.
- `logical_operator` (String) How a filter block joins the filters before it, `and` or `or`. Defaults to `and`.
- `direction` (String) The sort direction of an order block, `asc` or `desc`.
- `interval_seconds` (Number) The time bucket size in seconds, for a time block on the X axis.
- `kind` (String) `metric` for an aggregated value, or `label` for a raw dimension.
- `schema` (String) The source's storage layout, `row_based` or `column_based`.

<a id="nestedatt--queries--point_size"></a>
### Nested Schema for `queries.point_size`

Optional:

- `explore_block_type` (String) What the block reads, such as `count`, `field`, `json_value`, `json_value_from_column`, `special_column`, `virtual_field` or `search`.
- `value` (String) The column or field the block reads, such as `dt`.
- `type` (String) The value's data type, such as `datetime`.
- `name` (String) The name the block is shown with. The editor shows `value` when it's empty.
- `measure` (String) The aggregation applied to the value, such as `avg`, `count`, `uniq`, `max`, `min`, `sum` or `p95`.
- `value_type` (String) `rate` to chart the value's rate of change.
- `operator` (String) The comparison of a filter block.
- `operator_symbol` (String) The filter block's comparison written as a symbol.
- `condition_value` (String) The value a filter block compares against.
- `series_name` (String) The name a Y-axis or coordinates block's series is shown as.
- `logical_operator` (String) How a filter block joins the filters before it, `and` or `or`. Defaults to `and`.
- `direction` (String) The sort direction of an order block, `asc` or `desc`.
- `interval_seconds` (Number) The time bucket size in seconds, for a time block on the X axis.
- `kind` (String) `metric` for an aggregated value, or `label` for a raw dimension.
- `schema` (String) The source's storage layout, `row_based` or `column_based`.

<a id="nestedatt--queries--coordinates"></a>
### Nested Schema for `queries.coordinates`

Optional:

- `explore_block_type` (String) What the block reads, such as `count`, `field`, `json_value`, `json_value_from_column`, `special_column`, `virtual_field` or `search`.
- `value` (String) The column or field the block reads, such as `dt`.
- `type` (String) The value's data type, such as `datetime`.
- `name` (String) The name the block is shown with. The editor shows `value` when it's empty.
- `measure` (String) The aggregation applied to the value, such as `avg`, `count`, `uniq`, `max`, `min`, `sum` or `p95`.
- `value_type` (String) `rate` to chart the value's rate of change.
- `operator` (String) The comparison of a filter block.
- `operator_symbol` (String) The filter block's comparison written as a symbol.
- `condition_value` (String) The value a filter block compares against.
- `series_name` (String) The name a Y-axis or coordinates block's series is shown as.
- `logical_operator` (String) How a filter block joins the filters before it, `and` or `or`. Defaults to `and`.
- `direction` (String) The sort direction of an order block, `asc` or `desc`.
- `interval_seconds` (Number) The time bucket size in seconds, for a time block on the X axis.
- `kind` (String) `metric` for an aggregated value, or `label` for a raw dimension.
- `schema` (String) The source's storage layout, `row_based` or `column_based`.

<a id="nestedatt--queries--filters"></a>
### Nested Schema for `queries.filters`

Optional:

- `explore_block_type` (String) What the block reads, such as `count`, `field`, `json_value`, `json_value_from_column`, `special_column`, `virtual_field` or `search`.
- `value` (String) The column or field the block reads, such as `dt`.
- `type` (String) The value's data type, such as `datetime`.
- `name` (String) The name the block is shown with. The editor shows `value` when it's empty.
- `measure` (String) The aggregation applied to the value, such as `avg`, `count`, `uniq`, `max`, `min`, `sum` or `p95`.
- `value_type` (String) `rate` to chart the value's rate of change.
- `operator` (String) The comparison of a filter block.
- `operator_symbol` (String) The filter block's comparison written as a symbol.
- `condition_value` (String) The value a filter block compares against.
- `series_name` (String) The name a Y-axis or coordinates block's series is shown as.
- `logical_operator` (String) How a filter block joins the filters before it, `and` or `or`. Defaults to `and`.
- `direction` (String) The sort direction of an order block, `asc` or `desc`.
- `interval_seconds` (Number) The time bucket size in seconds, for a time block on the X axis.
- `kind` (String) `metric` for an aggregated value, or `label` for a raw dimension.
- `schema` (String) The source's storage layout, `row_based` or `column_based`.

<a id="nestedatt--queries--where"></a>
### Nested Schema for `queries.where`

Optional:

- `explore_block_type` (String) What the block reads, such as `count`, `field`, `json_value`, `json_value_from_column`, `special_column`, `virtual_field` or `search`.
- `value` (String) The column or field the block reads, such as `dt`.
- `type` (String) The value's data type, such as `datetime`.
- `name` (String) The name the block is shown with. The editor shows `value` when it's empty.
- `measure` (String) The aggregation applied to the value, such as `avg`, `count`, `uniq`, `max`, `min`, `sum` or `p95`.
- `value_type` (String) `rate` to chart the value's rate of change.
- `operator` (String) The comparison of a filter block.
- `operator_symbol` (String) The filter block's comparison written as a symbol.
- `condition_value` (String) The value a filter block compares against.
- `series_name` (String) The name a Y-axis or coordinates block's series is shown as.
- `logical_operator` (String) How a filter block joins the filters before it, `and` or `or`. Defaults to `and`.
- `direction` (String) The sort direction of an order block, `asc` or `desc`.
- `interval_seconds` (Number) The time bucket size in seconds, for a time block on the X axis.
- `kind` (String) `metric` for an aggregated value, or `label` for a raw dimension.
- `schema` (String) The source's storage layout, `row_based` or `column_based`.

<a id="nestedatt--queries--group_by"></a>
### Nested Schema for `queries.group_by`

Optional:

- `explore_block_type` (String) What the block reads, such as `count`, `field`, `json_value`, `json_value_from_column`, `special_column`, `virtual_field` or `search`.
- `value` (String) The column or field the block reads, such as `dt`.
- `type` (String) The value's data type, such as `datetime`.
- `name` (String) The name the block is shown with. The editor shows `value` when it's empty.
- `measure` (String) The aggregation applied to the value, such as `avg`, `count`, `uniq`, `max`, `min`, `sum` or `p95`.
- `value_type` (String) `rate` to chart the value's rate of change.
- `operator` (String) The comparison of a filter block.
- `operator_symbol` (String) The filter block's comparison written as a symbol.
- `condition_value` (String) The value a filter block compares against.
- `series_name` (String) The name a Y-axis or coordinates block's series is shown as.
- `logical_operator` (String) How a filter block joins the filters before it, `and` or `or`. Defaults to `and`.
- `direction` (String) The sort direction of an order block, `asc` or `desc`.
- `interval_seconds` (Number) The time bucket size in seconds, for a time block on the X axis.
- `kind` (String) `metric` for an aggregated value, or `label` for a raw dimension.
- `schema` (String) The source's storage layout, `row_based` or `column_based`.

<a id="nestedatt--queries--having"></a>
### Nested Schema for `queries.having`

Optional:

- `explore_block_type` (String) What the block reads, such as `count`, `field`, `json_value`, `json_value_from_column`, `special_column`, `virtual_field` or `search`.
- `value` (String) The column or field the block reads, such as `dt`.
- `type` (String) The value's data type, such as `datetime`.
- `name` (String) The name the block is shown with. The editor shows `value` when it's empty.
- `measure` (String) The aggregation applied to the value, such as `avg`, `count`, `uniq`, `max`, `min`, `sum` or `p95`.
- `value_type` (String) `rate` to chart the value's rate of change.
- `operator` (String) The comparison of a filter block.
- `operator_symbol` (String) The filter block's comparison written as a symbol.
- `condition_value` (String) The value a filter block compares against.
- `series_name` (String) The name a Y-axis or coordinates block's series is shown as.
- `logical_operator` (String) How a filter block joins the filters before it, `and` or `or`. Defaults to `and`.
- `direction` (String) The sort direction of an order block, `asc` or `desc`.
- `interval_seconds` (Number) The time bucket size in seconds, for a time block on the X axis.
- `kind` (String) `metric` for an aggregated value, or `label` for a raw dimension.
- `schema` (String) The source's storage layout, `row_based` or `column_based`.

<a id="nestedatt--queries--order_by"></a>
### Nested Schema for `queries.order_by`

Optional:

- `explore_block_type` (String) What the block reads, such as `count`, `field`, `json_value`, `json_value_from_column`, `special_column`, `virtual_field` or `search`.
- `value` (String) The column or field the block reads, such as `dt`.
- `type` (String) The value's data type, such as `datetime`.
- `name` (String) The name the block is shown with. The editor shows `value` when it's empty.
- `measure` (String) The aggregation applied to the value, such as `avg`, `count`, `uniq`, `max`, `min`, `sum` or `p95`.
- `value_type` (String) `rate` to chart the value's rate of change.
- `operator` (String) The comparison of a filter block.
- `operator_symbol` (String) The filter block's comparison written as a symbol.
- `condition_value` (String) The value a filter block compares against.
- `series_name` (String) The name a Y-axis or coordinates block's series is shown as.
- `logical_operator` (String) How a filter block joins the filters before it, `and` or `or`. Defaults to `and`.
- `direction` (String) The sort direction of an order block, `asc` or `desc`.
- `interval_seconds` (Number) The time bucket size in seconds, for a time block on the X axis.
- `kind` (String) `metric` for an aggregated value, or `label` for a raw dimension.
- `schema` (String) The source's storage layout, `row_based` or `column_based`.

<a id="nestedatt--queries--funnel_query"></a>
### Nested Schema for `queries.funnel_query`

Optional:

- `steps` (Attributes List) The funnel's steps in journey order, 2 to 32. An update with `steps` replaces every step. (see [below for nested schema](#nestedatt--queries--funnel_query--steps))
- `session_field` (String) Field that ties one journey's events together. Defaults to `session_id`. Use `user.id` to follow an identified user. An empty value resets it to `session_id`.
- `breakdown_field` (String) Field each step is split by, such as `contexts.browser.name`. An empty value removes the breakdown.

Read-Only:

- `breakdown` (Attributes) The breakdown the funnel is split by, with its field in `value`. (see [below for nested schema](#nestedatt--queries--funnel_query--breakdown))

<a id="nestedatt--queries--funnel_query--steps"></a>
### Nested Schema for `queries.funnel_query.steps`

Required:

- `conditions` (String) Live tail query that the step's events match, such as `payload.meta.path="/cart"`.

Optional:

- `name` (String) Step name shown on the chart. Defaults to `Step <n>`.

<a id="nestedatt--queries--funnel_query--breakdown"></a>
### Nested Schema for `queries.funnel_query.breakdown`

Optional:

- `value` (String) The field each step is split by, such as `contexts.browser.name`.
- `type` (String) The type of the breakdown field, always `string`.

<a id="nestedatt--variables"></a>
### Nested Schema for `variables`

Optional:

- `name` (String) The variable's name, used as `{{name}}` in queries.
- `variable_type` (String) Variable kind. A variable named `source` sent without `variable_type` is a `source` variable. Valid values: `source`, `date`, `datetime`, `string`, `number`, `sql_expression`, `select_value`, `boolean`, `select_with_sql`, `multi_select_with_sql`, `select_predefined_sql`.
- `values` (List of String) The variable's current values as strings, or an empty array when it has none. For a `source` variable, these are the IDs of the selected sources.
- `default_values` (List of String) The variable's default values as strings, or an empty array when it has none.
- `sql_definition` (String) The SQL expression whose distinct values are the options of a `select_with_sql` variable, such as `label('service')`. When the exploration is saved, the expression is checked against the metrics of the variable's source. A logs source's metrics hold its logs' labels, so read a field with `label()`, not from `raw`.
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
- `service_ids` (List of String) Selected services of a `source` variable.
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

-> Telemetry's and RUM's Explore are both served on telemetry.betterstack.com and rum.betterstack.com. `product` says which one an exploration lives in.

-> Alerts on explorations are only for Telemetry's Explore. A funnel can't have alerts.

## Import

Import an existing exploration by its ID. Get the ID from the [`betterstack_exploration` data source](../data-sources/exploration.md), which finds it by `exploration_group_id` or `name`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_exploration.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_exploration.example 12345
```
