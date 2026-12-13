---
page_title: "betterstack_volume Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  An NVMe disk that adds storage to a server. A volume is attached to one server at a time.
---

# betterstack_volume (Data Source)

An NVMe disk that adds storage to a server. A volume is attached to one server at a time.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_volume" "example" {
  name = "pvc-1769fb8d-6be3-4b70-810e-21004154a69b"
}
```

## Schema

### Lookup

Set `id`, or filter attributes matching exactly one record.

- `id` (String) Look up by id.
- `name` (String) The volume's name.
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
- `server_id` (String) The ID of the server the volume is attached to, or `null` when the volume isn't attached.

### Read-Only

- `id` (String) The volume's ID, a UUID.
- `volume_type` (String) The kind of storage, always `nvme`. Valid values: `nvme`.
- `size_gb` (Number) The volume's size in GiB, from 1 to 3072.
- `format` (String) The filesystem we created on the volume, or `null` for a volume without a filesystem. Valid values: `ext4`, `xfs`.
- `auto_mount` (Boolean) Whether the server mounts the volume automatically when it's attached.
- `mount_path` (String) Where the server mounts the volume, under `/mnt`, or `null` when the volume isn't mounted.
- `device_path` (String) The volume's device path on the server, under `/dev/disk/by-id`. Use the device path in `/etc/fstab`, since it doesn't change. `null` while the volume isn't attached.
- `failure_reason` (String) Why the last change to the volume failed, such as an attach, detach or resize. The reason stays after the volume is back to `available` or `attached`.
- `lock` (Attributes) Our lock on the volume, or `null`. A locked volume can't be changed. Every change is refused with the code `locked`. (see [below for nested schema](#nestedatt--lock))
- `created_at` (String (RFC 3339)) When the volume was created.
- `updated_at` (String (RFC 3339)) When the volume was last updated.
- `team_id` (String) The ID of the team that owns the volume. A volume belongs to the team of the server you created it on, even after you attach it to another server.
- `metadata` (Map of String) Your own tags, as string keys and values. At most 10.
- `deletion_protection` (Boolean) Whether destroying or replacing this volume is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.

<a id="nestedatt--lock"></a>
### Nested Schema for `lock`

Read-Only:

- `reason` (String) Why we locked the volume. Valid values: `fraud`, `non_payment`, `abuse`, `legal`, `security`, `maintenance`, `other`.
- `details` (String) More about the lock, or `null`.
- `locked_at` (String (RFC 3339)) When we locked the volume.
