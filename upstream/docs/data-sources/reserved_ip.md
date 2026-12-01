---
page_title: "betterstack_reserved_ip Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A public IP address that belongs to a team rather than to a server. You can move it between servers, and it stays when a server is deleted.
---

# betterstack_reserved_ip (Data Source)

A public IP address that belongs to a team rather than to a server. You can move it between servers, and it stays when a server is deleted.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_reserved_ip" "example" {
  id = "12345"
}
```

## Schema

### Required

- `id` (String) The ID of the reserved IP to look up.

### Read-Only

- `id` (String) The reserved IP's ID, a UUID.
- `name` (String) The reserved IP's name, unique in the organization.
- `ip` (String) The IP address.
- `type` (String) Whether it's an IPv4 or an IPv6 address. Valid values: `ipv4`, `ipv6`.
- `gateway` (String) The gateway for the address, for when you configure the server's network yourself.
- `term` (String) The billing term. Defaults to `monthly`. Valid values: `monthly`, `annual`.
- `server_id` (String) The ID of the server the address is assigned to, or `null` when it isn't assigned. Assign and unassign the address to change it.
- `server` (Attributes) The ID, name and status of the server the address is assigned to, or `null` when the address isn't assigned. (see [below for nested schema](#nestedatt--server))
- `ptr_record` (String) The reverse DNS name for the address. When you send a `ptr_record` as you assign the address, that one is used while the address stays assigned.
- `created_at` (String (RFC 3339)) When the reserved IP was created.
- `updated_at` (String (RFC 3339)) When the reserved IP was last updated.
- `team_id` (String) The ID of the team that owns the reserved IP. `betterstack team list` shows it.
- `metadata` (Dynamic) Your own tags, as an object of string keys and values.

<a id="nestedatt--server"></a>
### Nested Schema for `server`

Read-Only:

- `id` (String) The server's ID.
- `name` (String) The server's name.
- `status` (String) The server's status, such as `running`.
