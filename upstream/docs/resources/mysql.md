---
page_title: "betterstack_mysql Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A managed MySQL instance with a primary and up to two read replicas. Replicas copy the primary asynchronously.
---

# betterstack_mysql (Resource)

A managed MySQL instance with a primary and up to two read replicas. Replicas copy the primary asynchronously.

~> Destroying a MySQL instance deletes its data for good, so `deletion_protection` is on by default: Terraform refuses to destroy or replace it until you set `deletion_protection = false` and apply.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_mysql" "example" {
  name    = "web-db"
  type    = "MY1"
  team_id = "t123"
}
```

## Schema

### Required

- `name` (String) The instance's name, at most 255 characters. Must be unique among your organization's MySQL instances that aren't `destroyed` or `failed`.
- `type` (String) The instance's type, such as `MY1`, which sets its size. Get the types via [List MySQL types](https://betterstack.com/docs/cloud/api/mysql-types/list-mysql-types/).

### Optional

- `deletion_protection` (Boolean) Whether destroying or replacing this mysql is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.
- `engine_version` (String, Computed) The MySQL version, as major and minor, such as `9.7`. Get the versions via [List MySQL versions](https://betterstack.com/docs/cloud/api/mysql-versions/list-mysql-versions/). Defaults to the latest version.
- `sql_mode` (String) The SQL modes, separated by commas, such as `STRICT_TRANS_TABLES,NO_ZERO_DATE`. `null` for MySQL's default modes.
- `sql_require_primary_key` (Boolean) Whether new tables must have a primary key. Defaults to `false`.
- `default_time_zone` (String) The default time zone. Accepts `SYSTEM`, `UTC`, an offset from `-13:59` to `+14:00`, or an IANA time zone name such as `Europe/Prague`. Defaults to `UTC`.
- `max_allowed_packet` (Number) The largest packet MySQL accepts, in bytes, from `16777216` to `1073741824`. Defaults to `67108864`.
- `public_access` (Boolean) Whether clients can also connect to the instance from the internet. Connections use TLS. Defaults to `false`.
- `replica_count` (Number) How many read replicas the instance has, from `0` to `2`. Defaults to `0`.
- `network_ids` (Set of String, Computed) The IDs of the private networks attached to every node. Each network must be in the instance's team.
- `firewall_ids` (Set of String, Computed) The ID of the firewall attached to every node. An instance can have at most one firewall.
- `term` (String) The billing term. On update, a new term starts at once, and billing ends the current one. Defaults to `monthly`.
  - `monthly`: Billed each month.
  - `annual`: Paid for a year at a time.
- `team_id` (String, Forces replacement) The ID of the team that owns the instance. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/). Defaults to the provider's `team_id`. Required when the provider has none. Can't be changed after the instance is created.
- `metadata` (Map of String, Computed) Your own tags, as string keys and values. At most 10. On update, the tags you send replace every tag, so an empty object removes them all.

### Read-Only

- `id` (String) The ID of this MySQL instance.
- `id` (String) The instance's ID, a UUID.
- `usable_disk_gb` (Number) The disk space for your data, in GiB.
- `max_connections` (Number) How many clients can connect to the instance at once.
- `engine_patch_version` (String) The exact MySQL version the instance runs, or `null` until we know it.
- `available_engine_versions` (List of String) The versions you can upgrade the instance to. An upgrade can't be undone.
- `status` (String) The instance's status. After you create or restore an instance, get it until its status is `running`.
  - `provisioning`: We're starting the nodes and installing MySQL.
  - `running`: The instance is ready.
  - `degraded`: A node is down, replication is broken or the disk is almost full. `status_message` says which.
  - `rescaling`: We're changing the instance's type.
  - `upgrading`: We're upgrading the instance to a newer MySQL version.
  - `restoring`: We're restoring the instance from a snapshot.
  - `failed`: We couldn't create the instance. `status_message` says why. Create a new one instead.
  - `destroyed`: The instance is deleted.
- `status_message` (String) More about the status, such as what failed or which action didn't finish. `null` when there's nothing to report.
- `read_only` (Boolean) Whether the instance accepts only reads because its disk is almost full.
- `endpoint` (Attributes) Where to connect to the instance's primary. (see [below for nested schema](#nestedatt--endpoint))
- `members` (Attributes List) The instance's nodes, the primary and its replicas. A replica's `replication_lag_seconds` says how many seconds the replica is behind the primary. `replication_lag_seconds` is `null` on the primary. (see [below for nested schema](#nestedatt--members))
- `latest_snapshot_at` (String (RFC 3339)) When the newest available snapshot was taken, or `null` when there's none.
- `created_at` (String (RFC 3339)) When the instance was created.
- `updated_at` (String (RFC 3339)) When the instance was last updated.

<a id="nestedatt--endpoint"></a>
### Nested Schema for `endpoint`

Optional:

- `hostname` (String) The hostname to connect to from your private networks. Resolves to the primary's addresses in your private networks.
- `public_hostname` (String) The hostname to connect to from the internet, or `null` when `public_access` is off. Resolves to the primary's public addresses.
- `port` (Number) The port to connect to, `3306`.
- `private_ips` (Attributes List) The primary's addresses in your private networks. (see [below for nested schema](#nestedatt--endpoint--private_ips))
- `public_ips` (Attributes List) The primary's public addresses, empty when `public_access` is off. (see [below for nested schema](#nestedatt--endpoint--public_ips))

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

- `id` (String)
- `role` (String) Valid values: `primary`, `replica`.
- `status` (String) Valid values: `provisioning`, `syncing`, `running`, `down`.
- `replication_lag_seconds` (Number)
- `disk_used_bytes` (Number)
- `private_ips` (Attributes List) (see [below for nested schema](#nestedatt--members--private_ips))
- `created_at` (String (RFC 3339))

<a id="nestedatt--members--private_ips"></a>
### Nested Schema for `members.private_ips`

Optional:

- `network_id` (String)
- `ip_address` (String)

## Import

Import an existing MySQL instance by its ID. Get the ID from the [`betterstack_mysql` data source](../data-sources/mysql.md), which finds it by `name`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_mysql.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_mysql.example 12345
```
