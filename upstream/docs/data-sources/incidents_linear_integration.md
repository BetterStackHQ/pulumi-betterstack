---
page_title: "betterstack_incidents_linear_integration Data Source - terraform-provider-betterstack"
subcategory: "Incidents"
description: |-
  A Linear integration creates Linear issues for your incidents.
---

# betterstack_incidents_linear_integration (Data Source)

A Linear integration creates Linear issues for your incidents.

## Example Usage

```terraform
data "betterstack_incidents_linear_integration" "example" {
  id = "12345"
}
```

## Schema

### Required

- `id` (String) The ID of the Linear integration to look up.

### Optional

- `team_id` (String) Team that owns this integration, such as `t123`. Defaults to the provider's `team_id`. Set it to look the object up in another team.

### Read-Only

- `name` (String) Integration name.
- `linear_team_id` (String) ID of the Linear team that issues are created in.
- `linear_assignee_id` (String) ID of the Linear user that issues are assigned to. `null` leaves issues unassigned.
- `linear_priority` (String) Priority of the issues created. Valid values: `no_priority`, `urgent`, `high`, `medium`, `low`.
- `linear_status_id` (String) ID of the Linear status that issues start in. `null` uses the Linear team's default status.
- `linear_project_id` (String) ID of the Linear project that issues are added to. `null` adds them to no project.
- `linear_labels` (Attributes List) Labels added to the issues created. (see [below for nested schema](#nestedatt--linear_labels))
- `automatic_issue_creation` (Boolean) Whether to create a Linear issue for every incident automatically.
- `automatic_issue_closure` (Boolean) Whether to move the issue to `linear_resolved_status_id` when the incident is resolved.
- `linear_resolved_status_id` (String) ID of the Linear status that issues move to when the incident is resolved.
- `team_name` (String) Name of the team that owns this integration.

<a id="nestedatt--linear_labels"></a>
### Nested Schema for `linear_labels`

Read-Only:

- `id` (String) ID of the Linear label.
- `name` (String) The label's name in Linear when it was set.
