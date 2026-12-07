---
page_title: "betterstack_collector Resource - terraform-provider-betterstack"
subcategory: "Telemetry"
description: |-
  A Better Stack Collector agent that ingests logs, metrics, and traces from a host or cluster.
---

# betterstack_collector (Resource)

A Better Stack Collector agent that ingests logs, metrics, and traces from a host or cluster.

~> Destroying a collector deletes its data for good, so `deletion_protection` is on by default: Terraform refuses to destroy or replace it until you set `deletion_protection = false` and apply.

-> Replaces `logtail_collector`. Existing state moves over with a `moved {}` block; see the [migration guide](../guides/migration.md).

## Example Usage

### Kubernetes with configuration

```terraform
resource "betterstack_collector" "kubernetes_with_configuration" {
  name                          = "Configured K8s Collector"
  platform                      = "kubernetes"
  configuration                 = { components = { ebpf_metrics = true, logs_kubernetes = true, metrics_cluster = false }, when_full = "block", log_line_length_limit_kb = 64 }
  collector_logs_transformation = "del(.password)"
}
```

### Docker

```terraform
resource "betterstack_collector" "docker" {
  name     = "My Docker Collector"
  platform = "docker"
  note     = "For staging environment services."
}
```

### In a source group

```terraform
resource "betterstack_source_group" "example" {
  name = "Backend sources"
}

resource "betterstack_collector" "in_source_group" {
  name                          = "Configured K8s Collector"
  platform                      = "kubernetes"
  configuration                 = { components = { ebpf_metrics = true, logs_kubernetes = true, metrics_cluster = false }, when_full = "block", log_line_length_limit_kb = 64 }
  collector_logs_transformation = "del(.password)"
  source_group_id               = betterstack_source_group.example.id
}
```

## Schema

### Required

- `name` (String) Collector name.
- `platform` (String, Forces replacement) Where the collector runs. Can't be changed after the collector is created. Valid values: `docker`, `swarm`, `kubernetes`.

### Optional

- `note` (String) A note about the collector. Remove the argument to clear it.
- `data_region` (String, Forces replacement) The data region, `europe`, `us`, `singapore` or a dedicated cluster's name from [List data regions](https://betterstack.com/docs/logs/api/data-regions/). Can't be changed after the collector is created. Defaults to the organization's default data region.
- `logs_retention` (Number, Computed) Days logs are kept, one of the retention periods your plan offers.
- `metrics_retention` (Number, Computed) Days metrics are kept, one of the retention periods your plan offers.
- `ingesting_paused` (Boolean) Whether ingestion is paused for this collector. Defaults to `false`.
- `collector_logs_transformation` (String) VRL program the collector runs on each log line on your hardware, before sending it to Better Stack. Remove the argument to clear it.
- `collector_metrics_transformation` (String) VRL program the collector runs on each metric on your hardware, before sending it to Better Stack. Remove the argument to clear it.
- `collector_traces_transformation` (String) VRL program the collector runs on each span on your hardware, before sending it to Better Stack. Remove the argument to clear it.
- `ingestion_logs_transformation` (String) VRL program Better Stack runs on each log line from the collector as it's ingested. Remove the argument to clear it.
- `ingestion_traces_transformation` (String) VRL program Better Stack runs on each span from the collector as it's ingested. Remove the argument to clear it.
- `source_group_id` (String) Source group the collector's source belongs to, or `null` when it's in no group. Get the IDs via [List source groups](https://betterstack.com/docs/logs/api/list-all-existing-source-groups/).
- `live_tail_pattern` (String, Computed) The pattern Live tail shows each log line with. Columns are wrapped in braces, such as `PID: {message_json.pid} {level} {message}`. `null` when the collector's source doesn't receive logs. See [Formatting logs](https://betterstack.com/docs/logs/using-logtail/formatting-logs/). Refused when the collector's source doesn't receive logs.
- `live_tail_pattern_spans` (String, Computed) The pattern Live tail shows each span with. Columns are wrapped in braces, such as `{span.name} {duration}`. `null` when the collector's source doesn't receive spans. See [Formatting logs](https://betterstack.com/docs/logs/using-logtail/formatting-logs/). Refused when the collector's source doesn't receive spans.
- `blocked_metrics` (List of String) Metric names marked as spam, which are dropped when they're ingested. Read more about [marking metrics as spam](https://betterstack.com/docs/logs/using-logtail/transforming-ingested-data/mark-metrics-as-spam/). Defaults to `[]`.
- `team_id` (String) Team that owns the collector, such as `t123`. Defaults to the provider's `team_id`. Set it to create this object in another team. Changing it replaces the resource, because an object can't move to another team.
- `user_vector_config` (String) Your own Vector configuration in YAML, merged into the configuration the collector runs with.
- `configuration` (Attributes, Computed) The collector's components, sampling rates, batching and buffering. An update changes only the components you send. (see [below for nested schema](#nestedatt--configuration))
- `custom_bucket` (Attributes) Your own S3-compatible bucket to archive data in, or `null` when the collector uses Better Stack storage. Read more about [hosting data in your own bucket](https://betterstack.com/docs/logs/host-data-in-your-own-bucket/). Set it on create. To rotate the key pair, update only `access_key_id` and `secret_access_key`. Changing `name`, `endpoint` or `keep_data_after_retention`, or adding or removing it, replaces the resource. (see [below for nested schema](#nestedatt--custom_bucket))
- `connected_source_ids` (List of String, Computed) IDs of the sources connected to the collector's source, so you can correlate their logs and traces. Connections go both ways. The collector's source is connected to each listed source and to every source those are already connected to. Sending a list adds connections without removing any. Send `[]` to disconnect the collector's source from all of them.
- `service_fields` (Attributes List, Computed) Log fields that break data down by service. Each entry needs a `name_key`, and `type_key` can be `null` to skip it. The list replaces the existing one, and `[]` removes them all. (see [below for nested schema](#nestedatt--service_fields))
- `deletion_protection` (Boolean) Whether destroying or replacing this collector is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.

### Read-Only

- `id` (String) The ID of this collector.
- `annotations` (Attributes) Log sampling and trace collection that Kubernetes annotations set. The collector uses these values instead of `configuration.services_options` and `configuration.namespaces_options`. Is `null` when no annotation sets either. (see [below for nested schema](#nestedatt--annotations))
- `secret` (String, Sensitive) Secret the deployed collector authenticates with. Returned in every response. To print it, declare an output with `sensitive = true` and run `terraform output -raw <name>`.
- `status` (String) The collector's status, worked out from its hosts, one of `pending`, `up`, `degraded`, `unknown`, `partially_up`, `unsupported_version` or `down`.
- `source_id` (String) ID of the source the collector sends data to.
- `installation_guide_url` (String) Link to the installation guide for the collector's platform, with the install command that uses its `secret`.
- `pinged_at` (String (RFC 3339)) When a host of the collector last checked in, or `null` when no host has checked in yet.
- `created_at` (String (RFC 3339)) When the collector was created.
- `updated_at` (String (RFC 3339)) When the collector was last updated.
- `team_name` (String) Name of the team that owns the collector.

<a id="nestedatt--configuration"></a>
### Nested Schema for `configuration`

Optional:

- `components` (Attributes) Which components the collector runs, each `true` or `false`. (see [below for nested schema](#nestedatt--configuration--components))
- `logs_sample_rate` (Number) Percentage of logs to keep, from 0 to 100. Defaults to 100.
- `traces_sample_rate` (Number) Percentage of traces to keep, from 0 to 100. Defaults to 100, and 0 drops every trace.
- `merge_logs` (Boolean) Whether the collector merges lines that continue a log entry, such as a stack trace, into the entry before them.
- `merge_logs_config` (String) The VRL condition `merge_logs` uses to tell whether a line starts a new log entry. Any other line joins the entry before it.
- `disk_batch_size_mb` (Number) Size of the collector's disk buffer in MB, shown as **Batching on disk** in the web app. Defaults to 3000 and can't be less than 256.
- `memory_batch_size_mb` (Number) How much data the collector batches in memory before sending it, in MB, shown as **Batching in memory** in the web app. Defaults to 20.
- `buffer_max_events` (Number) How many events the collector's memory buffer holds before it moves them to disk. Defaults to 10000.
- `when_full` (String) What the collector does when its disk buffer is full, `drop_newest` to drop new events or `block` to wait until there's room.
- `log_line_length_limit_kb` (Number) Maximum log line length in kB, from 4 to 128. Longer lines are dropped. Defaults to 8.
- `namespaces_options` (Attributes Map) Options per namespace, keyed by namespace name. Sending a map replaces the existing options, and an empty map clears them. A Kubernetes annotation overrides a value set here. `annotations` lists the values annotations set. Where an annotation sets `log_sampling` or `ingest_traces`, an update can send only the stored value, the annotation's value, or none. (see [below for nested schema](#nestedatt--configuration--namespaces_options))
- `services_options` (Attributes Map) Options per service, keyed by service name. Sending a map replaces the existing options, and an empty map clears them. A Kubernetes annotation overrides a value set here. `annotations` lists the values annotations set. Where an annotation sets `log_sampling` or `ingest_traces`, an update can send only the stored value, the annotation's value, or none. (see [below for nested schema](#nestedatt--configuration--services_options))

<a id="nestedatt--configuration--components"></a>
### Nested Schema for `configuration.components`

Optional:

- `logs_host` (Boolean) Collect logs from the host's /var/log directory.
- `logs_docker` (Boolean) Collect logs of Docker containers that use the default json-file logging driver.
- `logs_kubernetes` (Boolean) Collect Kubernetes container logs and events.
- `logs_collector_internals` (Boolean) Collect the collector's own logs.
- `metrics_cluster` (Boolean) Collect Kubernetes object state metrics, such as pods, workloads, nodes and volumes.
- `metrics_other_databases` (Boolean) Collect Redis, MongoDB, Memcached and Kafka metrics.
- `metrics_host_os` (Boolean) Collect CPU, memory, disk, filesystem and network metrics of the host.
- `metrics_postgres` (Boolean) Collect PostgreSQL metrics.
- `metrics_mysql` (Boolean) Collect MySQL metrics.
- `metrics_elasticsearch` (Boolean) Collect Elasticsearch metrics.
- `metrics_pgbouncer` (Boolean) Collect PgBouncer metrics.
- `metrics_nginx` (Boolean) Collect Nginx metrics.
- `metrics_apache` (Boolean) Collect Apache metrics.
- `metrics_traefik` (Boolean) Collect Traefik metrics.
- `ebpf_metrics` (Boolean) Collect host metrics with eBPF.
- `ebpf_tracing_basic` (Boolean) Basic distributed tracing with eBPF.
- `ebpf_tracing_full` (Boolean) Full distributed tracing with eBPF.
- `ebpf_java_agent` (Boolean) Trace Java services with eBPF.
- `traces_opentelemetry` (Boolean) Accept OpenTelemetry traces from your SDKs over OTLP.
- `ebpf_red_metrics` (Boolean) Service map and request rate, error and duration metrics with eBPF.
- `metrics_process_statistics` (Boolean) Collect the host's process and thread counts. Counting them can use significant CPU on a host that runs very many processes.

Read-Only:

- `metrics_databases` (Boolean) Always the same as `metrics_cluster`. Send `metrics_cluster` instead.

<a id="nestedatt--configuration--namespaces_options"></a>
### Nested Schema for `configuration.namespaces_options`

Optional:

- `log_sampling` (Number) Percentage of the namespace's logs to keep, from 0 to 100.
- `ingest_traces` (Boolean) Whether to ingest the namespace's traces.

<a id="nestedatt--configuration--services_options"></a>
### Nested Schema for `configuration.services_options`

Optional:

- `log_sampling` (Number) Percentage of the service's logs to keep, from 0 to 100.
- `ingest_traces` (Boolean) Whether to ingest the service's traces.

<a id="nestedatt--custom_bucket"></a>
### Nested Schema for `custom_bucket`

Optional:

- `endpoint` (String) The S3-compatible endpoint URL of the bucket. Can't be changed after the bucket is set.
- `access_key_id` (String) The access key ID Better Stack uses to write to the bucket.
- `secret_access_key` (String) The secret access key for `access_key_id`. Write-only, so it's never returned.
- `keep_data_after_retention` (Boolean) Whether data stays in the bucket after the retention period. Can't be changed after the bucket is set.

Read-Only:

- `name` (String) The bucket's name, taken from `endpoint`.

<a id="nestedatt--service_fields"></a>
### Nested Schema for `service_fields`

Optional:

- `name_key` (String) The field to extract the service name from, such as `service.name`.
- `type_key` (String) The field to extract the service's platform from, such as `service.type`. Platforms such as Nginx, PostgreSQL or Redis are recognized in its value.

<a id="nestedatt--annotations"></a>
### Nested Schema for `annotations`

Optional:

- `services` (Attributes Map) Values that annotations on a service's workload set, keyed by service name. (see [below for nested schema](#nestedatt--annotations--services))
- `namespaces` (Attributes Map) Values that annotations on a namespace set, keyed by namespace name. (see [below for nested schema](#nestedatt--annotations--namespaces))

<a id="nestedatt--annotations--services"></a>
### Nested Schema for `annotations.services`

Optional:

- `log_sampling` (Number) Percentage of the service's logs the collector keeps, set by the `betterstack.com/log-sampling` annotation.
- `ingest_traces` (Boolean) Whether the collector ingests the service's traces, set by the `betterstack.com/collect-traces` annotation.

<a id="nestedatt--annotations--namespaces"></a>
### Nested Schema for `annotations.namespaces`

Optional:

- `log_sampling` (Number) Percentage of the namespace's logs the collector keeps, set by the `betterstack.com/log-sampling` annotation.
- `ingest_traces` (Boolean) Whether the collector ingests the namespace's traces, set by the `betterstack.com/collect-traces` annotation.

-> A failed validation returns `errors` as a list of messages, next to `invalid_attributes`.

## Import

Import an existing collector by its ID. Get the ID from the [`betterstack_collector` data source](../data-sources/collector.md), which finds it by `name`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_collector.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_collector.example 12345
```
