---
page_title: "betterstack_reserved_ip Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A public IP address that belongs to your team instead of a server. You can move a reserved IP between servers, and you keep it when you delete a server.
---

# betterstack_reserved_ip (Resource)

A public IP address that belongs to your team instead of a server. You can move a reserved IP between servers, and you keep it when you delete a server.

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

### Optional

- `metadata` (Map of String, Computed) Your own tags, as string keys and values. At most 10. An update replaces every tag. Set it to an empty object to remove them all.
- `name` (String) The reserved IP's name, unique in the organization.
- `term` (String) The billing term. A change applies at once, from `monthly` to `annual` or back. Defaults to `monthly`.
  - `monthly`: Billed each month.
  - `annual`: Paid for a year at a time.
- `ptr_record` (String) The reverse DNS name for the address. A `ptr_record` you send when you assign the address replaces this one while the address stays assigned.
- `team_id` (String, Forces replacement) The ID of the team that owns the reserved IP. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/). Defaults to the provider's `team_id`. Required when the provider has none.

### Read-Only

- `id` (String) The ID of this reserved IP.
- `id` (String) The reserved IP's ID, a UUID.
- `ip` (String) The IP address.
- `gateway` (String) The gateway for the address, for when you configure the server's network yourself.
- `server_id` (String) The ID of the server the address is assigned to, or `null` when the address isn't assigned. To change it, use [Assign a reserved IP](https://betterstack.com/docs/cloud/api/reserved-ips/assign-reserved-ip/) and [Unassign a reserved IP](https://betterstack.com/docs/cloud/api/reserved-ips/unassign-reserved-ip/).
- `server` (Attributes) The server the address is assigned to, or `null` when the address isn't assigned. (see [below for nested schema](#nestedatt--server))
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
