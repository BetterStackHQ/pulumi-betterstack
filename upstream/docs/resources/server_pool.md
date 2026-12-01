---
page_title: "betterstack_server_pool Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A server pool keeps warm servers of one type booted and waiting, so you can claim a running server in under a second.
---

# betterstack_server_pool (Resource)

A server pool keeps warm servers of one type booted and waiting, so you can claim a running server in under a second.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_server_pool" "example" {
  team_id     = "t123"
  name        = "web"
  server_type = "AM1"
  image       = "ubuntu-26-04"
  min_size    = 0
  max_size    = 1
}
```

## Schema

At least one of `image` or `snapshot_id` must be configured. The provider validates this condition before creating or updating the resource.

### Required

- `name` (String) The pool's name, unique in the team. Up to 63 lowercase letters, digits and hyphens, starting and ending with a letter or digit. Warm servers are named after the pool, with 6 hex characters added, until a claim renames them.
- `team_id` (String, Forces replacement) The ID of the team that owns the pool and its servers.

### Optional

- `defaults` (Attributes, Computed) What every warm server gets when it boots, such as `ssh_keys`, firewalls, private networks and tags. When a claim adds nothing to these, the server is ready as soon as the claim returns. (see [below for nested schema](#nestedatt--defaults))
- `server_type` (String, Forces replacement) The server type of the warm servers. For a pool that boots from a snapshot, it's the snapshot's type. Can't be changed after the pool is created.
- `snapshot_id` (String, Forces replacement) The ID of the snapshot the warm servers boot from, or `null` for a pool that boots from an image. Can't be changed after the pool is created. At least one of `image` or `snapshot_id` must be configured.
- `image` (String, Forces replacement) The slug of the base image the warm servers boot from, or `null` for a pool that boots from a snapshot. Can't be changed after the pool is created. At least one of `image` or `snapshot_id` must be configured.
- `min_size` (Number) The fewest warm servers the pool aims for, from 0 up to `max_size`. Defaults to `0`.
- `max_size` (Number) The most warm servers the pool aims for. Together, the `max_size` of all the organization's pools can't be more than its `server_pool_size` quota. Defaults to `0`.
- `growth_multiplier` (Number) The factor `target_size` is multiplied by when a claim finds the pool empty, from 1 to 10. `1` turns growing off. Defaults to `2.0`.
- `shrink_multiplier` (Number, Computed) The factor `target_size` is multiplied by each minute while the pool is full and has had no claim for `idle_minutes`. More than 0 and at most 1. `1` turns shrinking off. Defaults to `0.8`.
- `idle_minutes` (Number) Minutes without a claim before the pool shrinks, from 1 to 1440. Defaults to `5`.
- `enabled` (Boolean) Whether the pool keeps warm servers. A disabled pool removes all its warm servers and keeps its settings. A claim on a disabled pool is refused. Defaults to `true`.
- `public_ipv4` (Boolean, Forces replacement) Whether the warm servers get a public IPv4 address. A warm server without one has only IPv6. Can't be changed after the pool is created. Defaults to `true`.

### Read-Only

- `id` (String) The ID of this server pool.
- `id` (String) The pool's ID, a UUID.
- `target_size` (Number) The number of warm servers the pool aims for, from `min_size` to `max_size`. The target changes as claims come in, and is 0 while the pool is disabled.
- `available` (Number) How many warm servers a claim can get now.
- `warming` (Number) How many warm servers are still booting.
- `claims_total` (Number) How many claims the pool has served.
- `created_at` (String (RFC 3339)) When the pool was created.
- `updated_at` (String (RFC 3339)) When the pool was last updated.

<a id="nestedatt--defaults"></a>
### Nested Schema for `defaults`

Optional:

- `ssh_keys` (List of String) The slugs of the SSH keys to add.
- `firewall_ids` (List of String) The IDs of the firewalls to attach.
- `network_ids` (List of String) The IDs of the private networks to join.
- `metadata` (String) Tags as string pairs. Written as JSON, with jsonencode().

-> A warm server shows in the server list with the `status` `pooled` and the pool's ID as `pool_id`, which you can filter by. Only a claim can change a warm server.

-> A claimed server records a `claimed` event, and its audit trail starts there. The pool itself records no events.

## Import

Import an existing server pool by its ID.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_server_pool.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_server_pool.example 12345
```
