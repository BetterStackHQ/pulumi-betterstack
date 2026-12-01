---
page_title: "betterstack_valkey_scheduled_snapshot Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A schedule that creates a snapshot of a Valkey instance at a regular interval, always from the instance's current primary.
---

# betterstack_valkey_scheduled_snapshot (Resource)

A schedule that creates a snapshot of a Valkey instance at a regular interval, always from the instance's current primary.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_valkey" "example" {
  name    = "example"
  type    = "VK1"
  team_id = "t123"
}

resource "betterstack_valkey_scheduled_snapshot" "example" {
  valkey_id = betterstack_valkey.example.id
  frequency = "hourly"
}
```

## Schema

### Address

This object lives under a parent collection, so its parent is part of its address.

- `valkey_id` (String, Required) The ID of the Valkey instance. Changing it replaces the resource.

### Required

- `frequency` (String) How often we create a snapshot. A `monthly` schedule follows calendar months. Valid values: `hourly`, `daily`, `weekly`, `monthly`.

### Read-Only

- `id` (String) The ID of this Valkey scheduled snapshot.
- `id` (String) The schedule ID, a UUID.
- `server_id` (String) The ID of the server behind the instance's current primary, which changes to the new primary's server after a failover.
- `last_run_at` (String (RFC 3339)) When the schedule last ran, or `null` before the first run.
- `created_at` (String (RFC 3339)) When the schedule was created.
- `updated_at` (String (RFC 3339)) When the schedule was last updated.

## Import

Import an existing Valkey scheduled snapshot by its ID as `valkey_id/id`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_valkey_scheduled_snapshot.example
  id = "<valkey_id>/12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_valkey_scheduled_snapshot.example <valkey_id>/12345
```
