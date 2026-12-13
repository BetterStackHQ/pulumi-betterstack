---
page_title: "betterstack_clickhouse Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A managed ClickHouse instance, an analytical database for large amounts of data.
---

# betterstack_clickhouse (Resource)

A managed ClickHouse instance, an analytical database for large amounts of data.

~> Destroying a ClickHouse instance deletes its data for good, so `deletion_protection` is on by default: Terraform refuses to destroy or replace it until you set `deletion_protection = false` and apply.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_clickhouse" "example" {
  name    = "web-analytics"
  type    = "CH1"
  team_id = "t123"
}
```

## Schema

### Required

- `name` (String) The instance's name, at most 255 characters. Must be unique among your organization's ClickHouse instances that aren't `destroyed` or `failed`.
- `type` (String) The instance's type, such as `CH2`. Get the types via [List ClickHouse types](https://betterstack.com/docs/cloud/api/clickhouse-types/list-clickhouse-types/).

### Optional

- `deletion_protection` (Boolean) Whether destroying or replacing this clickhouse is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.
- `engine_version` (String, Computed) The ClickHouse LTS version, such as `26.8`. Get the versions via [List ClickHouse versions](https://betterstack.com/docs/cloud/api/clickhouse-versions/list-clickhouse-versions/). Defaults to the latest version.
- `timezone` (String) The default time zone for date and time functions, `UTC` or an IANA name such as `Europe/Prague`. A change applies to connections opened after it. Defaults to `UTC`.
- `public_access` (Boolean) Whether the instance accepts connections on a public IP. The TLS ports `9440` and `8443` are public. The ports without TLS stay on private networks. Defaults to `false`.
- `network_ids` (Set of String, Computed) The IDs of the private networks attached to the instance. Each network must be in the instance's team.
- `firewall_ids` (Set of String, Computed) The ID of the firewall attached to the instance. An instance can have at most one firewall.
- `term` (String) The billing term. On update, a new term starts at once, and billing ends the current one. Defaults to `monthly`.
  - `monthly`: Billed each month.
  - `annual`: Paid for a year at a time.
- `team_id` (String, Forces replacement) The ID of the team that owns the instance. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/). Defaults to the provider's `team_id`. Required when the provider has none. Can't be changed after the instance is created.
- `metadata` (Map of String, Computed) Your own tags, as string keys and values. At most 10. On update, the tags you send replace every tag, so an empty object removes them all.

### Read-Only

- `id` (String) The ID of this ClickHouse instance.
- `id` (String) The instance's ID, a UUID.
- `usable_disk_gb` (Number) Storage for your data, in GiB.
- `max_concurrent_queries` (Number) The most queries the type runs at the same time. A query over this limit fails at once.
- `engine_patch_version` (String) The exact ClickHouse version the instance runs, or `null` until the instance's first upgrade.
- `available_engine_versions` (List of String) The versions you can upgrade the instance to now. The next LTS version shows up here once we offer it.
- `status` (String) The instance's state.
  - `provisioning`: We're creating the instance.
  - `running`: The instance is ready.
  - `degraded`: The instance works, but needs attention. `status_message` says why.
  - `rescaling`: We're changing the type. When the change doesn't complete, the instance returns to `running` with a `status_message`.
  - `upgrading`: We're upgrading the ClickHouse version. The upgrade is done when the instance is `running` on the new `engine_version`. When the instance is `running` on the old version with a `status_message`, the upgrade failed.
  - `restoring`: We're restoring a snapshot onto the instance.
  - `failed`: The instance couldn't be created or recovered. A failed instance stays in this state.
  - `destroyed`: The instance is deleted.
- `status_message` (String) Why the instance failed or is degraded, or why an operation didn't complete.
- `endpoint` (Attributes) Where to connect to the instance. (see [below for nested schema](#nestedatt--endpoint))
- `members` (Attributes List) The node that runs the instance. An instance has one. (see [below for nested schema](#nestedatt--members))
- `latest_snapshot_at` (String (RFC 3339)) When the newest available snapshot was created, or `null` when the instance has no snapshot.
- `created_at` (String (RFC 3339)) When the instance was created.
- `updated_at` (String (RFC 3339)) When the instance was last updated.

<a id="nestedatt--endpoint"></a>
### Nested Schema for `endpoint`

Optional:

- `hostname` (String) The hostname to connect to from your private networks. The hostname resolves to the instance's addresses in those networks.
- `public_hostname` (String) The hostname to connect to from the internet, or `null` when `public_access` is `false`. The hostname resolves to the instance's public IP addresses.
- `ports` (Attributes) The ports the instance listens on. (see [below for nested schema](#nestedatt--endpoint--ports))
- `private_ips` (Attributes List) The instance's addresses in the private networks attached to it. (see [below for nested schema](#nestedatt--endpoint--private_ips))
- `public_ips` (Attributes List) The instance's public IP addresses. Empty when `public_access` is `false`. (see [below for nested schema](#nestedatt--endpoint--public_ips))

<a id="nestedatt--endpoint--ports"></a>
### Nested Schema for `endpoint.ports`

Optional:

- `native` (Number) The native protocol port, `9000`.
- `native_tls` (Number) The native protocol port with TLS, `9440`.
- `http` (Number) The HTTP port, `8123`.
- `https` (Number) The HTTPS port, `8443`.

<a id="nestedatt--endpoint--private_ips"></a>
### Nested Schema for `endpoint.private_ips`

Optional:

- `network_id` (String) The ID of the private network.
- `ip_address` (String) The instance's IP address in that network.

<a id="nestedatt--endpoint--public_ips"></a>
### Nested Schema for `endpoint.public_ips`

Optional:

- `ip` (String) The public IP address.
- `type` (String) The address type, `ipv4` or `ipv6`.

<a id="nestedatt--members"></a>
### Nested Schema for `members`

Optional:

- `id` (String) The node's ID.
- `role` (String) The node's role, always `primary`. Valid values: `primary`.
- `status` (String) The node's state.
  - `provisioning`: We're creating the node.
  - `running`: The node is up.
  - `down`: The node doesn't respond.
- `disk_used_bytes` (Number) The disk space the node uses, in bytes.
- `private_ips` (Attributes List) The node's addresses in the attached private networks. (see [below for nested schema](#nestedatt--members--private_ips))
- `created_at` (String (RFC 3339)) When the node was created.

<a id="nestedatt--members--private_ips"></a>
### Nested Schema for `members.private_ips`

Optional:

- `network_id` (String) The ID of the private network.
- `ip_address` (String) The node's IP address in that network.

-> An instance runs on one node, with no replicas and no failover. Snapshots are how you recover lost data. You create databases and users with SQL, as the `admin` user.

## Import

Import an existing ClickHouse instance by its ID. Get the ID from the [`betterstack_clickhouse` data source](../data-sources/clickhouse.md), which finds it by `name`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_clickhouse.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_clickhouse.example 12345
```
