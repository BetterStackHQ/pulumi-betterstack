---
page_title: "betterstack_mysql Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A managed MySQL instance with a primary and up to two read replicas. Replicas copy the primary asynchronously.
---

# betterstack_mysql (Data Source)

A managed MySQL instance with a primary and up to two read replicas. Replicas copy the primary asynchronously.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_mysql" "example" {
  status = "provisioning"
}
```

## Schema

### Lookup

Set `id`, or filter attributes matching exactly one record.

- `id` (String) Look up by id.
- `name` (String) The instance's name, at most 255 characters.
- `status` (String) The instance's state.
  - `provisioning`: We're starting the members and installing MySQL.
  - `running`: The instance is ready.
  - `degraded`: A member is down, replication is broken or the disk is almost full. `status_message` says which.
  - `rescaling`: We're changing the instance's type.
  - `upgrading`: We're upgrading the instance to a newer MySQL version.
  - `restoring`: We're restoring the instance from a snapshot.
  - `failed`: We couldn't create the instance. `status_message` says why. Create a new one instead.
  - `destroyed`: The instance is destroyed.

### Read-Only

- `id` (String) The instance's ID, a UUID.
- `type` (String) The instance's type, such as `MY1`. List the types with `betterstack mysql-type list`.
- `usable_disk_gb` (Number) The disk space for your data, in GiB.
- `max_connections` (Number) The most connections the instance accepts at once.
- `engine_version` (String) The MySQL version, as major and minor, such as `9.7`. List the versions with `betterstack mysql-version list`.
- `engine_patch_version` (String) The exact MySQL release installed, or `null` until it's known.
- `available_engine_versions` (List of String) The versions you can upgrade the instance to. An upgrade can't be undone.
- `status_message` (String) Why the instance is in its current state, such as what failed or which operation didn't finish. Is `null` when there's nothing to report.
- `sql_mode` (String) The SQL modes, separated by commas, such as `STRICT_TRANS_TABLES,NO_ZERO_DATE`. Is `null` for MySQL's default modes.
- `sql_require_primary_key` (Boolean) Whether new tables must have a primary key.
- `default_time_zone` (String) The default time zone. Accepts `SYSTEM`, `UTC`, an offset from `-13:59` to `+14:00`, or an IANA time zone name such as `Europe/Prague`.
- `max_allowed_packet` (Number) The largest packet MySQL accepts, in bytes, from 16777216 to 1073741824.
- `public_access` (Boolean) Whether the instance is also reachable on public IP addresses. Clients must connect with TLS.
- `replica_count` (Number) The number of read replicas, from 0 to 2.
- `read_only` (Boolean) Whether the instance accepts only reads because its disk is almost full.
- `endpoint` (Attributes) Where clients connect to the current primary. (see [below for nested schema](#nestedatt--endpoint))
- `members` (Attributes List) The instance's members, the primary and its replicas. A replica's `replication_lag_seconds` says how far behind the primary it is, and it's `null` on the primary. (see [below for nested schema](#nestedatt--members))
- `network_ids` (Set of String) The IDs of your networks attached to every member.
- `firewall_ids` (Set of String) The ID of the firewall attached to every member. An instance can have one firewall.
- `latest_snapshot_at` (String (RFC 3339)) When the newest available snapshot was taken, or `null` when there's none.
- `term` (String) The billing term. Defaults to `monthly`.
  - `monthly`: Billed every month.
  - `annual`: Paid for a year.
- `created_at` (String (RFC 3339)) When the instance was created.
- `updated_at` (String (RFC 3339)) When the instance was last updated.
- `team_id` (String) The ID of the team that owns the instance. `betterstack team list` shows it.
- `metadata` (Dynamic) Your tags, as an object of string keys and values.
- `deletion_protection` (Boolean) Whether destroying or replacing this mysql is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.

<a id="nestedatt--endpoint"></a>
### Nested Schema for `endpoint`

Read-Only:

- `hostname` (String) The hostname to connect to from your networks. Resolves to the primary's addresses in your networks.
- `public_hostname` (String) The hostname to connect to from the internet, or `null` when `public_access` is off. Resolves to the primary's public addresses.
- `port` (Number) The port to connect to, `3306`.
- `private_ips` (Attributes List) The primary's addresses in your networks. (see [below for nested schema](#nestedatt--endpoint--private_ips))
- `public_ips` (Attributes List) The primary's public addresses, empty when `public_access` is off. (see [below for nested schema](#nestedatt--endpoint--public_ips))

<a id="nestedatt--endpoint--private_ips"></a>
### Nested Schema for `endpoint.private_ips`

Read-Only:

- `network_id` (String) The ID of the network.
- `ip_address` (String) The address in that network.

<a id="nestedatt--endpoint--public_ips"></a>
### Nested Schema for `endpoint.public_ips`

Read-Only:

- `ip` (String) The public address.
- `type` (String) Whether it's an `ipv4` or `ipv6` address.

<a id="nestedatt--members"></a>
### Nested Schema for `members`

Read-Only:

- `id` (String)
- `role` (String) Valid values: `primary`, `replica`.
- `status` (String) Valid values: `provisioning`, `syncing`, `running`, `down`.
- `replication_lag_seconds` (Number)
- `disk_used_bytes` (Number)
- `private_ips` (Attributes List) (see [below for nested schema](#nestedatt--members--private_ips))
- `created_at` (String (RFC 3339))

<a id="nestedatt--members--private_ips"></a>
### Nested Schema for `members.private_ips`

Read-Only:

- `network_id` (String)
- `ip_address` (String)
