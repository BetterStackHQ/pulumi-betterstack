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
  name    = "web-cache"
  type    = "VK1"
  team_id = "t123"
}
```

## Schema

### Required

- `name` (String) The instance's name, at most 255 characters. Must be unique among your organization's Valkey instances that aren't `destroyed` or `failed`.
- `type` (String) The instance's type, such as `VK2`. Get the types via [List Valkey types](https://betterstack.com/docs/cloud/api/valkey-types/list-valkey-types/).

### Optional

- `deletion_protection` (Boolean) Whether destroying or replacing this valkey is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.
- `engine_version` (String, Computed) The Valkey version, such as `9.1`. Get the versions via [List Valkey versions](https://betterstack.com/docs/cloud/api/valkey-versions/list-valkey-versions/).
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
- `public_access` (Boolean, Computed) Whether the primary accepts connections with TLS on a public IP, on port 6380. The port opens shortly after the response.
- `replica_count` (Number, Computed) How many replicas the instance has besides the primary, from `0` to `2`. We add or remove replicas shortly after the response.
- `network_ids` (Set of String, Computed) The IDs of the private networks attached to the instance.
- `firewall_ids` (Set of String, Computed) The ID of the firewall attached to the instance. An instance can have at most one firewall.
- `term` (String) The billing term. On update, a new term starts at once, and billing ends the current one. Defaults to `monthly`.
  - `monthly`: Billed each month.
  - `annual`: Paid for a year at a time.
- `team_id` (String, Forces replacement) The ID of the team that owns the instance. Defaults to the provider's `team_id`. Required when the provider has none. Can't be changed after the instance is created.
- `metadata` (Map of String, Computed) Your own tags, as string keys and values. At most 10. On update, the tags you send replace every tag, so an empty object removes them all.

### Read-Only

- `id` (String) The ID of this Valkey instance.
- `id` (String) The instance's ID, a UUID.
- `usable_memory_gb` (Number) Memory for your data on each node, in GiB.
- `max_connections` (Number) The most client connections the type accepts.
- `available_engine_versions` (List of String) The versions you can upgrade the instance to now.
- `status` (String) The instance's state. A new instance is ready once it's `running`. A `running` instance can still be adding a replica or opening its public TLS endpoint.
  - `provisioning`: We're creating the instance.
  - `running`: The instance is ready.
  - `degraded`: A node doesn't respond. `status_message` says which.
  - `rescaling`: We're changing the type. When the change doesn't complete, `status_message` says so, and so do the instance's events.
  - `upgrading`: We're upgrading the Valkey version. The upgrade is done when the instance is `running` on the new `engine_version`. When the instance is `running` on the old version, the upgrade failed.
  - `restoring`: We're restoring a snapshot onto the instance. The restore is done when the instance is `running`.
  - `failed`: The instance couldn't be created. A failed instance stays in this state.
  - `destroyed`: The instance is deleted.
- `status_message` (String) What needs attention now, such as a node that doesn't respond or a rescale or upgrade that didn't complete. `null` when nothing needs attention.
- `endpoint` (Attributes) Where to connect to the current primary. (see [below for nested schema](#nestedatt--endpoint))
- `members` (Attributes List) The instance's primary and replicas, with their addresses in your private networks. (see [below for nested schema](#nestedatt--members))
- `latest_snapshot_at` (String (RFC 3339)) When the newest available snapshot was created, or `null` when the instance has no snapshot.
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

- `id` (String) The node's ID.
- `role` (String) The node's role.
  - `primary`: The node accepts writes.
  - `replica`: The node copies the primary and serves reads.
- `status` (String) The node's state. Send traffic to a node only while it's `running`.
  - `provisioning`: We're creating the node.
  - `syncing`: The replica is copying the primary's data.
  - `running`: The node serves traffic.
  - `down`: The node doesn't respond.
- `replication_lag_bytes` (Number) How far the replica is behind the primary, in bytes, or `null` for the primary.
- `private_ips` (Attributes List) The node's addresses in the attached private networks. (see [below for nested schema](#nestedatt--members--private_ips))
- `created_at` (String (RFC 3339)) When the node was created.

<a id="nestedatt--members--private_ips"></a>
### Nested Schema for `members.private_ips`

Optional:

- `network_id` (String) The ID of the private network.
- `ip_address` (String) The node's IP address in that network.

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
