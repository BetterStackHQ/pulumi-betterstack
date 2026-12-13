---
page_title: "betterstack_scheduled_snapshot Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A schedule that creates snapshots of a server.
---

# betterstack_scheduled_snapshot (Data Source)

A schedule that creates snapshots of a server.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_scheduled_snapshot" "example" {
  server_id = "7e297181-f678-4b87-a2cf-704540457066"
}
```

## Schema

### Lookup

Set `id`, or filter attributes matching exactly one record.

- `id` (String) Look up by id.
- `server_id` (String) The ID of the server the schedule creates snapshots of. Get it via [List servers](https://betterstack.com/docs/cloud/api/servers/list-servers/).

### Read-Only

- `id` (String) The schedule's ID, a UUID.
- `frequency` (String) How often we create a snapshot. A monthly schedule runs on the same day each month. Valid values: `hourly`, `daily`, `weekly`, `monthly`.
- `last_run_at` (String (RFC 3339)) When the schedule last created a snapshot, or `null` until the schedule first runs.
- `created_at` (String (RFC 3339)) When the schedule was created.
- `updated_at` (String (RFC 3339)) When the schedule was last updated.
