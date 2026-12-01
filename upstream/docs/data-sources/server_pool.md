---
page_title: "betterstack_server_pool Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A server pool keeps warm servers of one type booted and waiting, so you can claim a running server in under a second.
---

# betterstack_server_pool (Data Source)

A server pool keeps warm servers of one type booted and waiting, so you can claim a running server in under a second.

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
- `name` (String) The pool's name, unique in the team. Up to 63 lowercase letters, digits and hyphens, starting and ending with a letter or digit. Warm servers are named after the pool, with 6 hex characters added, until a claim renames them.
- `server_type` (String) The server type of the warm servers. For a pool that boots from a snapshot, it's the snapshot's type.
- `snapshot_id` (String) The ID of the snapshot the warm servers boot from, or `null` for a pool that boots from an image.
- `image` (String) The slug of the base image the warm servers boot from, or `null` for a pool that boots from a snapshot.
- `min_size` (Number) The fewest warm servers the pool aims for, from 0 up to `max_size`.
- `max_size` (Number) The most warm servers the pool aims for. Together, the `max_size` of all the organization's pools can't be more than its `server_pool_size` quota.
- `growth_multiplier` (Number) The factor `target_size` is multiplied by when a claim finds the pool empty, from 1 to 10. `1` turns growing off.
- `shrink_multiplier` (Number) The factor `target_size` is multiplied by each minute while the pool is full and has had no claim for `idle_minutes`. More than 0 and at most 1. `1` turns shrinking off.
- `idle_minutes` (Number) Minutes without a claim before the pool shrinks, from 1 to 1440.
- `enabled` (Boolean) Whether the pool keeps warm servers. A disabled pool removes all its warm servers and keeps its settings. A claim on a disabled pool is refused.
- `public_ipv4` (Boolean) Whether the warm servers get a public IPv4 address. A warm server without one has only IPv6.
- `defaults` (Attributes) What every warm server gets when it boots, such as `ssh_keys`, firewalls, private networks and tags. When a claim adds nothing to these, the server is ready as soon as the claim returns. (see [below for nested schema](#nestedatt--defaults))
- `target_size` (Number) The number of warm servers the pool aims for, from `min_size` to `max_size`. The target changes as claims come in, and is 0 while the pool is disabled.
- `available` (Number) How many warm servers a claim can get now.
- `warming` (Number) How many warm servers are still booting.
- `claims_total` (Number) How many claims the pool has served.
- `created_at` (String (RFC 3339)) When the pool was created.
- `updated_at` (String (RFC 3339)) When the pool was last updated.
- `team_id` (String) The ID of the team that owns the pool and its servers.

<a id="nestedatt--defaults"></a>
### Nested Schema for `defaults`

Read-Only:

- `ssh_keys` (List of String) The slugs of the SSH keys to add.
- `firewall_ids` (List of String) The IDs of the firewalls to attach.
- `network_ids` (List of String) The IDs of the private networks to join.
- `metadata` (String) Tags as string pairs. Written as JSON, with jsonencode().
