---
page_title: "betterstack_scheduled_snapshot Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A schedule that creates snapshots of a server.
---

# betterstack_scheduled_snapshot (Resource)

A schedule that creates snapshots of a server.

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
  name             = "example"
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

resource "betterstack_scheduled_snapshot" "example" {
  server_id = betterstack_server.example.id
  frequency = "hourly"
}
```

## Schema

### Required

- `server_id` (String, Forces replacement) The ID of the server the schedule creates snapshots of. Get it via [List servers](https://betterstack.com/docs/cloud/api/servers/list-servers/). Can't be changed after the schedule is created.
- `frequency` (String) How often we create a snapshot. A monthly schedule runs on the same day each month. Valid values: `hourly`, `daily`, `weekly`, `monthly`.

### Read-Only

- `id` (String) The ID of this scheduled snapshot.
- `id` (String) The schedule's ID, a UUID.
- `last_run_at` (String (RFC 3339)) When the schedule last created a snapshot, or `null` until the schedule first runs.
- `created_at` (String (RFC 3339)) When the schedule was created.
- `updated_at` (String (RFC 3339)) When the schedule was last updated.

## Import

Import an existing scheduled snapshot by its ID. Get the ID via [List snapshot schedules](https://betterstack.com/docs/cloud/api/scheduled-snapshots/list-scheduled-snapshots/). The [`betterstack_scheduled_snapshot` data source](../data-sources/scheduled_snapshot.md) also finds it by `server_id`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_scheduled_snapshot.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_scheduled_snapshot.example 12345
```
