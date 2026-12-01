---
page_title: "betterstack_firewall_rule Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A rule that allows traffic through a firewall. A rule matches traffic by direction, protocol, address and port range.
---

# betterstack_firewall_rule (Resource)

A rule that allows traffic through a firewall. A rule matches traffic by direction, protocol, address and port range.

~> Better Stack can't update a firewall rule in place, so changing any argument replaces it.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_firewall" "web" {
  name    = "web"
  team_id = "t123"
}

resource "betterstack_firewall_rule" "ssh" {
  firewall_id  = betterstack_firewall.web.id
  direction    = "inbound"
  protocol     = "tcp"
  ip_addresses = ["0.0.0.0/0", "::/0"]
  port_from    = 22
}

resource "betterstack_firewall_rule" "https" {
  firewall_id  = betterstack_firewall.web.id
  direction    = "inbound"
  protocol     = "tcp"
  ip_addresses = ["0.0.0.0/0", "::/0"]
  port_from    = 443
}
```

## Schema

### Address

This object lives under a parent collection, so its parent is part of its address.

- `firewall_id` (String, Required) The ID of the parent this firewall belongs to. Changing it replaces the resource.

### Required

- `direction` (String, Forces replacement) Which traffic the rule matches.
  - `inbound`: The rule matches traffic that arrives at the server.
  - `outbound`: The rule matches traffic that leaves the server.
- `protocol` (String, Forces replacement) The IP protocol the rule matches. `any` matches every protocol. Valid values: `tcp`, `udp`, `icmp`, `gre`, `esp`, `any`.
- `ip_addresses` (List of String, Forces replacement) The addresses the rule applies to, in CIDR notation, such as `10.0.0.0/8`. Use `0.0.0.0/0` and `::/0` for every address. The list can't be empty.
- `port_from` (Number, Forces replacement) The first port of the range, from `0` to `65535`. Send it for every protocol. A protocol without ports, such as `icmp`, ignores it.

### Optional

- `port_to` (Number, Forces replacement) The last port of the range, from `port_from` to `65535`. Leave it out to match only `port_from`.

### Read-Only

- `id` (String) The ID of this firewall rule.
- `id` (String) The rule's ID, a UUID.

-> To change a rule, add a new rule and remove the old one.

## Import

Import an existing firewall rule by its ID as `firewall_id/id`. Get the ID via [List firewall rules](https://betterstack.com/docs/cloud/api/firewall-rules/list-firewall-rules/).

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_firewall_rule.example
  id = "<firewall_id>/12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_firewall_rule.example <firewall_id>/12345
```
