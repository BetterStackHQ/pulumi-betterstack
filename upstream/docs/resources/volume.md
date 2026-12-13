---
page_title: "betterstack_volume Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  An NVMe disk that adds storage to a server. A volume is attached to one server at a time.
---

# betterstack_volume (Resource)

An NVMe disk that adds storage to a server. A volume is attached to one server at a time.

~> Destroying a volume deletes its data for good, so `deletion_protection` is on by default: Terraform refuses to destroy or replace it until you set `deletion_protection = false` and apply.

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
```

## Schema

### Required

- `name` (String) The volume's name. Must be unique among the organization's volumes. A deleted volume's name can be used again.
- `size_gb` (Number) The volume's size in GiB, from 1 to 3072. Can't be made smaller.
- `server_id` (String) The ID of the server the volume is attached to, or `null` when the volume isn't attached. The server must be running or stopped.

### Optional

- `deletion_protection` (Boolean) Whether destroying or replacing this volume is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.
- `volume_type` (String, Forces replacement) The kind of storage, always `nvme`. Valid values: `nvme`. Defaults to `nvme`.
- `format` (String, Forces replacement) The filesystem we created on the volume, or `null` for a volume without a filesystem. Valid values: `ext4`, `xfs`.
- `auto_mount` (Boolean, Forces replacement) Whether the server mounts the volume automatically when it's attached. Needs a `format`. Defaults to `false`.
- `team_id` (String, Forces replacement) The ID of the team that owns the volume. A volume belongs to the team of the server you created it on, even after you attach it to another server. Defaults to that team. Must be the team of the server you create the volume on. Keep it unchanged when you attach the volume to a server in another team.
- `metadata` (Map of String, Computed) Your own tags, as string keys and values. At most 10. An update replaces every tag. Set it to an empty object to remove them all.

### Read-Only

- `id` (String) The ID of this volume.
- `id` (String) The volume's ID, a UUID.
- `status` (String) The volume's state. While a change to the volume is in progress, other changes to it are refused.
  - `creating`: We're creating the volume.
  - `attaching`: We're attaching the volume to a server.
  - `attached`: The volume is attached to a server.
  - `detaching`: We're detaching the volume.
  - `available`: The volume isn't attached to a server. A new volume that ends up `available` couldn't be attached, and `failure_reason` says why.
  - `moving`: We're copying the volume to the host of the server you're attaching it to.
  - `resizing`: We're growing the volume.
  - `snapshotting`: We're creating a snapshot of the volume.
  - `deleting`: We're deleting the volume.
  - `failed`: We couldn't create the volume. A failed volume stays in this state.
  - `destroyed`: The volume is deleted.
- `mount_path` (String) Where the server mounts the volume, under `/mnt`, or `null` when the volume isn't mounted.
- `device_path` (String) The volume's device path on the server, under `/dev/disk/by-id`. Use the device path in `/etc/fstab`, since it doesn't change. `null` while the volume isn't attached.
- `failure_reason` (String) Why the last change to the volume failed, such as an attach, detach or resize. The reason stays after the volume is back to `available` or `attached`.
- `lock` (Attributes) Our lock on the volume, or `null`. A locked volume can't be changed. Every change is refused with the code `locked`. (see [below for nested schema](#nestedatt--lock))
- `created_at` (String (RFC 3339)) When the volume was created.
- `updated_at` (String (RFC 3339)) When the volume was last updated.

<a id="nestedatt--lock"></a>
### Nested Schema for `lock`

Optional:

- `reason` (String) Why we locked the volume. Valid values: `fraud`, `non_payment`, `abuse`, `legal`, `security`, `maintenance`, `other`.
- `details` (String) More about the lock, or `null`.
- `locked_at` (String (RFC 3339)) When we locked the volume.

-> A volume is stored on one host. Attaching the volume to a server on another host moves the volume there first.

## Import

Import an existing volume by its ID. Get the ID from the [`betterstack_volume` data source](../data-sources/volume.md), which finds it by `name` or `server_id`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_volume.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_volume.example 12345
```
