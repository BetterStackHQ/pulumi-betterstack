---
page_title: "betterstack_on_call_schedule Resource - terraform-provider-betterstack"
subcategory: "Incidents"
description: |-
  An on-call schedule says who on your team is on call and when. A schedule has a rotation that puts people on call in turns, and overrides that put someone else on call for a while.
---

# betterstack_on_call_schedule (Resource)

An on-call schedule says who on your team is on call and when. A schedule has a rotation that puts people on call in turns, and overrides that put someone else on call for a while.

## Example Usage

### Tag who is on call with a new Slack user group

```terraform
resource "betterstack_on_call_schedule" "tag_who_is_on_call_with_a_new_slack_user_group" {
  name               = "Backend on-call"
  slack_group_handle = "backend-oncall"
}
```

### Tag who is on call with an existing Slack user group

```terraform
resource "betterstack_on_call_schedule" "tag_who_is_on_call_with_an_existing_slack_user_group" {
  name                     = "Platform on-call"
  slack_group_handle       = "platform-team"
  use_existing_slack_group = true
}
```

## Schema

### Required

- `name` (String) Schedule name. `null` only on a primary schedule without a name of its own. Required on create.

### Optional

- `slack_group_handle` (String) The handle of a Slack user group that always holds whoever is on call, without the @, or `null` when there's none. A handle for a new group can have up to 80 characters. Slack can still refuse a handle after it's saved, and `slack_groups` then shows why. It accepts lowercase letters, digits, `.`, `_` and `-`, or letters outside ASCII. An on-call schedule in another team can't already use it. Remove the argument or set it to an empty string to stop tagging who is on call.
- `team_id` (String) Team that owns the schedule, such as `t123`. Defaults to the provider's `team_id`. Set it to create this object in another team. Changing it replaces the resource, because an object can't move to another team.
- `use_existing_slack_group` (Boolean) Whether `slack_group_handle` names a user group that already exists in your connected Slack workspace, instead of a new group we create. An existing group keeps its other members. A handle that one of your Slack user groups already uses is refused unless this is `true`, and a handle no group uses is refused when it's `true`. Sent without `slack_group_handle`, the setting applies to the current handle. Defaults to `false`.

### Read-Only

- `id` (String) The ID of this on-call schedule.
- `default_schedule` (Boolean) Whether this is your team's default on-call schedule.
- `slack_groups` (Attributes List) The state of the handle's user group in each connected Slack workspace. (see [below for nested schema](#nestedatt--slack_groups))
- `on_call_users` (Attributes List) Users on call now, or at `from` when you send it. Each user's entry under `relationships` also has a `meta` object with `email`, `on_holiday` and `holiday_ends_at`. (see [below for nested schema](#nestedatt--on_call_users))
- `shifts` (Attributes List) Who is on call from `from` to `to`, oldest first. Each entry is one part of a shift and the people on call during it. Where an override covers part of a shift, the override's entry replaces that part. Without `from` and `to`, `shifts` holds only the shift running now. Returned when you get or list schedules. (see [below for nested schema](#nestedatt--shifts))
- `team_name` (String) Name of the team that owns the schedule.

<a id="nestedatt--slack_groups"></a>
### Nested Schema for `slack_groups`

Optional:

- `slack_workspace_id` (String) ID of the Slack workspace.
- `slack_workspace_name` (String) Name of the Slack workspace.
- `status` (String) The group's state in the workspace. When the group doesn't follow who's on call, `error` says why.
  - `pending`: The group is being set up.
  - `active`: The group follows who's on call.
  - `permission_denied`: The Slack workspace lets only admins manage user groups.
  - `plan_required`: User groups need a paid Slack plan.
  - `name_conflict`: Another Slack user group already uses the handle.
  - `failed`: The group couldn't be synced with Slack.
  - `no_slack_users`: Nobody on call has connected Slack, so the group tags nobody from this schedule.
  - `reinstall_required`: The Slack integration was connected before user groups were supported. Reinstall the integration to set the group up.
- `error` (String) What's wrong and what to do about it. `null` when status is `active` or `pending`.
- `unconnected_users` (Attributes List) The on-call users the group doesn't include. Present only when you get a single schedule. (see [below for nested schema](#nestedatt--slack_groups--unconnected_users))

<a id="nestedatt--slack_groups--unconnected_users"></a>
### Nested Schema for `slack_groups.unconnected_users`

Optional:

- `id` (String) The user's ID as `u123`.
- `first_name` (String) The user's first name, or `null` when it isn't set.
- `last_name` (String) The user's last name, or `null` when it isn't set.
- `email` (String) The user's e-mail address.

<a id="nestedatt--on_call_users"></a>
### Nested Schema for `on_call_users`

Optional:

- `id` (String) The person's ID as `u123`.
- `first_name` (String) The person's first name, or `null` when it isn't set.
- `last_name` (String) The person's last name, or `null` when it isn't set.
- `email` (String) The person's e-mail address.
- `phone_numbers` (List of String) The person's phone numbers, such as `+420737123456`, sorted.

<a id="nestedatt--shifts"></a>
### Nested Schema for `shifts`

Optional:

- `starts_at` (String (RFC 3339)) When this part of the shift starts. Can be before `from`.
- `ends_at` (String (RFC 3339)) When this part of the shift ends. Can be after `to`.
- `override` (Boolean) Whether an override puts these people on call instead of the rotation.
- `override_id` (String) The ID of the override's on-call event, to use with [Delete an on-call event](https://betterstack.com/docs/uptime/api/delete-on-call-calendar-event/), or `null` for a shift from the rotation.
- `users` (Attributes List) The people on call. (see [below for nested schema](#nestedatt--shifts--users))

<a id="nestedatt--shifts--users"></a>
### Nested Schema for `shifts.users`

Optional:

- `id` (String) The person's ID as `u123`.
- `first_name` (String) The person's first name, or `null` when it isn't set.
- `last_name` (String) The person's last name, or `null` when it isn't set.
- `email` (String) The person's e-mail address.
- `phone_numbers` (List of String) The person's phone numbers, sorted.
- `on_holiday` (Boolean) Whether the person is on holiday during part of this shift. For a shift running now, only the rest of the shift counts. Escalations skip someone on holiday.
- `holiday_ends_at` (String (RFC 3339)) When that holiday ends, or `null`.

## Import

Import an existing on-call schedule by its ID. Get the ID via [List on-call schedules](https://betterstack.com/docs/uptime/api/list-all-existing-on-call-calendars/). The [`betterstack_on_call_schedule` data source](../data-sources/on_call_schedule.md) also finds it by `name`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_on_call_schedule.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_on_call_schedule.example 12345
```
