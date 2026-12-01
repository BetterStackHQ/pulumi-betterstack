---
page_title: "betterstack_incidents_linear_integration Resource - terraform-provider-betterstack"
subcategory: "Incidents"
description: |-
  A Linear integration creates Linear issues for your incidents.
---

# betterstack_incidents_linear_integration (Resource)

A Linear integration creates Linear issues for your incidents.

This resource takes over an object that already exists in Better Stack, named by its `id`, and
applies the arguments you set to it. The resource never creates one.

Destroying this resource only removes it from Terraform state. Nothing changes in Better Stack.

## Example Usage

```terraform
resource "betterstack_incidents_linear_integration" "example" {
  id = "12345"
}
```

## Schema

### Required

- `id` (String) ID of the object in Better Stack this resource takes over. Changing it makes Terraform take over that object instead. The previous one keeps its settings in Better Stack.

### Optional

- `name` (String, Computed) Integration name.
- `linear_team_id` (String, Computed) ID of the Linear team that issues are created in.
- `linear_assignee_id` (String) ID of the Linear user that issues are assigned to. `null` leaves issues unassigned.
- `linear_priority` (String, Computed) Priority of the issues created. Valid values: `no_priority`, `urgent`, `high`, `medium`, `low`.
- `linear_status_id` (String) ID of the Linear status that issues start in. `null` uses the Linear team's default status.
- `linear_project_id` (String) ID of the Linear project that issues are added to. `null` adds them to no project.
- `linear_labels` (Attributes List, Computed) Labels added to the issues created. Send each label as an object with its `id`, as a read returns it. An update replaces the whole list. Only one label from each Linear label group can be set. (see [below for nested schema](#nestedatt--linear_labels))
- `automatic_issue_creation` (Boolean, Computed) Whether to create a Linear issue for every incident automatically.
- `automatic_issue_closure` (Boolean, Computed) Whether to move the issue to `linear_resolved_status_id` when the incident is resolved.
- `linear_resolved_status_id` (String) ID of the Linear status that issues move to when the incident is resolved. Required when `automatic_issue_closure` is `true`.
- `team_id` (String) Team that owns this integration, such as `t123`. Defaults to the provider's `team_id`. Set it when the object is in another team. Changing it replaces the resource, which takes over the object in that team instead.

### Read-Only

- `team_name` (String) Name of the team that owns this integration.

<a id="nestedatt--linear_labels"></a>
### Nested Schema for `linear_labels`

Optional:

- `id` (String) ID of the Linear label.

Read-Only:

- `name` (String) The label's name in Linear when it was set.

## Import

Import an existing Linear integration by its ID.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_incidents_linear_integration.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_incidents_linear_integration.example 12345
```
