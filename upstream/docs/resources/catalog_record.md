---
page_title: "betterstack_catalog_record Resource - terraform-provider-betterstack"
subcategory: "Incidents"
description: |-
  A catalog record is one entry in a catalog relation, with values for its attributes.
---

# betterstack_catalog_record (Resource)

A catalog record is one entry in a catalog relation, with values for its attributes.

## Example Usage

### Name the team that owns a service

```terraform
resource "betterstack_catalog_relation" "services" {
  name = "Services"
  attributes = [
    { name = "Service", primary = true },
    { name = "Owner" },
  ]
}

resource "betterstack_catalog_record" "checkout" {
  catalog_relation_id = betterstack_catalog_relation.services.id
  attributes = [
    { attribute = { name = "Service" }, values = [{ type = "String", value = "checkout-api" }] },
    { attribute = { name = "Owner" }, values = [{ type = "String", value = "Payments team" }] },
  ]
}
```

### Route a service to its escalation policy

```terraform
data "betterstack_severity" "high" {
  name = "High severity"
}

resource "betterstack_escalation_policy" "payments" {
  name  = "Payments on-call"
  steps = [{ type = "escalation", wait_before = 0, severity_id = data.betterstack_severity.high.id, step_members = [{ type = "current_on_call" }] }]
}

resource "betterstack_catalog_relation" "routing" {
  name = "Service routing"
  attributes = [
    { name = "Service", primary = true },
    { name = "Escalation policy" },
  ]
}

resource "betterstack_catalog_record" "payments" {
  catalog_relation_id = betterstack_catalog_relation.routing.id
  attributes = [
    { attribute = { name = "Service" }, values = [{ type = "String", value = "payments-api" }] },
    { attribute = { name = "Escalation policy" }, values = [{ type = "EscalationPolicy", item_id = betterstack_escalation_policy.payments.id }] },
  ]
}
```

## Schema

### Address

This object lives under a parent collection, so its parent is part of its address.

- `catalog_relation_id` (String, Required) The ID of the parent this catalog relation belongs to. Changing it replaces the resource.

### Required

- `attributes` (Attributes List) The record's values, one entry per attribute that has values. Each entry sets one catalog attribute, by ID or name, to one or more values. Required on create and update, and an update replaces all of them. (see [below for nested schema](#nestedatt--attributes))

### Read-Only

- `id` (String) The ID of this catalog record.

<a id="nestedatt--attributes"></a>
### Nested Schema for `attributes`

Required:

- `attribute` (Attributes) The catalog attribute to set, by ID or name. Responses include both. (see [below for nested schema](#nestedatt--attributes--attribute))
- `values` (Attributes List) Values to set for this attribute. (see [below for nested schema](#nestedatt--attributes--values))

<a id="nestedatt--attributes--attribute"></a>
### Nested Schema for `attributes.attribute`

Optional:

- `id` (String) The catalog attribute's ID.
- `name` (String) The catalog attribute's name.

<a id="nestedatt--attributes--values"></a>
### Nested Schema for `attributes.values`

Optional:

- `type` (String) `String`, or the type of the referenced item, which is one of User, Team, EscalationPolicy, OnCallSchedule, Monitor, SlackIntegration, LinearIntegration, JiraIntegration, MicrosoftTeamsIntegration, ZapierZap, OutgoingWebhook, PagerDutyIntegration or Source. Required, unless you send a text value as `{value}` on its own.
- `value` (String) The text of a String value. Required when `type` is `String`.
- `item_id` (String) ID of the referenced item. For a user it's `u123` or their e-mail. For a team it's `t123`, and for any other item it's the item's own ID. Responses return users and teams in this form. Get a user's ID via [List team members](https://betterstack.com/docs/uptime/api/team-members/list/), and a team's ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/). A reference needs one of `item_id`, `name` or `email`.
- `name` (String) Referenced item's name, or `null` when the item has no name or no longer exists. An item can also be found by its name instead of `item_id`. A monitor, a Slack integration and a Zapier Zap can't be looked up by name.
- `email` (String) Referenced user's e-mail, returned for a User. A user can also be found by e-mail.

-> A value is `{type: "String", value: "..."}` or a reference to an item in the organization. Write a reference as `{type: <ItemType>, item_id: <id>}`, or look the item up with `{type:, name:}` or `{type: "User", email:}`. Responses always return `{type:, item_id:, name:}`, plus `email` for a User. A reference's type is one of `User`, `Team`, `EscalationPolicy`, `OnCallSchedule`, `Monitor`, `SlackIntegration`, `LinearIntegration`, `JiraIntegration`, `MicrosoftTeamsIntegration`, `ZapierZap`, `OutgoingWebhook`, `PagerDutyIntegration` or `Source`. In requests and responses, a user's `item_id` is `u123` or their e-mail, and a team's is `t123`. Get a user's ID via [List team members](https://betterstack.com/docs/uptime/api/team-members/list/), and a team's ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/).

## Import

Import an existing catalog record by its ID as `catalog_relation_id/id`. Get the ID via [List catalog records](https://betterstack.com/docs/uptime/api/list-all-catalog-records/).

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_catalog_record.example
  id = "<catalog_relation_id>/12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_catalog_record.example <catalog_relation_id>/12345
```
