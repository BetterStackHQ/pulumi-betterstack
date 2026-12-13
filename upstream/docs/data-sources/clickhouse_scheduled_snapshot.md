---
page_title: "betterstack_clickhouse_scheduled_snapshot Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A schedule that creates snapshots of a ClickHouse instance.
---

# betterstack_clickhouse_scheduled_snapshot (Data Source)

A schedule that creates snapshots of a ClickHouse instance.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_clickhouse_scheduled_snapshot" "example" {
  clickhouse_id = "12345"
  id            = "12345"
}
```

## Schema

### Address

- `clickhouse_id` (String, Required) The ID of the ClickHouse instance the schedule belongs to. Changing it replaces the resource.

### Required

- `id` (String) The ID of the ClickHouse scheduled snapshot to look up.

### Read-Only

- `id` (String) The schedule's ID, a UUID.
- `server_id` (String) The ID of the server the schedule's snapshots are taken from.
- `frequency` (String) How often we create a snapshot. A `monthly` schedule follows calendar months. Valid values: `hourly`, `daily`, `weekly`, `monthly`.
- `last_run_at` (String (RFC 3339)) When the schedule last created a snapshot, or `null` until the first one.
- `created_at` (String (RFC 3339)) When the schedule was created.
- `updated_at` (String (RFC 3339)) When the schedule was last updated.
