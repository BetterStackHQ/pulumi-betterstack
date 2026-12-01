---
page_title: "betterstack_mysql_scheduled_snapshot Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A schedule that creates snapshots of a MySQL instance at a regular interval.
---

# betterstack_mysql_scheduled_snapshot (Data Source)

A schedule that creates snapshots of a MySQL instance at a regular interval.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_mysql_scheduled_snapshot" "example" {
  mysql_id = "12345"
  id       = "12345"
}
```

## Schema

### Address

- `mysql_id` (String, Required) The ID of the MySQL instance the schedule belongs to. Changing it replaces the resource.

### Required

- `id` (String) The ID of the MySQL scheduled snapshot to look up.

### Read-Only

- `id` (String) The schedule's ID, a UUID.
- `server_id` (String) The ID of the server that runs the instance's current primary, which changes when the instance fails over.
- `frequency` (String) How often we create a snapshot. A month is a calendar month. Valid values: `hourly`, `daily`, `weekly`, `monthly`.
- `last_run_at` (String (RFC 3339)) When the schedule last created a snapshot, or `null` before the first one.
- `created_at` (String (RFC 3339)) When the schedule was created.
- `updated_at` (String (RFC 3339)) When the schedule was last updated.
