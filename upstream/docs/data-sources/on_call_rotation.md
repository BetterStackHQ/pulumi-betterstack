---
page_title: "betterstack_on_call_rotation Data Source - terraform-provider-betterstack"
subcategory: "Incidents"
description: |-
  An on-call rotation puts the users of an on-call schedule on call in turns, with shifts of a set length.
---

# betterstack_on_call_rotation (Data Source)

An on-call rotation puts the users of an on-call schedule on call in turns, with shifts of a set length.

## Example Usage

```terraform
data "betterstack_on_call_rotation" "example" {
  id = "12345"
}
```

## Schema

### Required

- `id` (String) The ID of the on-call rotation to look up.

### Optional

- `team_id` (String) Team of the rotation's on-call schedule, such as `t123`. Defaults to the provider's `team_id`. Set it to look the object up in another team.

### Read-Only

- `users` (List of String) E-mail addresses of users in the rotation, in shift order. Each must be a responder in the schedule's team.
- `rotation_length` (Number) How long each shift lasts, in `rotation_interval` units. A whole number of at least `1`.
- `rotation_interval` (String) Unit for `rotation_length`. Valid values: `hour`, `day`, `week`.
- `start_rotations_at` (String (RFC 3339)) When the rotation schedule starts.
- `end_rotations_at` (String (RFC 3339)) When the rotation schedule ends.
- `timezone` (String) Time zone for `working_hours` and for handovers across daylight saving changes, as an IANA name such as `Europe/Prague`. A short name such as `Prague` is also accepted. `null` when the rotation uses the schedule's time zone. The time zone in use is returned as `effective_timezone`.
- `effective_timezone` (String) The time zone `working_hours` are read in, as an IANA name such as `Europe/Prague`.
- `apply_from` (String (RFC 3339)) The date the change applies from. Shifts before it stay as they are. Leave it out to apply the change now.
- `apply_from_timezone` (String) Time zone for `apply_from`. Ignored when `apply_from` has a UTC offset.
- `working_hours` (Attributes Set) The times the rotation pages anyone, as up to 50 weekly windows in local time. Windows are returned as `HH:MM`, sorted by day. A window that ends at or before its start runs overnight, and one with the same start and end covers the whole day. Without `working_hours`, or with an empty list, the rotation pages around the clock. (see [below for nested schema](#nestedatt--working_hours))

<a id="nestedatt--working_hours"></a>
### Nested Schema for `working_hours`

Read-Only:

- `day` (String) The day of the week the window is on. Valid values: `sunday`, `monday`, `tuesday`, `wednesday`, `thursday`, `friday`, `saturday`.
- `start_time` (String) When the window starts, as `HH:MM` in 24-hour time.
- `end_time` (String) When the window ends, as `HH:MM` in 24-hour time.
