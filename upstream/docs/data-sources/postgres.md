---
page_title: "betterstack_postgres Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A managed PostgreSQL instance, with PgBouncer for connection pooling and up to two read replicas.
---

# betterstack_postgres (Data Source)

A managed PostgreSQL instance, with PgBouncer for connection pooling and up to two read replicas.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_postgres" "example" {
  status = "provisioning"
}
```

## Schema

### Lookup

Set `id`, or filter attributes matching exactly one record.

- `id` (String) Look up by id.
- `name` (String) The instance's name, at most 255 characters.
- `status` (String) The instance's status. After you create or restore an instance, get it until its `status` is `running`. A failed or destroyed instance stays that way.
  - `provisioning`: We're setting up the instance.
  - `running`: The instance is ready.
  - `degraded`: A member is down, replication is broken or the disk is nearly full. `status_message` says which.
  - `rescaling`: We're changing the instance's type.
  - `upgrading`: We're upgrading PostgreSQL to a new major version.
  - `restoring`: We're restoring the instance from a snapshot.
  - `failed`: Setting up the instance failed. `status_message` says why.
  - `destroyed`: The instance is destroyed.

### Read-Only

- `id` (String) The instance's ID, a UUID.
- `type` (String) The PostgreSQL type, which sets the instance's size. List the types with `betterstack postgres-type list`.
- `usable_storage_gb` (Number) The disk space for your data, in GiB.
- `max_connections` (Number) The most direct connections to PostgreSQL at once.
- `max_pooled_connections` (Number) The most client connections to PgBouncer at once.
- `engine_version` (String) The PostgreSQL major version, such as `19`. List the versions with `betterstack postgres-version list`.
- `engine_patch_version` (String) The exact PostgreSQL version the instance runs, such as `19.0`, or `null` until we know it.
- `available_engine_versions` (List of String) The major versions you can upgrade the instance to. An upgrade can't be undone.
- `status_message` (String) More about the status, such as why the instance failed or is degraded, a replica being rebuilt or an action that didn't finish.
- `statement_timeout` (Number) How long a statement can run before PostgreSQL cancels it, in milliseconds, from 0 to 3600000. Set it to `0` for no limit.
- `idle_in_transaction_session_timeout` (Number) How long a session can stay idle inside a transaction before PostgreSQL ends it, in milliseconds, from 0 to 86400000. Set it to `0` for no limit.
- `work_mem_mb` (Number) The memory each sort or hash operation can use, in MiB, from 1 to 256.
- `log_min_duration_statement` (Number) How long a statement must run before we log it, in milliseconds, from -1 to 600000. Set it to `-1` to log none.
- `public_access` (Boolean) Whether the direct and pooled endpoints are also reachable from the internet. Connections use TLS.
- `replica_count` (Number) How many read replicas the instance has, from 0 to 2.
- `read_only` (Boolean) Whether we've made PostgreSQL read-only because its disk is nearly full.
- `database` (String) The name of the first database we create. Defaults to `defaultdb`. The database then appears in `databases`.
- `endpoint` (Attributes) Where to connect to the instance. Connect directly on `port`, or through PgBouncer on `pooled_port`. (see [below for nested schema](#nestedatt--endpoint))
- `members` (Attributes List) The primary and the replicas that run the instance. (see [below for nested schema](#nestedatt--members))
- `databases` (List of String) The names of the instance's databases, sorted. Add and remove them with `betterstack postgres-database`.
- `users` (Attributes List) The instance's SQL users. Add and remove users and get their passwords with `betterstack postgres-user`. (see [below for nested schema](#nestedatt--users))
- `network_ids` (Set of String) The IDs of your networks attached to every member.
- `firewall_ids` (Set of String) The ID of the firewall attached to every member, at most one.
- `latest_snapshot_at` (String (RFC 3339)) When the newest available snapshot was taken.
- `term` (String) The billing term. Defaults to `monthly`.
  - `monthly`: The instance is billed each month.
  - `annual`: The instance is paid for a year at a time.
- `created_at` (String (RFC 3339)) When the instance was created.
- `updated_at` (String (RFC 3339)) When the instance was last updated.
- `team_id` (String) The ID of the team that owns the instance. `betterstack team list` shows it.
- `metadata` (Dynamic) Your own tags, as string keys and values.
- `deletion_protection` (Boolean) Whether destroying or replacing this postgres is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.

<a id="nestedatt--endpoint"></a>
### Nested Schema for `endpoint`

Read-Only:

- `hostname` (String) The hostname to connect to from your networks, which resolves to the primary's addresses in your networks.
- `public_hostname` (String) The hostname to connect to from the internet, which resolves to the primary's public addresses. `public_hostname` is `null` when `public_access` is off.
- `port` (Number) The port for direct connections, `5432`.
- `pooled_port` (Number) The port for connections through PgBouncer, `6432`.
- `private_ips` (Attributes List) The primary's addresses in your networks. (see [below for nested schema](#nestedatt--endpoint--private_ips))
- `public_ips` (Attributes List) The public addresses, when `public_access` is on. (see [below for nested schema](#nestedatt--endpoint--public_ips))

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

- `id` (String) The member's ID.
- `role` (String) Whether the member is the primary or a replica.
  - `primary`: The member that accepts writes.
  - `replica`: A read-only copy that follows the primary.
- `status` (String) The member's status. Valid values: `provisioning`, `syncing`, `running`, `down`.
- `replication_lag_seconds` (Number) How far the replica is behind the primary, in seconds, or `null` on the primary.
- `disk_used_bytes` (Number) The disk space the member uses, in bytes.
- `private_ips` (Attributes List) The member's addresses in your networks. (see [below for nested schema](#nestedatt--members--private_ips))
- `created_at` (String (RFC 3339)) When the member was created.

<a id="nestedatt--members--private_ips"></a>
### Nested Schema for `members.private_ips`

Read-Only:

- `network_id` (String) The ID of the network.
- `ip_address` (String) The address in that network.

<a id="nestedatt--users"></a>
### Nested Schema for `users`

Read-Only:

- `id` (String)
- `username` (String)
- `default_user` (Boolean)
- `privileges` (Map of String)
- `created_at` (String (RFC 3339))
