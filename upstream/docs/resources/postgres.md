---
page_title: "betterstack_postgres Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A managed PostgreSQL instance with up to two read replicas. Clients connect straight to PostgreSQL, or through PgBouncer, which pools connections.
---

# betterstack_postgres (Resource)

A managed PostgreSQL instance with up to two read replicas. Clients connect straight to PostgreSQL, or through PgBouncer, which pools connections.

~> Destroying a PostgreSQL instance deletes its data for good, so `deletion_protection` is on by default: Terraform refuses to destroy or replace it until you set `deletion_protection = false` and apply.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_postgres" "example" {
  name    = "web-pgdb"
  type    = "PG1"
  team_id = "t123"
}
```

## Schema

### Required

- `name` (String) The instance's name, at most 255 characters. Must be unique among your organization's PostgreSQL instances that aren't `destroyed` or `failed`.
- `type` (String) The instance's type, such as `PG1`, which sets its size. Get the types via [List PostgreSQL types](https://betterstack.com/docs/cloud/api/postgres-types/list-postgres-types/).

### Optional

- `deletion_protection` (Boolean) Whether destroying or replacing this postgres is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.
- `engine_version` (String, Computed) The PostgreSQL major version, such as `19`. Get the versions via [List PostgreSQL versions](https://betterstack.com/docs/cloud/api/postgres-versions/list-postgres-versions/). Defaults to the newest version we offer.
- `statement_timeout` (Number) How long a statement can run before PostgreSQL cancels it, in milliseconds, from `0` to `3600000`. Set it to `0` for no limit. Defaults to `0`.
- `idle_in_transaction_session_timeout` (Number) How long a session can stay idle inside a transaction before PostgreSQL ends it, in milliseconds, from `0` to `86400000`. Set it to `0` for no limit. Defaults to `0`.
- `work_mem_mb` (Number) The memory each sort or hash operation can use, in MiB, from `1` to `256`. Defaults to `4`.
- `log_min_duration_statement` (Number) How long a statement must run before PostgreSQL logs it, in milliseconds, from `-1` to `600000`. Set it to `-1` to log none. Defaults to `-1`.
- `public_access` (Boolean) Whether clients can also connect to the instance from the internet. Connections use TLS. Defaults to `false`.
- `replica_count` (Number) How many read replicas the instance has, from `0` to `2`. Defaults to `0`.
- `database` (String, Forces replacement) The name of the instance's first database. Defaults to `defaultdb`. Defaults to `defaultdb`. Better Stack never returns it, so Terraform keeps the value you set.
- `network_ids` (Set of String, Computed) The IDs of the private networks attached to every node. Each network must be in the instance's team.
- `firewall_ids` (Set of String, Computed) The ID of the firewall attached to every node. An instance can have at most one firewall.
- `term` (String) The billing term. On update, a new term starts at once, and billing ends the current one. Defaults to `monthly`.
  - `monthly`: Billed each month.
  - `annual`: Paid for a year at a time.
- `team_id` (String, Forces replacement) The ID of the team that owns the instance. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/). Defaults to the provider's `team_id`. Required when the provider has none. Can't be changed after the instance is created.
- `metadata` (Map of String, Computed) Your own tags, as string keys and values. At most 10. On update, the tags you send replace every tag, so an empty object removes them all.

### Read-Only

- `id` (String) The ID of this PostgreSQL instance.
- `id` (String) The instance's ID, a UUID.
- `usable_storage_gb` (Number) The disk space for your data, in GiB.
- `max_connections` (Number) How many clients can connect straight to PostgreSQL at once, without going through PgBouncer.
- `max_pooled_connections` (Number) How many clients can connect through PgBouncer at once.
- `engine_patch_version` (String) The exact PostgreSQL version the instance runs, such as `19.0`, or `null` until we know it.
- `available_engine_versions` (List of String) The major versions you can upgrade the instance to. An upgrade can't be undone.
- `status` (String) The instance's status. After you create or restore an instance, get it until its status is `running`. A failed or destroyed instance stays that way.
  - `provisioning`: We're setting up the instance.
  - `running`: The instance is ready.
  - `degraded`: A node is down, replication is broken or the disk is nearly full. `status_message` says which.
  - `rescaling`: We're changing the instance's type.
  - `upgrading`: We're upgrading PostgreSQL to a new major version.
  - `restoring`: We're restoring the instance from a snapshot.
  - `failed`: Setting up the instance failed. `status_message` says why.
  - `destroyed`: The instance is deleted.
- `status_message` (String) More about the status, such as why the instance failed or is degraded, that a replica is being rebuilt, or that an action didn't finish.
- `read_only` (Boolean) Whether the instance accepts only reads because its disk is nearly full.
- `endpoint` (Attributes) Where to connect to the instance. Connect straight to PostgreSQL on `port`, or through PgBouncer on `pooled_port`. (see [below for nested schema](#nestedatt--endpoint))
- `members` (Attributes List) The instance's nodes, the primary and its replicas. (see [below for nested schema](#nestedatt--members))
- `databases` (List of String) The names of the instance's databases. Add databases via [Create a PostgreSQL database](https://betterstack.com/docs/cloud/api/postgres-databases/create-postgres-database/).
- `users` (Attributes List) The instance's users. Add users via [Create a PostgreSQL user](https://betterstack.com/docs/cloud/api/postgres-users/create-postgres-user/), and get a user's password via [Get a PostgreSQL user's credentials](https://betterstack.com/docs/cloud/api/postgres-users/credentials-postgres-user/). (see [below for nested schema](#nestedatt--users))
- `latest_snapshot_at` (String (RFC 3339)) When the newest available snapshot was taken.
- `created_at` (String (RFC 3339)) When the instance was created.
- `updated_at` (String (RFC 3339)) When the instance was last updated.

<a id="nestedatt--endpoint"></a>
### Nested Schema for `endpoint`

Optional:

- `hostname` (String) The hostname to connect to from your private networks. Resolves to the primary's addresses in your private networks.
- `public_hostname` (String) The hostname to connect to from the internet, or `null` when `public_access` is off. Resolves to the primary's public addresses.
- `port` (Number) The port for connecting straight to PostgreSQL, `5432`.
- `pooled_port` (Number) The port for connecting through PgBouncer, `6432`.
- `private_ips` (Attributes List) The primary's addresses in your private networks. (see [below for nested schema](#nestedatt--endpoint--private_ips))
- `public_ips` (Attributes List) The primary's public addresses, when `public_access` is on. (see [below for nested schema](#nestedatt--endpoint--public_ips))

<a id="nestedatt--endpoint--private_ips"></a>
### Nested Schema for `endpoint.private_ips`

Optional:

- `network_id` (String) The ID of the private network.
- `ip_address` (String) The address in that network.

<a id="nestedatt--endpoint--public_ips"></a>
### Nested Schema for `endpoint.public_ips`

Optional:

- `ip` (String) The public address.
- `type` (String) Whether it's an `ipv4` or `ipv6` address.

<a id="nestedatt--members"></a>
### Nested Schema for `members`

Optional:

- `id` (String) The node's ID.
- `role` (String) Whether the node is the primary or a replica.
  - `primary`: The node that accepts writes.
  - `replica`: A read-only copy of the primary.
- `status` (String) The node's status. Valid values: `provisioning`, `syncing`, `running`, `down`.
- `replication_lag_seconds` (Number) How far the replica is behind the primary, in seconds, or `null` on the primary.
- `disk_used_bytes` (Number) The disk space the node uses, in bytes.
- `private_ips` (Attributes List) The node's addresses in your private networks. (see [below for nested schema](#nestedatt--members--private_ips))
- `created_at` (String (RFC 3339)) When the node was created.

<a id="nestedatt--members--private_ips"></a>
### Nested Schema for `members.private_ips`

Optional:

- `network_id` (String) The ID of the private network.
- `ip_address` (String) The address in that network.

<a id="nestedatt--users"></a>
### Nested Schema for `users`

Optional:

- `id` (String)
- `username` (String)
- `default_user` (Boolean)
- `privileges` (Map of String) The user's access to each database, as a database name mapped to `none`, `read`, `read_write` or `all`.
- `created_at` (String (RFC 3339))

## Import

Import an existing PostgreSQL instance by its ID. Get the ID from the [`betterstack_postgres` data source](../data-sources/postgres.md), which finds it by `name`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_postgres.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_postgres.example 12345
```
