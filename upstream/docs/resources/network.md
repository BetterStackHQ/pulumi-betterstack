---
page_title: "betterstack_network Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A private network you can attach servers to. Servers on the network get private addresses from its IP range.
---

# betterstack_network (Resource)

A private network you can attach servers to. Servers on the network get private addresses from its IP range.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_network" "example" {
  name             = "internal"
  ip_prefix        = "10.0.0.0"
  ip_prefix_length = 16
  team_id          = "t123"
}
```

## Schema

### Required

- `name` (String) The network's name.
- `ip_prefix` (String, Forces replacement) The IPv4 or IPv6 address the network's range starts at, such as `10.0.0.0`.
- `ip_prefix_length` (Number, Forces replacement) The prefix length of the network's range, such as `24` for an IPv4 range of 256 addresses. Accepts `0` to `128`. Use at most `32` for an IPv4 range.

### Optional

- `team_id` (String, Forces replacement) The ID of the team that owns the network. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/). Defaults to the provider's `team_id`. Required when the provider has none.

### Read-Only

- `id` (String) The ID of this network.
- `id` (String) The network's ID, a UUID.
- `created_at` (String (RFC 3339)) When the network was created.
- `updated_at` (String (RFC 3339)) When the network was last updated.

-> Every network interface on a server, public or private, has an MTU of 1500. Each interface gets the server type's full bandwidth, not a share of it.

## Import

Import an existing network by its ID.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_network.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_network.example 12345
```
