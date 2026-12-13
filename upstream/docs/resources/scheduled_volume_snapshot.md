---
page_title: "betterstack_scheduled_volume_snapshot Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A schedule that creates snapshots of a volume.
---

# betterstack_scheduled_volume_snapshot (Resource)

A schedule that creates snapshots of a volume.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_ssh_key" "example" {
  slug       = "my-laptop"
  public_key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIEF0uIiLF54lpavoiG7O95cChLJ80vbi0Nh08Kf3+G/a me@example.com"
  team_id    = "t123"
}

resource "betterstack_network" "example" {
  name             = "internal"
  ip_prefix        = "10.0.0.0"
  ip_prefix_length = 16
  team_id          = "t123"
}

resource "betterstack_server" "example" {
  team_id     = "t123"
  name        = "web-1"
  server_type = "AM1"
  image       = "ubuntu-26-04"
  ssh_keys    = [betterstack_ssh_key.example.slug]
  network_ids = [betterstack_network.example.id]
}

resource "betterstack_volume" "example" {
  name      = "pvc-1769fb8d-6be3-4b70-810e-21004154a69b"
  size_gb   = 10
  server_id = betterstack_server.example.id
}

resource "betterstack_scheduled_volume_snapshot" "example" {
  volume_id = betterstack_volume.example.id
  frequency = "daily"
}
```

## Schema

### Required

- `volume_id` (String, Forces replacement) The ID of the volume the schedule creates snapshots of. Get it via [List volumes](https://betterstack.com/docs/cloud/api/volumes/list-volumes/). Can't be changed after the schedule is created.
- `frequency` (String) How often we create a snapshot. A monthly schedule runs on the same day each month. Valid values: `hourly`, `daily`, `weekly`, `monthly`.

### Read-Only

- `id` (String) The ID of this scheduled volume snapshot.
- `id` (String) The schedule's ID, a UUID.
- `last_run_at` (String (RFC 3339)) When the schedule last created a snapshot, or `null` until the schedule first runs.
- `created_at` (String (RFC 3339)) When the schedule was created.
- `updated_at` (String (RFC 3339)) When the schedule was last updated.

## Import

Import an existing scheduled volume snapshot by its ID. Get the ID via [List volume snapshot schedules](https://betterstack.com/docs/cloud/api/scheduled-volume-snapshots/list-scheduled-volume-snapshots/).

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_scheduled_volume_snapshot.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_scheduled_volume_snapshot.example 12345
```
