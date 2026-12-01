---
page_title: "betterstack_scheduled_volume_snapshot Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A schedule that creates snapshots of a volume.
---

# betterstack_scheduled_volume_snapshot (Data Source)

A schedule that creates snapshots of a volume.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_scheduled_volume_snapshot" "example" {
  id = "12345"
}
```

## Schema

### Required

- `id` (String) The ID of the scheduled volume snapshot to look up.

### Read-Only

- `id` (String) The schedule's ID, a UUID.
- `volume_id` (String) The ID of the volume the schedule creates snapshots of. Get it via [List volumes](https://betterstack.com/docs/cloud/api/volumes/list-volumes/).
- `frequency` (String) How often we create a snapshot. A monthly schedule runs on the same day each month. Valid values: `hourly`, `daily`, `weekly`, `monthly`.
- `last_run_at` (String (RFC 3339)) When the schedule last created a snapshot, or `null` until the schedule first runs.
- `created_at` (String (RFC 3339)) When the schedule was created.
- `updated_at` (String (RFC 3339)) When the schedule was last updated.
