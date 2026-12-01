---
page_title: "betterstack_network Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A private network you can attach servers to. Servers on the network get private addresses from its IP range.
---

# betterstack_network (Data Source)

A private network you can attach servers to. Servers on the network get private addresses from its IP range.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_network" "example" {
  id = "12345"
}
```

## Schema

### Required

- `id` (String) The ID of the network to look up.

### Read-Only

- `id` (String) The network's ID, a UUID.
- `name` (String) The network's name.
- `ip_prefix` (String) The IPv4 or IPv6 address the network's range starts at, such as `10.0.0.0`.
- `ip_prefix_length` (Number) The prefix length of the network's range, such as `24` for an IPv4 range of 256 addresses. Accepts `0` to `128`. Use at most `32` for an IPv4 range.
- `created_at` (String (RFC 3339)) When the network was created.
- `updated_at` (String (RFC 3339)) When the network was last updated.
- `team_id` (String) The ID of the team that owns the network. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/).
