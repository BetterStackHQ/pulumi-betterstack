---
page_title: "betterstack_server Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A virtual machine, with its size, image, attachments, addresses and power state.
---

# betterstack_server (Resource)

A virtual machine, with its size, image, attachments, addresses and power state.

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
  name             = "example"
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

- `name` (String) The server's name, unique among the organization's servers that aren't destroyed or terminated.
- `server_type` (String) The name of the server type, such as `AM4`, which sets the server's size. List the types with `betterstack server-type list`.
- `image` (String, Forces replacement) The slug of the server's image, such as `ubuntu-26-04`, or `null` when the image was removed after the server was created. List the images with `betterstack image list`.
- `ssh_keys` (Set of String) The slugs of the server's SSH keys. We install them at the first boot.
- `team_id` (String, Forces replacement) The ID of the team that owns the server. `betterstack team list` shows it.

### Optional

- `deletion_protection` (Boolean) Whether destroying or replacing this server is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.
- `term` (String) The billing term. Defaults to `monthly`. The server's public IPs and add-ons are billed on the same term. A change applies at once, from `monthly` to `annual` or back. Sending the current term changes nothing. Defaults to `monthly`.
  - `monthly`: Billed each month.
  - `annual`: Paid for a year.
- `network_ids` (Set of String, Computed) The IDs of the private networks attached to the server.
- `firewall_ids` (Set of String, Computed) The ID of the firewall attached to the server, at most one. Must belong to the server's team.
- `placement_group_id` (String, Forces replacement) The ID of the placement group the server is in. Can't be changed after the server is created.
- `reserved_ip_ids` (Set of String, Computed) The IDs of the reserved IPs to attach at boot, instead of new addresses. Each reserved address must belong to the server's team and not be assigned. An address attached at boot stays until the server is destroyed. `ip_addresses` lists the addresses, not these IDs. Better Stack never returns it, so Terraform keeps the value you set.
- `public_ipv4` (Boolean, Forces replacement) Whether the server gets a public IPv4 address. A server without a public IPv4 address has only IPv6 and can't have a reserved IPv4 address. Can't be changed after the server is created. Defaults to `true`. Better Stack never returns it, so Terraform keeps the value you set.
- `subdomain` (Boolean) Whether the server has a generic subdomain, a free name in `onbetterstack.com`. The subdomain's records are in `cloudflare_records`. An update adds or removes the subdomain. Defaults to `true`.
- `user_data` (String, Sensitive, Forces replacement) A cloud-init `#cloud-config` document or a script for the first boot, at most 32 KiB. A script's first line starts with `#!`. We don't store it, and no response returns it. Better Stack never returns it, so Terraform keeps the value you set.
- `ddos_protection` (Boolean, Forces replacement) Whether DDoS protection is on. Can't be changed after the server is created. Defaults to `false`.
- `ai_engineer_access` (Boolean, Forces replacement) Whether the Better Stack AI Engineer can SSH into the server. Can't be changed after the server is created. Defaults to `true`.
- `vulnerability_monitoring` (Boolean) Whether we scan the server daily for open ports and vulnerable versions. Get the latest findings with `betterstack server security-scan`. Defaults to `false`.
- `observability` (Boolean, Forces replacement) Whether we installed the Better Stack collector when the server was created. Can't be changed after the server is created. Defaults to `false`.
- `metadata` (Dynamic, Computed) Your own tags, as string keys and values, at most 10. An update replaces all tags, so an empty object removes every tag.

### Read-Only

- `id` (String) The ID of this server.
- `id` (String) The server's ID, a UUID.
- `status` (String) The server's power and lifecycle status. While work is in progress, get the server again until the status settles.
  - `starting`: The server is booting.
  - `running`: The server is running.
  - `stopping`: The server is shutting down.
  - `stopped`: The server is stopped.
  - `pooled`: The server is a warm server in a server pool, booted and billed, and no claim has taken it yet.
  - `snapshotting`: We're creating a snapshot of the server.
  - `migrating`: We're moving the server to another host.
  - `rescuing`: The server is in rescue mode.
  - `restoring`: We're restoring the server from a snapshot.
  - `rescaling`: We're changing the server's type.
  - `destroyed`: The server is destroyed.
  - `terminating`: We're ending a spot server.
  - `terminated`: We've ended a spot server.
- `rescue_state` (String) Whether the rescue system is ready, or `null` when the server isn't in rescue mode. After you start rescue mode, get the server again until it's `active` or `null`.
  - `activating`: The server is booting the rescue system. You can sign in when it's up.
  - `active`: The rescue system is up, and you can sign in.
- `disk_size_gb` (Number) The size of the root disk, in GiB. After a rescale that kept the disk size, the root disk size can differ from the type's `storage_gb`. Disks never shrink, so a later rescale needs a type with at least this much storage.
- `pool_id` (String) The ID of the server pool that booted the server, or `null` for a server you created directly.
- `claimed_at` (String (RFC 3339)) When a claim handed the server over from its pool, or `null` for a warm server that's still in its pool and for a server you created directly.
- `ip_addresses` (Attributes List) The server's public addresses. `betterstack server-public-ip list` also shows the network interface of each. (see [below for nested schema](#nestedatt--ip_addresses))
- `private_ips` (Attributes List) The server's addresses in private networks. (see [below for nested schema](#nestedatt--private_ips))
- `cloudflare_records` (Attributes List) The Cloudflare DNS records that point to the server. The list holds the A and AAAA records requested on create, and the CNAME, A and AAAA records of the generic subdomain in `onbetterstack.com`. (see [below for nested schema](#nestedatt--cloudflare_records))
- `nested_virtualization` (Boolean) Whether the server can run its own virtual machines. Always `false` for a server you create.
- `connection_tracking` (Attributes) How many connections the server has, and the most it can have. When the server goes over its `budget`, new connections are dropped. (see [below for nested schema](#nestedatt--connection_tracking))
- `lock` (Attributes) Our lock on the server, or `null`. A locked server keeps running, but its network is cut and you can't change it. (see [below for nested schema](#nestedatt--lock))
- `created_at` (String (RFC 3339)) When the server was created. For a server claimed from a server pool by another team, the time of the claim.
- `updated_at` (String (RFC 3339)) When the server was last updated.

<a id="nestedatt--ip_addresses"></a>
### Nested Schema for `ip_addresses`

Optional:

- `id` (String) The ID of the address on the server.
- `ip` (String) The address.
- `type` (String) Whether it's an `ipv4` or `ipv6` address.
- `reserved_ip` (Boolean) Whether it's a reserved IP.
- `ptr_record` (String) The reverse DNS name, or `null`.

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

- `budget` (Number) The most connections the server can have at once, 60,000 per vCPU of its type.
- `entries` (Number) How many connections the server had at the last count, or `null` before the first count.
- `measured_at` (String (RFC 3339)) When we last counted the connections. We count once a minute.
- `over_budget` (Boolean) Whether the server has more connections than its `budget`. New connections are dropped until it's back under the budget.

<a id="nestedatt--lock"></a>
### Nested Schema for `lock`

Optional:

- `reason` (String) Why we locked the server. Valid values: `fraud`, `non_payment`, `abuse`, `legal`, `security`, `maintenance`, `other`.
- `details` (String) More about the lock, or `null`.
- `locked_at` (String (RFC 3339)) When we locked the server.

-> A Kubernetes worker node is listed with your servers, but its cluster manages it. You can change only its tags. Change the number of workers through the cluster's node pools.

-> A pooled server is a warm server waiting in a server pool. You get one only by claiming it from its pool. The pool's size settings decide how many warm servers the pool keeps.

-> You can get a locked server, but you can't change it.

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
