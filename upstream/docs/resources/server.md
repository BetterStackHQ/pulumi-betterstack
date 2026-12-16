---
page_title: "betterstack_server Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A virtual machine, with its size, image, networks, firewall, addresses and status.
---

# betterstack_server (Resource)

A virtual machine, with its size, image, networks, firewall, addresses and status.

~> Destroying a server deletes its data for good, so `deletion_protection` is on by default: Terraform refuses to destroy or replace it until you set `deletion_protection = false` and apply.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_ssh_key" "example" {
  slug       = "my-laptop"
  public_key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIEF0uIiLF54lpavoiG7O95cChLJ80vbi0Nh08Kf3+G/a me@example.com"
  team_id    = "t123"
}

resource "betterstack_network" "example" {
  name             = "internal"
  ip_prefix        = "10.0.0.0"
  ip_prefix_length = 16
  team_id          = "t123"
}

resource "betterstack_server" "example" {
  team_id     = "t123"
  name        = "web-1"
  server_type = "AM1"
  image       = "ubuntu-26-04"
  ssh_keys    = [betterstack_ssh_key.example.slug]
  network_ids = [betterstack_network.example.id]
}
```

## Schema

### Required

- `name` (String) The server's name. Must be unique among your organization's servers that aren't `destroyed` or `terminated`.
- `server_type` (String) The name of the server type, such as `AM4`. The type sets the server's size. Get the types via [List server types](https://betterstack.com/docs/cloud/api/server-types/list-server-types/).
- `image` (String, Forces replacement) The `slug` of the server's image, such as `ubuntu-26-04`. `null` when the image was removed after the server was created. Get the images via [List images](https://betterstack.com/docs/cloud/api/images/list-images/).
- `ssh_keys` (Set of String) The `slug` of each of the server's SSH keys. We add them to the server at its first boot.

### Optional

- `deletion_protection` (Boolean) Whether destroying or replacing this server is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.
- `term` (String) The billing term. The server's public IPs and add-ons are billed on the same term. A change applies at once, from `monthly` to `annual` or back. Defaults to `monthly`.
  - `monthly`: Billed each month.
  - `annual`: Paid for a year at a time.
- `network_ids` (Set of String, Computed) The IDs of the private networks attached to the server.
- `firewall_ids` (Set of String, Computed) The firewall attached to the server, as a list with at most one ID. Must belong to the server's team.
- `placement_group_id` (String, Forces replacement) The ID of the placement group the server is in. Can't be changed after the server is created.
- `reserved_ip_ids` (Set of String, Computed) The IDs of the reserved IPs the server boots with, instead of new addresses. Each one must belong to the server's team and not be assigned to a server. A reserved address the server boots with stays on it until the server is destroyed. Responses show the addresses in `ip_addresses` instead. Better Stack never returns it, so Terraform keeps the value you set.
- `public_ipv4` (Boolean, Forces replacement) Whether the server gets a public IPv4 address. A server without one has only IPv6 and can't boot with a reserved IPv4 address. Can't be changed after the server is created. Defaults to `true`. Better Stack never returns it, so Terraform keeps the value you set.
- `subdomain` (Boolean) Whether the server has a free subdomain in `onbetterstack.com`, made from its name. The subdomain's records are in `cloudflare_records`. Cloudflare connects to the server over HTTP on port 80, so redirecting this name to HTTPS on the server causes a redirect loop. An update adds or removes the subdomain. Defaults to `true`.
- `user_data` (String, Sensitive, Forces replacement) A cloud-init `#cloud-config` document or a script that runs at the first boot, at most 32 KiB. A script starts with `#!`. We don't store it, and no response returns it. Better Stack never returns it, so Terraform keeps the value you set.
- `ddos_protection` (Boolean, Forces replacement) Whether DDoS protection is on. Can't be changed after the server is created. Defaults to `false`.
- `ai_engineer_access` (Boolean) Whether the Better Stack AI Engineer can run commands on the server. The AI Engineer runs commands as the user `betterstack-ai-engineer` without SSH, so the commands also run when a firewall closes port 22. Defaults to `true`.
- `vulnerability_monitoring` (Boolean) Whether we scan the server daily for open ports and vulnerable software versions. Get the latest findings via [Get a server's security scan](https://betterstack.com/docs/cloud/api/servers/security-scan-server/). Defaults to `false`.
- `observability` (Boolean, Forces replacement) Whether we installed the Better Stack collector when the server was created. Can't be changed after the server is created. Defaults to `false`.
- `nested_virtualization` (Boolean, Forces replacement) Whether nested virtualization is on. A server with nested virtualization can run its own virtual machines. Can't be changed after the server is created. Defaults to `false`.
- `team_id` (String, Forces replacement) The ID of the team that owns the server. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/). Defaults to the provider's `team_id`. Required when the provider has none.
- `metadata` (Map of String, Computed) Your own tags, as string keys and values. At most 10. An update replaces every tag. Set it to an empty object to remove them all.

### Read-Only

- `id` (String) The ID of this server.
- `id` (String) The server's ID, a UUID.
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
- `rescue_state` (String) Whether the rescue system is ready. `null` when the server isn't in rescue mode. After you start rescue mode, get the server again until `rescue_state` is `active` or `null`.
  - `activating`: The server is booting the rescue system. You can sign in when it's up.
  - `active`: The rescue system is up, and you can sign in.
- `disk_size_gb` (Number) The size of the root disk, in GiB. Can differ from the type's `storage_gb` after a rescale that kept the disk size. A later rescale needs a type with at least this much storage, because disks never shrink.
- `pool_id` (String) The ID of the server pool the server came from. `null` for a server you created directly.
- `claimed_at` (String (RFC 3339)) When the server was claimed from its server pool. `null` for a server that's still in its pool, and for a server you created directly.
- `ip_addresses` (Attributes List) The server's public addresses. Get the network interface of each via [List server public IPs](https://betterstack.com/docs/cloud/api/server-public-ips/list-server-public-ips/). (see [below for nested schema](#nestedatt--ip_addresses))
- `private_ips` (Attributes List) The server's addresses in private networks. (see [below for nested schema](#nestedatt--private_ips))
- `cloudflare_records` (Attributes List) The Cloudflare DNS records that point to the server. The list holds the A and AAAA records you asked for on create, and the CNAME, A and AAAA records of the server's subdomain in `onbetterstack.com`. (see [below for nested schema](#nestedatt--cloudflare_records))
- `connection_tracking` (Attributes) How many connections the server has, and the most it can have. When the server goes over its `budget`, new connections are dropped. (see [below for nested schema](#nestedatt--connection_tracking))
- `lock` (Attributes) Why and when we locked the server. `null` when the server isn't locked. A locked server keeps running, but its network is cut and you can't change it. (see [below for nested schema](#nestedatt--lock))
- `created_at` (String (RFC 3339)) When the server was created.
- `updated_at` (String (RFC 3339)) When the server was last updated.

<a id="nestedatt--ip_addresses"></a>
### Nested Schema for `ip_addresses`

Optional:

- `id` (String) The ID of the address on the server.
- `ip` (String) The address.
- `type` (String) Whether it's an `ipv4` or `ipv6` address.
- `reserved_ip` (Boolean) Whether it's a reserved IP.
- `ptr_record` (String) The reverse DNS name. `null` when none is set.

<a id="nestedatt--private_ips"></a>
### Nested Schema for `private_ips`

Optional:

- `id` (String) The ID of the address on the server.
- `network_id` (String) The ID of the network.
- `ip` (String) The address in that network.

<a id="nestedatt--cloudflare_records"></a>
### Nested Schema for `cloudflare_records`

Optional:

- `id` (String) The record's ID.
- `type` (String) The record type, `A`, `AAAA` or `CNAME`.
- `domain` (String) The Cloudflare zone of the record.
- `a_record` (String) The record's name.
- `proxied` (Boolean) Whether Cloudflare proxies the record.
- `ttl` (Number) The record's TTL in seconds. `1` means automatic.
- `status` (String) Whether we've created the record, `pending`, `created` or `failed`.

<a id="nestedatt--connection_tracking"></a>
### Nested Schema for `connection_tracking`

Optional:

- `budget` (Number) The most connections the server can have at once.
- `entries` (Number) How many connections the server had at the last count. `null` before the first count.
- `measured_at` (String (RFC 3339)) When we last counted the connections.
- `over_budget` (Boolean) Whether the server has more connections than its `budget`. New connections are dropped until it's back under the budget.

<a id="nestedatt--lock"></a>
### Nested Schema for `lock`

Optional:

- `reason` (String) Why we locked the server. Valid values: `fraud`, `non_payment`, `abuse`, `legal`, `security`, `maintenance`, `other`.
- `details` (String) More about the lock, or `null`.
- `locked_at` (String (RFC 3339)) When we locked the server.

-> A Kubernetes worker is listed with your servers, but its cluster manages it. You can change only its tags. Change the number of workers via [Update a Kubernetes node pool](https://betterstack.com/docs/cloud/api/kubernetes-node-pools/update-kubernetes-node-pool/).

-> A server with the status `pooled` is a spare server waiting in a server pool. The only change you can make to it is to claim it via [Claim a server from a pool](https://betterstack.com/docs/cloud/api/server-pools/claim-server-pool/).

## Import

Import an existing server by its ID. Get the ID from the [`betterstack_server` data source](../data-sources/server.md), which finds it by `name` or `pool_id`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_server.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_server.example 12345
```
