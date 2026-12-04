---
page_title: "betterstack_quota Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  The organization's resource limits in this zone.
---

# betterstack_quota (Data Source)

The organization's resource limits in this zone.

-> The API describes no create/delete for this object, so the data source is its only Terraform surface.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_quota" "example" {
}
```

## Schema

The data source accepts no arguments.

### Read-Only

- `id` (String) Always `quota`, since there is one.
- `firewalls` (Attributes) How many firewalls the organization can have. (see [below for nested schema](#nestedatt--firewalls))
- `firewall_rules` (Attributes) How many rules one firewall can have. `used` is `null` for a limit on each firewall. (see [below for nested schema](#nestedatt--firewall_rules))
- `reserved_ipv4_addresses` (Attributes) How many reserved IPv4 addresses the organization can have. (see [below for nested schema](#nestedatt--reserved_ipv4_addresses))
- `reserved_ipv6_addresses` (Attributes) How many reserved IPv6 addresses the organization can have. (see [below for nested schema](#nestedatt--reserved_ipv6_addresses))
- `public_ipv4_addresses` (Attributes) How many public IPv4 addresses the organization can hold in the zone, reserved ones included. (see [below for nested schema](#nestedatt--public_ipv4_addresses))
- `public_ipv6_addresses` (Attributes) How many public IPv6 addresses the organization can hold in the zone, reserved ones included. (see [below for nested schema](#nestedatt--public_ipv6_addresses))
- `private_ips_per_server_per_network` (Attributes) How many private addresses one server can hold in one network. `used` is `null` for a limit on each server and network. (see [below for nested schema](#nestedatt--private_ips_per_server_per_network))
- `regular_vcpus` (Attributes) The total vCPUs of your servers on the regular tier. (see [below for nested schema](#nestedatt--regular_vcpus))
- `spot_vcpus` (Attributes) The total vCPUs of your servers on the spot tier. (see [below for nested schema](#nestedatt--spot_vcpus))
- `dedicated_vcpus` (Attributes) The total vCPUs of your servers on the dedicated tier. (see [below for nested schema](#nestedatt--dedicated_vcpus))
- `ram_gb` (Attributes) The total memory of all your servers on every tier, in GiB. (see [below for nested schema](#nestedatt--ram_gb))
- `spot_servers` (Attributes) How many spot servers the organization can have. (see [below for nested schema](#nestedatt--spot_servers))
- `regular_servers` (Attributes) How many regular servers the organization can have. (see [below for nested schema](#nestedatt--regular_servers))
- `dedicated_servers` (Attributes) How many dedicated servers the organization can have. (see [below for nested schema](#nestedatt--dedicated_servers))
- `servers_per_minute` (Attributes) How many servers the organization can create in 60 seconds. `used` is `null` for a rate. (see [below for nested schema](#nestedatt--servers_per_minute))
- `snapshots_per_minute` (Attributes) How many snapshots the organization can start in 60 seconds. `used` is `null` for a rate. A request over the limit is refused with the code `rate_limited`. (see [below for nested schema](#nestedatt--snapshots_per_minute))
- `volume_snapshots_per_minute` (Attributes) How many snapshots of volumes the organization can start in 60 seconds. `used` is `null` for a rate. A request over the limit is refused with the code `rate_limited`. (see [below for nested schema](#nestedatt--volume_snapshots_per_minute))
- `rescales_per_minute` (Attributes) How many server rescales the organization can start in 60 seconds. `used` is `null` for a rate. A request over the limit is refused with the code `rate_limited`. (see [below for nested schema](#nestedatt--rescales_per_minute))
- `api_requests_per_minute` (Attributes) How many API requests the organization can send in one minute, all teams together. `used` is `null` for a rate. A request over the limit is refused with the code `rate_limited`. (see [below for nested schema](#nestedatt--api_requests_per_minute))
- `placement_group_count` (Attributes) How many placement groups the organization can have. (see [below for nested schema](#nestedatt--placement_group_count))
- `placement_group_servers` (Attributes) How many servers one placement group can hold. `used` is `null` for a limit on each group. (see [below for nested schema](#nestedatt--placement_group_servers))
- `volumes` (Attributes) How many volumes the organization can have. (see [below for nested schema](#nestedatt--volumes))
- `volume_storage_gb` (Attributes) The total size of the organization's volumes in GiB. (see [below for nested schema](#nestedatt--volume_storage_gb))
- `volume_snapshots` (Attributes) How many volume snapshots the organization can have. (see [below for nested schema](#nestedatt--volume_snapshots))
- `snapshots` (Attributes) How many server snapshots and managed service backups the organization can have. (see [below for nested schema](#nestedatt--snapshots))
- `snapshot_storage_gb` (Attributes) The total size of server snapshots and managed backups, in whole GiB, rounded down. (see [below for nested schema](#nestedatt--snapshot_storage_gb))
- `volume_snapshot_storage_gb` (Attributes) The total size of every volume snapshot, in whole GiB, rounded down. (see [below for nested schema](#nestedatt--volume_snapshot_storage_gb))
- `scheduled_snapshots` (Attributes) How many snapshot schedules of servers, managed databases and Kubernetes clusters the organization can have. (see [below for nested schema](#nestedatt--scheduled_snapshots))
- `scheduled_volume_snapshots` (Attributes) How many snapshot schedules of volumes the organization can have. (see [below for nested schema](#nestedatt--scheduled_volume_snapshots))
- `ssh_keys` (Attributes) How many SSH keys the organization can have. SSH keys are shared across zones, so the count is the same in each zone. (see [below for nested schema](#nestedatt--ssh_keys))
- `webhooks` (Attributes) How many webhooks the organization can have, paused ones included. (see [below for nested schema](#nestedatt--webhooks))
- `otlps` (Attributes) How many OTLP exports the organization can have, paused ones included. (see [below for nested schema](#nestedatt--otlps))
- `networks` (Attributes) How many private networks the organization can have. (see [below for nested schema](#nestedatt--networks))
- `cloudflare_records` (Attributes) How many Cloudflare DNS records one server can have. `used` is `null` for a limit on each server. (see [below for nested schema](#nestedatt--cloudflare_records))
- `load_balancers` (Attributes) How many managed load balancers the organization can have. (see [below for nested schema](#nestedatt--load_balancers))
- `valkeys` (Attributes) How many managed Valkey instances the organization can have. (see [below for nested schema](#nestedatt--valkeys))
- `mysqls` (Attributes) How many managed MySQL instances the organization can have. (see [below for nested schema](#nestedatt--mysqls))
- `postgres_instances` (Attributes) How many managed PostgreSQL instances the organization can have. (see [below for nested schema](#nestedatt--postgres_instances))
- `clickhouses` (Attributes) How many managed ClickHouse instances the organization can have. (see [below for nested schema](#nestedatt--clickhouses))
- `kafkas` (Attributes) How many managed Kafka clusters the organization can have. (see [below for nested schema](#nestedatt--kafkas))
- `object_proxies` (Attributes) How many object caches the organization can have. (see [below for nested schema](#nestedatt--object_proxies))
- `certificates` (Attributes) How many uploaded and managed TLS certificates the organization can have. Certificates are shared across zones, so the count is the same in each zone. (see [below for nested schema](#nestedatt--certificates))
- `kubernetes_control_planes` (Attributes) How many Kubernetes control planes the organization can have. (see [below for nested schema](#nestedatt--kubernetes_control_planes))
- `server_pool_size` (Attributes) The total maximum size of all server pools. (see [below for nested schema](#nestedatt--server_pool_size))
- `console_sessions` (Attributes) How many console sessions can be open at the same time. (see [below for nested schema](#nestedatt--console_sessions))
- `nested_virtualization` (Attributes) Whether the organization can create servers with nested virtualization, which lets a server run its own virtual machines. A `limit` of `1` means it can, and `0` means it can't. `used` is `null` for a setting that's on or off. (see [below for nested schema](#nestedatt--nested_virtualization))

<a id="nestedatt--firewalls"></a>
### Nested Schema for `firewalls`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--firewall_rules"></a>
### Nested Schema for `firewall_rules`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--reserved_ipv4_addresses"></a>
### Nested Schema for `reserved_ipv4_addresses`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--reserved_ipv6_addresses"></a>
### Nested Schema for `reserved_ipv6_addresses`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--public_ipv4_addresses"></a>
### Nested Schema for `public_ipv4_addresses`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--public_ipv6_addresses"></a>
### Nested Schema for `public_ipv6_addresses`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--private_ips_per_server_per_network"></a>
### Nested Schema for `private_ips_per_server_per_network`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--regular_vcpus"></a>
### Nested Schema for `regular_vcpus`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--spot_vcpus"></a>
### Nested Schema for `spot_vcpus`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--dedicated_vcpus"></a>
### Nested Schema for `dedicated_vcpus`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--ram_gb"></a>
### Nested Schema for `ram_gb`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--spot_servers"></a>
### Nested Schema for `spot_servers`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--regular_servers"></a>
### Nested Schema for `regular_servers`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--dedicated_servers"></a>
### Nested Schema for `dedicated_servers`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--servers_per_minute"></a>
### Nested Schema for `servers_per_minute`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--snapshots_per_minute"></a>
### Nested Schema for `snapshots_per_minute`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--volume_snapshots_per_minute"></a>
### Nested Schema for `volume_snapshots_per_minute`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--rescales_per_minute"></a>
### Nested Schema for `rescales_per_minute`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--api_requests_per_minute"></a>
### Nested Schema for `api_requests_per_minute`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--placement_group_count"></a>
### Nested Schema for `placement_group_count`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--placement_group_servers"></a>
### Nested Schema for `placement_group_servers`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--volumes"></a>
### Nested Schema for `volumes`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--volume_storage_gb"></a>
### Nested Schema for `volume_storage_gb`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--volume_snapshots"></a>
### Nested Schema for `volume_snapshots`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--snapshots"></a>
### Nested Schema for `snapshots`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--snapshot_storage_gb"></a>
### Nested Schema for `snapshot_storage_gb`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--volume_snapshot_storage_gb"></a>
### Nested Schema for `volume_snapshot_storage_gb`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--scheduled_snapshots"></a>
### Nested Schema for `scheduled_snapshots`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--scheduled_volume_snapshots"></a>
### Nested Schema for `scheduled_volume_snapshots`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--ssh_keys"></a>
### Nested Schema for `ssh_keys`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--webhooks"></a>
### Nested Schema for `webhooks`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--otlps"></a>
### Nested Schema for `otlps`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--networks"></a>
### Nested Schema for `networks`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--cloudflare_records"></a>
### Nested Schema for `cloudflare_records`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--load_balancers"></a>
### Nested Schema for `load_balancers`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--valkeys"></a>
### Nested Schema for `valkeys`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--mysqls"></a>
### Nested Schema for `mysqls`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--postgres_instances"></a>
### Nested Schema for `postgres_instances`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--clickhouses"></a>
### Nested Schema for `clickhouses`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--kafkas"></a>
### Nested Schema for `kafkas`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--object_proxies"></a>
### Nested Schema for `object_proxies`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--certificates"></a>
### Nested Schema for `certificates`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--kubernetes_control_planes"></a>
### Nested Schema for `kubernetes_control_planes`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--server_pool_size"></a>
### Nested Schema for `server_pool_size`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--console_sessions"></a>
### Nested Schema for `console_sessions`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.

<a id="nestedatt--nested_virtualization"></a>
### Nested Schema for `nested_virtualization`

Read-Only:

- `used` (Number) How much of the limit the organization uses in this zone, or `null` for a limit with no total, such as a rate.
- `limit` (Number) The limit that applies to the organization.
- `default` (Number) The default limit for an organization.
