---
page_title: "betterstack_otlp Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  An export that sends the metrics of a team's servers in this zone to your OTLP receiver every minute.
---

# betterstack_otlp (Resource)

An export that sends the metrics of a team's servers in this zone to your OTLP receiver every minute.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_otlp" "example" {
  name           = "metrics-to-telemetry"
  endpoint       = "https://otlp.example.com"
  resource_types = ["server"]
  team_id        = "t123"
}
```

## Schema

### Required

- `name` (String) The export's name, up to 255 characters. Must be unique in the organization.
- `endpoint` (String) The base URL of your OTLP receiver over HTTP, such as `https://otlp.example.com`. We add `/v1/metrics` unless the URL already ends with it. Must use `https` and have up to 2048 characters. Can't include credentials, a query string or a fragment. An IP address in a private, loopback, link-local or multicast range is refused.
- `resource_types` (List of String) The kinds of resources the export sends metrics of. Use `server`. Can't be empty.

### Optional

- `headers` (Map of String, Sensitive, Computed) The headers your receiver needs, such as `Authorization`, as an object that maps each header to a string value. You can send up to 16 headers, 8 KiB in total. We set `Content-Type`, `Content-Encoding` and `User-Agent` ourselves, and connection and proxy headers such as `Host`, `Connection` or `X-Forwarded-For` aren't allowed. An update replaces all headers. Responses show only the names, in `header_names`. Better Stack never returns it, so Terraform keeps the value you set.
- `team_id` (String, Forces replacement) The ID of the team whose metrics the export sends. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/). Defaults to the provider's `team_id`. Required when the provider has none.
- `temporality` (String) How we send the byte counters. Defaults to `cumulative`. Defaults to `cumulative`.
  - `cumulative`: Each data point holds the total since the series started.
  - `delta`: Each data point holds the bytes of one interval. Prometheus-based backends refuse `delta`.
- `status` (String) Whether the export is sending. A paused export set to `active` again sends metrics from that moment on. Defaults to `active`.
  - `active`: The export sends metrics every minute.
  - `paused`: The export sends nothing.

### Read-Only

- `id` (String) The ID of this OTLP export.
- `id` (String) The export's ID, a UUID.
- `header_names` (List of String) The names of the export's headers, in alphabetical order.
- `paused_reason` (String) Why we paused the export, or `null` while the export is active or when you paused it.
  - `delivery_failed`: No request reached the receiver for 24 hours.
  - `destination_refused`: The endpoint's hostname resolved to a private or otherwise refused address.
- `last_delivered_at` (String (RFC 3339)) When the receiver last accepted a request.
- `last_error` (String) Why the last delivery failed, such as HTTP 401, or how many data points the receiver rejected. `last_error` is `null` after a delivery without a problem.
- `last_error_at` (String (RFC 3339)) When the error in `last_error` happened.
- `created_at` (String (RFC 3339)) When the export was created.
- `updated_at` (String (RFC 3339)) When the export was last updated.

-> An export belongs to one availability zone, like a webhook. A team with resources in three zones needs an export in each zone.

## Import

Import an existing OTLP export by its ID. Get the ID from the [`betterstack_otlp` data source](../data-sources/otlp.md), which finds it by `team_id`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_otlp.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_otlp.example 12345
```
