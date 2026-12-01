---
page_title: "betterstack_firewall_rule Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A rule in a firewall, with a direction, a protocol, the addresses it applies to and a port range.
---

# betterstack_firewall_rule (Data Source)

A rule in a firewall, with a direction, a protocol, the addresses it applies to and a port range.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_firewall_rule" "example" {
  firewall_id = "12345"
  id          = "12345"
}
```

## Schema

### Address

- `firewall_id` (String, Required) The ID of the parent this firewall belongs to. Changing it replaces the resource.

### Required

- `id` (String) The ID of the firewall rule to look up.

### Read-Only

- `id` (String) The rule's ID, a UUID.
- `direction` (String) Which traffic the rule matches.
  - `inbound`: The rule matches traffic that arrives at the server.
  - `outbound`: The rule matches traffic that leaves the server.
- `protocol` (String) The IP protocol the rule matches. `any` matches every protocol. Valid values: `tcp`, `udp`, `icmp`, `gre`, `esp`, `any`.
- `ip_addresses` (List of String) The addresses the rule applies to, in CIDR notation, such as `10.0.0.0/8`. Use `0.0.0.0/0` and `::/0` for every address. The list can't be empty.
- `port_from` (Number) The first port of the range, from `0` to `65535`. Every rule needs it. A protocol without ports, such as `icmp`, ignores it.
- `port_to` (Number) The last port of the range, from `port_from` to `65535`.
