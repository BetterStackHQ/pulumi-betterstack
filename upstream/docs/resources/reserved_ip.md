---
page_title: "betterstack_reserved_ip Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A public IP address that belongs to a team rather than to a server. You can move it between servers, and it stays when a server is deleted.
---

# betterstack_reserved_ip (Resource)

A public IP address that belongs to a team rather than to a server. You can move it between servers, and it stays when a server is deleted.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_reserved_ip" "example" {
  type    = "ipv4"
  team_id = "t123"
}
```

## Schema

### Required

- `type` (String, Forces replacement) Whether it's an IPv4 or an IPv6 address. Can't be changed after the reserved IP is created. Valid values: `ipv4`, `ipv6`.
- `team_id` (String, Forces replacement) The ID of the team that owns the reserved IP. `betterstack team list` shows it.

### Optional

- `metadata` (Dynamic, Computed) Your own tags, as an object of string keys and values. An update replaces all tags, so an empty object removes them.
- `name` (String) The reserved IP's name, unique in the organization.
- `term` (String) The billing term. Defaults to `monthly`. A change applies at once, from `monthly` to `annual` or back. Valid values: `monthly`, `annual`. Defaults to `monthly`.
- `ptr_record` (String) The reverse DNS name for the address. When you send a `ptr_record` as you assign the address, that one is used while the address stays assigned.

### Read-Only

- `id` (String) The ID of this reserved IP.
- `id` (String) The reserved IP's ID, a UUID.
- `ip` (String) The IP address.
- `gateway` (String) The gateway for the address, for when you configure the server's network yourself.
- `server_id` (String) The ID of the server the address is assigned to, or `null` when it isn't assigned. Assign and unassign the address to change it.
- `server` (Attributes) The ID, name and status of the server the address is assigned to, or `null` when the address isn't assigned. (see [below for nested schema](#nestedatt--server))
- `created_at` (String (RFC 3339)) When the reserved IP was created.
- `updated_at` (String (RFC 3339)) When the reserved IP was last updated.

<a id="nestedatt--server"></a>
### Nested Schema for `server`

Optional:

- `id` (String) The server's ID.
- `name` (String) The server's name.
- `status` (String) The server's status, such as `running`.

## Import

Import an existing reserved IP by its ID.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_reserved_ip.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_reserved_ip.example 12345
```
