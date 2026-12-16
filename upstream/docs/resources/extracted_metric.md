---
page_title: "betterstack_extracted_metric Resource - terraform-provider-betterstack"
subcategory: "Telemetry"
description: |-
  A rule that extracts a metric, or a label, from a source's logs using its `sql_expression`.
---

# betterstack_extracted_metric (Resource)

A rule that extracts a metric, or a label, from a source's logs using its `sql_expression`.

-> Replaces `logtail_metric`. Existing state moves over with a `moved {}` block; see the [migration guide](../guides/migration.md).

## Example Usage

### Chart request durations from your logs

```terraform
resource "betterstack_source" "app" {
  name     = "Production app"
  platform = "ubuntu"
}

resource "betterstack_extracted_metric" "duration" {
  source_id      = betterstack_source.app.id
  name           = "duration_ms"
  sql_expression = "JSONExtract(raw, 'message_json', 'duration_ms', 'Nullable(Float64)')"
  aggregations   = ["avg", "histogram", "min", "max"]
}
```

### Extract a label to filter by

```terraform
resource "betterstack_source" "app" {
  name     = "Production app"
  platform = "ubuntu"
}

resource "betterstack_extracted_metric" "log_type" {
  source_id      = betterstack_source.app.id
  name           = "log_type"
  sql_expression = "JSONExtract(raw, 'message_json', 'log_type', 'Nullable(String)')"
}
```

## Schema

### Address

This object lives under a parent collection, so its parent is part of its address.

- `source_id` (String, Required) The ID of the parent this source belongs to. Changing it replaces the resource.

### Required

- `name` (String) Metric or label name.
- `sql_expression` (String) SQL expression evaluated for each log. Log fields are in the `raw` JSON field, so read them with `JSONExtract(raw, ..., 'Nullable(Type)')`.

### Optional

- `team_id` (String) Team that owns the metric's source, such as `t123`. Defaults to the provider's `team_id`. Set it to create this object in another team. Changing it replaces the resource, because an object can't move to another team.
- `type` (String, Computed) ClickHouse type the value is stored as.
  - `string`: Text.
  - `string_low_cardinality`: Text with few distinct values, such as a status or a host name.
  - `int64_delta`: A whole number, stored with delta encoding.
  - `int64`: A whole number.
  - `uint64_delta`: A whole number of zero or more, stored with delta encoding.
  - `uint64`: A whole number of zero or more.
  - `float64_delta`: A decimal number, stored with delta encoding.
  - `datetime64_delta`: A date and time, stored with delta encoding.
  - `boolean`: True or false.
- `aggregations` (List of String, Computed) Aggregations to precompute, `avg`, `count`, `uniq`, `max`, `min`, `sum` or `histogram`. An empty array makes this a label rather than a metric.
- `build_type` (String) Whether this change also applies to logs already stored. Defaults to `new_data`. Better Stack never returns it, so Terraform keeps the value you set.
  - `new_data`: Applies the rule to new logs only.
  - `historical_logs`: Also rebuilds the stored metrics from the retained logs, which is expensive.

### Read-Only

- `id` (String) The ID of this extracted metric.

-> Metrics and labels share this resource. A rule with aggregations is a metric, and one without is a label.

## Import

Import an existing extracted metric by its ID as `source_id/id`. Get the ID from [List extracted metrics](https://betterstack.com/docs/logs/api/list-all-existing-metrics/). The [`betterstack_extracted_metric` data source](../data-sources/extracted_metric.md) also finds it by `name`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_extracted_metric.example
  id = "<source_id>/m-123"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_extracted_metric.example <source_id>/m-123
```
