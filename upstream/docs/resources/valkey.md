---
page_title: "betterstack_valkey Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A managed Valkey instance, with one primary and up to two replicas.
---

# betterstack_valkey (Resource)

A managed Valkey instance, with one primary and up to two replicas.

~> Destroying a Valkey instance deletes its data for good, so `deletion_protection` is on by default: Terraform refuses to destroy or replace it until you set `deletion_protection = false` and apply.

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
```

## Schema

### Required

- `name` (String) The instance's name, up to 255 characters. Must be unique among the organization's live Valkey instances.
- `type` (String) The plan, such as `VK2`.
- `team_id` (String, Forces replacement) The ID of the team that owns the instance. Can't be changed after the instance is created.

### Optional

- `deletion_protection` (Boolean) Whether destroying or replacing this valkey is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.
- `engine_version` (String, Computed) The Valkey version, such as `9.1`.
- `eviction_policy` (String, Computed) What Valkey does when memory is full, as its `maxmemory-policy` setting.
  - `noeviction`: Valkey refuses writes when memory is full.
  - `allkeys-lru`: Valkey evicts the least recently used keys.
  - `allkeys-lfu`: Valkey evicts the least frequently used keys.
  - `allkeys-random`: Valkey evicts random keys.
  - `volatile-lru`: Valkey evicts the least recently used keys that have an expiry.
  - `volatile-lfu`: Valkey evicts the least frequently used keys that have an expiry.
  - `volatile-random`: Valkey evicts random keys that have an expiry.
  - `volatile-ttl`: Valkey evicts the keys with an expiry that expire soonest.
- `persistence` (String, Computed) Whether Valkey keeps the data across restarts. Snapshots work either way.
  - `rdb`: Valkey keeps the data across restarts.
  - `none`: Valkey keeps the data in memory only, as a pure cache.
- `public_access` (Boolean, Computed) Whether the primary accepts connections with TLS on a public IP, on port 6380. The port opens shortly after the change.
- `replica_count` (Number, Computed) How many replicas the instance has besides the primary, from 0 to 2. We add or remove replicas shortly after the change.
- `network_ids` (Set of String, Computed) The IDs of the private networks attached to the instance.
- `firewall_ids` (Set of String, Computed) The IDs of the firewalls attached to the instance. An instance can have one firewall.
- `term` (String) The billing term. Defaults to `monthly`. A change applies at once, from `monthly` to `annual` or back. Billing ends the current term and starts the new one. Defaults to `monthly`.
  - `monthly`: The instance is billed every month.
  - `annual`: The instance is paid for a year.
- `metadata` (Dynamic, Computed) Your own tags as string pairs, at most 10. An update replaces all tags. Set it to an empty object to remove every tag.

### Read-Only

- `id` (String) The ID of this Valkey instance.
- `id` (String) The instance's ID, a UUID.
- `usable_memory_gb` (Number) Memory for your data on each member, in GiB.
- `max_connections` (Number) The most client connections the plan accepts.
- `available_engine_versions` (List of String) The versions you can upgrade the instance to now.
- `status` (String) The instance's state. A new instance is ready once it's `running`. A `running` instance can still be adding a replica or opening its public TLS endpoint.
  - `provisioning`: We're creating the instance.
  - `running`: The instance is ready.
  - `degraded`: A member doesn't respond. `status_message` says which.
  - `rescaling`: We're changing the plan.
  - `upgrading`: We're upgrading the Valkey version.
  - `restoring`: We're restoring a snapshot onto the instance.
  - `failed`: The instance couldn't be created and stays in this state.
  - `destroyed`: The instance is deleted.
- `status_message` (String) What needs attention now, such as a member that doesn't respond or a rescale or upgrade that didn't complete. Is `null` when all is well.
- `endpoint` (Attributes) Where to connect to the current primary. (see [below for nested schema](#nestedatt--endpoint))
- `members` (Attributes List) The instance's primary and replicas, with their addresses in your private networks. (see [below for nested schema](#nestedatt--members))
- `latest_snapshot_at` (String (RFC 3339)) When the newest available snapshot was created.
- `created_at` (String (RFC 3339)) When the instance was created.
- `updated_at` (String (RFC 3339)) When the instance was last changed.

<a id="nestedatt--endpoint"></a>
### Nested Schema for `endpoint`

Optional:

- `hostname` (String) The hostname to connect to from your private networks. Always points at the current primary's addresses in those networks.
- `public_hostname` (String) The hostname to connect to from the internet, on the public TLS endpoint, or `null` when `public_access` is off. Always points at the current primary's public IP addresses.
- `port` (Number) The port without TLS on private networks, `6379`.
- `tls_port` (Number) The public TLS port, `6380`, or `null` when `public_access` is off.
- `private_ips` (Attributes List) The primary's addresses in the attached private networks. (see [below for nested schema](#nestedatt--endpoint--private_ips))
- `public_ips` (Attributes List) The primary's public IP addresses, empty when `public_access` is off. (see [below for nested schema](#nestedatt--endpoint--public_ips))

<a id="nestedatt--endpoint--private_ips"></a>
### Nested Schema for `endpoint.private_ips`

Optional:

- `network_id` (String) The ID of the private network.
- `ip_address` (String) The primary's IP address in that network.

<a id="nestedatt--endpoint--public_ips"></a>
### Nested Schema for `endpoint.public_ips`

Optional:

- `ip` (String) The public IP address.
- `type` (String) The address type, `ipv4` or `ipv6`.

<a id="nestedatt--members"></a>
### Nested Schema for `members`

Optional:

- `id` (String) The member's ID.
- `role` (String) The member's role.
  - `primary`: The member accepts writes.
  - `replica`: The member copies the primary and serves reads.
- `status` (String) The member's state. Send traffic to a member only while it's `running`.
  - `provisioning`: We're creating the member.
  - `syncing`: The replica is copying the primary's data.
  - `running`: The member serves traffic.
  - `down`: The member doesn't respond.
- `replication_lag_bytes` (Number) How far the replica is behind the primary, in bytes, or `null` for the primary.
- `private_ips` (Attributes List) The member's addresses in the attached private networks. (see [below for nested schema](#nestedatt--members--private_ips))
- `created_at` (String (RFC 3339)) When the member was created.

<a id="nestedatt--members--private_ips"></a>
### Nested Schema for `members.private_ips`

Optional:

- `network_id` (String) The ID of the private network.
- `ip_address` (String) The member's IP address in that network.

## Import

Import an existing Valkey instance by its ID. Get the ID from the [`betterstack_valkey` data source](../data-sources/valkey.md), which finds it by `name`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_valkey.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_valkey.example 12345
```
