---
page_title: "betterstack_server_pool Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A server pool keeps spare servers of one type running, so you can claim a running server from the pool in under a second.
---

# betterstack_server_pool (Resource)

A server pool keeps spare servers of one type running, so you can claim a running server from the pool in under a second.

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

- `name` (String) The pool's name. Must be unique in the team, with up to 63 lowercase letters, digits and hyphens, and start and end with a letter or digit. Spare servers are named after the pool, with a hyphen and 6 hex characters added. A server gets its own name when you claim it.
- `team_id` (String, Forces replacement) The ID of the team that owns the pool and its servers.

### Optional

- `defaults` (Attributes, Computed) What every spare server gets when it boots, such as `ssh_keys`, firewalls, private networks and tags. When you claim a server and add nothing to these, the server is ready as soon as the request returns. (see [below for nested schema](#nestedatt--defaults))
- `server_type` (String, Forces replacement) The server type of the spare servers. For a pool that boots from a snapshot, the snapshot's server type. Can't be changed after the pool is created.
- `snapshot_id` (String, Forces replacement) The ID of the snapshot the spare servers boot from. `null` for a pool that boots from an image. Can't be changed after the pool is created. At least one of `image` or `snapshot_id` must be configured.
- `image` (String, Forces replacement) The `slug` of the image the spare servers boot from. `null` for a pool that boots from a snapshot. Can't be changed after the pool is created. At least one of `image` or `snapshot_id` must be configured.
- `min_size` (Number) The fewest spare servers the pool keeps, from 0 up to `max_size`. Defaults to `0`.
- `max_size` (Number) The most spare servers the pool keeps. The `max_size` of all your organization's pools together can't be more than its `server_pool_size` quota. Defaults to `0`.
- `growth_multiplier` (Number) How much the pool grows when you claim a server from an empty pool. `target_size` is multiplied by this factor, from 1 to 10. `1` turns growing off. Defaults to `2.0`.
- `shrink_multiplier` (Number, Computed) How much the pool shrinks while it's full and nobody has claimed a server for `idle_minutes`. Each minute, `target_size` is multiplied by this factor, which is more than 0 and at most 1. `1` turns shrinking off. Defaults to `0.8`.
- `idle_minutes` (Number) How many minutes without a claim before the pool shrinks, from 1 to 1440. Defaults to `5`.
- `enabled` (Boolean) Whether the pool keeps spare servers. A disabled pool removes all its spare servers and keeps its settings. Claiming from a disabled pool is refused. Defaults to `true`.
- `public_ipv4` (Boolean, Forces replacement) Whether the spare servers get a public IPv4 address. A server without one has only IPv6. Can't be changed after the pool is created. Defaults to `true`.

### Read-Only

- `id` (String) The ID of this server pool.
- `id` (String) The pool's ID, a UUID.
- `target_size` (Number) The number of spare servers the pool currently aims for, from `min_size` to `max_size`. The target grows and shrinks as servers are claimed, and is 0 while the pool is disabled.
- `available` (Number) How many spare servers are ready to claim right away.
- `warming` (Number) How many spare servers are still booting.
- `claims_total` (Number) How many servers have been claimed from the pool.
- `created_at` (String (RFC 3339)) When the pool was created.
- `updated_at` (String (RFC 3339)) When the pool was last updated.

<a id="nestedatt--defaults"></a>
### Nested Schema for `defaults`

Optional:

- `ssh_keys` (List of String) The `slug` of each SSH key to add.
- `firewall_ids` (List of String) The IDs of the firewalls to attach.
- `network_ids` (List of String) The IDs of the private networks to join.
- `metadata` (String) Your own tags, as string keys and values. Written as JSON, with jsonencode().

-> A spare server shows in [List servers](https://betterstack.com/docs/cloud/api/servers/list-servers/) with the `status` `pooled` and the pool's ID in `pool_id`. Filter by `pool_id` to list a pool's servers. The only change you can make to a spare server is claiming it.

-> A pool keeps `target_size` spare servers, from `min_size` to `max_size`. The target grows when you claim a server from an empty pool, and shrinks while nobody claims one.

-> A claimed server's events start with a `claimed` event.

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
