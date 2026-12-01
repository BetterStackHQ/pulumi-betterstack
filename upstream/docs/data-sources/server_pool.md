---
page_title: "betterstack_server_pool Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A server pool keeps spare servers of one type running, so you can claim a running server from the pool in under a second.
---

# betterstack_server_pool (Data Source)

A server pool keeps spare servers of one type running, so you can claim a running server from the pool in under a second.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_server_pool" "example" {
  id = "12345"
}
```

## Schema

### Required

- `id` (String) The ID of the server pool to look up.

### Read-Only

- `id` (String) The pool's ID, a UUID.
- `name` (String) The pool's name. Must be unique in the team, with up to 63 lowercase letters, digits and hyphens, and start and end with a letter or digit. Spare servers are named after the pool, with a hyphen and 6 hex characters added. A server gets its own name when you claim it.
- `server_type` (String) The server type of the spare servers. For a pool that boots from a snapshot, the snapshot's server type.
- `snapshot_id` (String) The ID of the snapshot the spare servers boot from. `null` for a pool that boots from an image.
- `image` (String) The `slug` of the image the spare servers boot from. `null` for a pool that boots from a snapshot.
- `min_size` (Number) The fewest spare servers the pool keeps, from 0 up to `max_size`.
- `max_size` (Number) The most spare servers the pool keeps. The `max_size` of all your organization's pools together can't be more than its `server_pool_size` quota.
- `growth_multiplier` (Number) How much the pool grows when you claim a server from an empty pool. `target_size` is multiplied by this factor, from 1 to 10. `1` turns growing off.
- `shrink_multiplier` (Number) How much the pool shrinks while it's full and nobody has claimed a server for `idle_minutes`. Each minute, `target_size` is multiplied by this factor, which is more than 0 and at most 1. `1` turns shrinking off.
- `idle_minutes` (Number) How many minutes without a claim before the pool shrinks, from 1 to 1440.
- `enabled` (Boolean) Whether the pool keeps spare servers. A disabled pool removes all its spare servers and keeps its settings. Claiming from a disabled pool is refused.
- `public_ipv4` (Boolean) Whether the spare servers get a public IPv4 address. A server without one has only IPv6.
- `defaults` (Attributes) What every spare server gets when it boots, such as `ssh_keys`, firewalls, private networks and tags. When you claim a server and add nothing to these, the server is ready as soon as the request returns. (see [below for nested schema](#nestedatt--defaults))
- `target_size` (Number) The number of spare servers the pool currently aims for, from `min_size` to `max_size`. The target grows and shrinks as servers are claimed, and is 0 while the pool is disabled.
- `available` (Number) How many spare servers are ready to claim right away.
- `warming` (Number) How many spare servers are still booting.
- `claims_total` (Number) How many servers have been claimed from the pool.
- `created_at` (String (RFC 3339)) When the pool was created.
- `updated_at` (String (RFC 3339)) When the pool was last updated.
- `team_id` (String) The ID of the team that owns the pool and its servers.

<a id="nestedatt--defaults"></a>
### Nested Schema for `defaults`

Read-Only:

- `ssh_keys` (List of String) The `slug` of each SSH key to add.
- `firewall_ids` (List of String) The IDs of the firewalls to attach.
- `network_ids` (List of String) The IDs of the private networks to join.
- `metadata` (String) Your own tags, as string keys and values. Written as JSON, with jsonencode().
