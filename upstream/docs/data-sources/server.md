---
page_title: "betterstack_server Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A virtual machine, with its size, image, networks, firewall, addresses and status.
---

# betterstack_server (Data Source)

A virtual machine, with its size, image, networks, firewall, addresses and status.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_server" "example" {
  name = "web-1"
}
```

## Schema

### Lookup

Set `id`, or filter attributes matching exactly one record.

- `id` (String) Look up by id.
- `name` (String) The server's name. Must be unique among your organization's servers that aren't `destroyed` or `terminated`.
- `status` (String) The server's current status. After you start, stop or change the server, get it again until the change has finished.
  - `starting`: The server is booting.
  - `running`: The server is running.
  - `stopping`: The server is shutting down.
  - `stopped`: The server is stopped.
  - `pooled`: The server is waiting in a server pool. The server is running and billed, and nobody has claimed it yet.
  - `snapshotting`: We're creating a snapshot of the server.
  - `migrating`: We're moving the server to another host.
  - `rescuing`: The server is in rescue mode.
  - `restoring`: We're restoring the server from a snapshot.
  - `rescaling`: We're changing the server's type.
  - `destroyed`: The server is destroyed.
  - `terminating`: We're ending a spot server.
  - `terminated`: We've ended a spot server.
- `pool_id` (String) The ID of the server pool the server came from. `null` for a server you created directly.

### Read-Only

- `id` (String) The server's ID, a UUID.
- `rescue_state` (String) Whether the rescue system is ready. `null` when the server isn't in rescue mode. After you start rescue mode, get the server again until `rescue_state` is `active` or `null`.
  - `activating`: The server is booting the rescue system. You can sign in when it's up.
  - `active`: The rescue system is up, and you can sign in.
- `server_type` (String) The name of the server type, such as `AM4`. The type sets the server's size. Get the types via [List server types](https://betterstack.com/docs/cloud/api/server-types/list-server-types/).
- `term` (String) The billing term. The server's public IPs and add-ons are billed on the same term.
  - `monthly`: Billed each month.
  - `annual`: Paid for a year at a time.
- `disk_size_gb` (Number) The size of the root disk, in GiB. Can differ from the type's `storage_gb` after a rescale that kept the disk size. A later rescale needs a type with at least this much storage, because disks never shrink.
- `image` (String) The `slug` of the server's image, such as `ubuntu-26-04`. `null` when the image was removed after the server was created. Get the images via [List images](https://betterstack.com/docs/cloud/api/images/list-images/).
- `network_ids` (Set of String) The IDs of the private networks attached to the server.
- `firewall_ids` (Set of String) The firewall attached to the server, as a list with at most one ID.
- `placement_group_id` (String) The ID of the placement group the server is in.
- `claimed_at` (String (RFC 3339)) When the server was claimed from its server pool. `null` for a server that's still in its pool, and for a server you created directly.
- `ssh_keys` (Set of String) The `slug` of each of the server's SSH keys. We add them to the server at its first boot.
- `reserved_ip_ids` (Set of String) The IDs of the reserved IPs the server boots with, instead of new addresses. Each one must belong to the server's team and not be assigned to a server. A reserved address the server boots with stays on it until the server is destroyed. Responses show the addresses in `ip_addresses` instead.
- `public_ipv4` (Boolean) Whether the server gets a public IPv4 address. A server without one has only IPv6 and can't boot with a reserved IPv4 address. Can't be changed after the server is created.
- `ip_addresses` (Attributes List) The server's public addresses. Get the network interface of each via [List server public IPs](https://betterstack.com/docs/cloud/api/server-public-ips/list-server-public-ips/). (see [below for nested schema](#nestedatt--ip_addresses))
- `private_ips` (Attributes List) The server's addresses in private networks. (see [below for nested schema](#nestedatt--private_ips))
- `cloudflare_records` (Attributes List) The Cloudflare DNS records that point to the server. The list holds the A and AAAA records you asked for on create, and the CNAME, A and AAAA records of the server's subdomain in `onbetterstack.com`. (see [below for nested schema](#nestedatt--cloudflare_records))
- `subdomain` (Boolean) Whether the server has a free subdomain in `onbetterstack.com`, made from its name. The subdomain's records are in `cloudflare_records`.
- `user_data` (String, Sensitive) A cloud-init `#cloud-config` document or a script that runs at the first boot, at most 32 KiB. A script starts with `#!`. We don't store it, and no response returns it.
- `ddos_protection` (Boolean) Whether DDoS protection is on.
- `ai_engineer_access` (Boolean) Whether the Better Stack AI Engineer can run commands on the server. The AI Engineer runs commands as the user `betterstack-ai-engineer` without SSH, so the commands also run when a firewall closes port 22.
- `vulnerability_monitoring` (Boolean) Whether we scan the server daily for open ports and vulnerable software versions. Get the latest findings via [Get a server's security scan](https://betterstack.com/docs/cloud/api/servers/security-scan-server/).
- `observability` (Boolean) Whether we installed the Better Stack collector when the server was created.
- `nested_virtualization` (Boolean) Whether nested virtualization is on. A server with nested virtualization can run its own virtual machines.
- `connection_tracking` (Attributes) How many connections the server has, and the most it can have. When the server goes over its `budget`, new connections are dropped. (see [below for nested schema](#nestedatt--connection_tracking))
- `lock` (Attributes) Why and when we locked the server. `null` when the server isn't locked. A locked server keeps running, but its network is cut and you can't change it. (see [below for nested schema](#nestedatt--lock))
- `created_at` (String (RFC 3339)) When the server was created. For a server moved to your team from another team's server pool, when it was moved.
- `updated_at` (String (RFC 3339)) When the server was last updated.
- `team_id` (String) The ID of the team that owns the server. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/).
- `metadata` (Dynamic) Your own tags, as string keys and values. At most 10.
- `deletion_protection` (Boolean) Whether destroying or replacing this server is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.

<a id="nestedatt--ip_addresses"></a>
### Nested Schema for `ip_addresses`

Read-Only:

- `id` (String) The ID of the address on the server.
- `ip` (String) The address.
- `type` (String) Whether it's an `ipv4` or `ipv6` address.
- `reserved_ip` (Boolean) Whether it's a reserved IP.
- `ptr_record` (String) The reverse DNS name. `null` when none is set.

<a id="nestedatt--private_ips"></a>
### Nested Schema for `private_ips`

Read-Only:

- `id` (String) The ID of the address on the server.
- `network_id` (String) The ID of the network.
- `ip` (String) The address in that network.

<a id="nestedatt--cloudflare_records"></a>
### Nested Schema for `cloudflare_records`

Read-Only:

- `id` (String) The record's ID.
- `type` (String) The record type, `A`, `AAAA` or `CNAME`.
- `domain` (String) The Cloudflare zone of the record.
- `a_record` (String) The record's name.
- `proxied` (Boolean) Whether Cloudflare proxies the record.
- `ttl` (Number) The record's TTL in seconds. `1` means automatic.
- `status` (String) Whether we've created the record, `pending`, `created` or `failed`.

<a id="nestedatt--connection_tracking"></a>
### Nested Schema for `connection_tracking`

Read-Only:

- `budget` (Number) The most connections the server can have at once, 60,000 per vCPU of its type.
- `entries` (Number) How many connections the server had at the last count. `null` before the first count.
- `measured_at` (String (RFC 3339)) When we last counted the connections. We count once a minute.
- `over_budget` (Boolean) Whether the server has more connections than its `budget`. New connections are dropped until it's back under the budget.

<a id="nestedatt--lock"></a>
### Nested Schema for `lock`

Read-Only:

- `reason` (String) Why we locked the server. Valid values: `fraud`, `non_payment`, `abuse`, `legal`, `security`, `maintenance`, `other`.
- `details` (String) More about the lock, or `null`.
- `locked_at` (String (RFC 3339)) When we locked the server.
