---
page_title: "betterstack_valkey_scheduled_snapshot Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A schedule that creates a snapshot of a Valkey instance at a regular interval, always from the instance's current primary.
---

# betterstack_valkey_scheduled_snapshot (Data Source)

A schedule that creates a snapshot of a Valkey instance at a regular interval, always from the instance's current primary.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_valkey_scheduled_snapshot" "example" {
  valkey_id = "12345"
  id        = "12345"
}
```

## Schema

### Address

- `valkey_id` (String, Required) The ID of the Valkey instance. Changing it replaces the resource.

### Required

- `id` (String) The ID of the Valkey scheduled snapshot to look up.

### Read-Only

- `id` (String) The schedule ID, a UUID.
- `server_id` (String) The ID of the server behind the instance's current primary, which changes to the new primary's server after a failover.
- `frequency` (String) How often we create a snapshot. A `monthly` schedule follows calendar months. Valid values: `hourly`, `daily`, `weekly`, `monthly`.
- `last_run_at` (String (RFC 3339)) When the schedule last ran, or `null` before the first run.
- `created_at` (String (RFC 3339)) When the schedule was created.
- `updated_at` (String (RFC 3339)) When the schedule was last updated.
