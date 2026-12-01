---
page_title: "betterstack_firewall Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A named set of inbound and outbound rules that you can attach to servers. A firewall blocks all traffic that no rule allows.
---

# betterstack_firewall (Data Source)

A named set of inbound and outbound rules that you can attach to servers. A firewall blocks all traffic that no rule allows.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_firewall" "example" {
  id = "12345"
}
```

## Schema

### Required

- `id` (String) The ID of the firewall to look up.

### Read-Only

- `id` (String) The firewall's ID, a UUID.
- `name` (String) The firewall's name, unique in your organization.
- `rules` (Attributes List) The firewall's rules. Add a rule via [Create a firewall rule](https://betterstack.com/docs/cloud/api/firewall-rules/create-firewall-rule/) and remove one via [Remove a firewall rule](https://betterstack.com/docs/cloud/api/firewall-rules/delete-firewall-rule/). (see [below for nested schema](#nestedatt--rules))
- `created_at` (String (RFC 3339)) When the firewall was created.
- `updated_at` (String (RFC 3339)) When the firewall was last updated.
- `team_id` (String) The ID of the team that owns the firewall. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/).

<a id="nestedatt--rules"></a>
### Nested Schema for `rules`

Read-Only:

- `id` (String) The rule's ID, a UUID.
- `direction` (String) Which traffic the rule matches, `inbound` or `outbound`.
- `protocol` (String) The IP protocol the rule matches. `any` matches every protocol.
- `ip_addresses` (List of String) The addresses the rule applies to, in CIDR notation.
- `port_from` (Number) The first port of the range.
- `port_to` (Number) The last port of the range, or `null` when the rule matches only `port_from`.
