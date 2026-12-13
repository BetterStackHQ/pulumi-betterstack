---
page_title: "betterstack_reserved_ip Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A public IP address that belongs to your team instead of a server. You can move a reserved IP between servers, and you keep it when you delete a server.
---

# betterstack_reserved_ip (Data Source)

A public IP address that belongs to your team instead of a server. You can move a reserved IP between servers, and you keep it when you delete a server.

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
- `term` (String) The billing term.
  - `monthly`: Billed each month.
  - `annual`: Paid for a year at a time.
- `server_id` (String) The ID of the server the address is assigned to, or `null` when the address isn't assigned. To change it, use [Assign a reserved IP](https://betterstack.com/docs/cloud/api/reserved-ips/assign-reserved-ip/) and [Unassign a reserved IP](https://betterstack.com/docs/cloud/api/reserved-ips/unassign-reserved-ip/).
- `server` (Attributes) The server the address is assigned to, or `null` when the address isn't assigned. (see [below for nested schema](#nestedatt--server))
- `ptr_record` (String) The reverse DNS name for the address. A `ptr_record` you send when you assign the address replaces this one while the address stays assigned.
- `created_at` (String (RFC 3339)) When the reserved IP was created.
- `updated_at` (String (RFC 3339)) When the reserved IP was last updated.
- `team_id` (String) The ID of the team that owns the reserved IP. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/).
- `metadata` (Map of String) Your own tags, as string keys and values. At most 10.

<a id="nestedatt--server"></a>
### Nested Schema for `server`

Read-Only:

- `id` (String) The server's ID.
- `name` (String) The server's name.
- `status` (String) The server's status, such as `running`.
