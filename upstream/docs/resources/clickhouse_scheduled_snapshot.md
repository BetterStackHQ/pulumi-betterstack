---
page_title: "betterstack_clickhouse_scheduled_snapshot Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A schedule that creates snapshots of a ClickHouse instance.
---

# betterstack_clickhouse_scheduled_snapshot (Resource)

A schedule that creates snapshots of a ClickHouse instance.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_clickhouse" "example" {
  name    = "web-analytics"
  type    = "CH1"
  team_id = "t123"
}

resource "betterstack_clickhouse_scheduled_snapshot" "example" {
  clickhouse_id = betterstack_clickhouse.example.id
  frequency     = "hourly"
}
```

## Schema

### Address

This object lives under a parent collection, so its parent is part of its address.

- `clickhouse_id` (String, Required) The ID of the ClickHouse instance the schedule belongs to. Changing it replaces the resource.

### Required

- `frequency` (String) How often we create a snapshot. A `monthly` schedule follows calendar months. Valid values: `hourly`, `daily`, `weekly`, `monthly`.

### Read-Only

- `id` (String) The ID of this ClickHouse scheduled snapshot.
- `id` (String) The schedule's ID, a UUID.
- `server_id` (String) The ID of the server the schedule's snapshots are taken from.
- `last_run_at` (String (RFC 3339)) When the schedule last created a snapshot, or `null` until the first one.
- `created_at` (String (RFC 3339)) When the schedule was created.
- `updated_at` (String (RFC 3339)) When the schedule was last updated.

## Import

Import an existing ClickHouse scheduled snapshot by its ID as `clickhouse_id/id`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_clickhouse_scheduled_snapshot.example
  id = "<clickhouse_id>/12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_clickhouse_scheduled_snapshot.example <clickhouse_id>/12345
```
