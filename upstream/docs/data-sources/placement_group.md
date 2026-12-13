---
page_title: "betterstack_placement_group Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A group of servers that we either spread across different hosts or pack onto as few hosts as we can, as long as there's room.
---

# betterstack_placement_group (Data Source)

A group of servers that we either spread across different hosts or pack onto as few hosts as we can, as long as there's room.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_placement_group" "example" {
  id = "12345"
}
```

## Schema

### Required

- `id` (String) The ID of the placement group to look up.

### Read-Only

- `id` (String) The placement group's ID, a UUID.
- `name` (String) The group's name.
- `placement_type` (String) How we place the group's servers. When there isn't room, the server is still created, on another host.
  - `spread`: We put each server on a different host when we can.
  - `compact`: We put the servers on as few hosts as we can.
- `server_ids` (List of String) The IDs of the servers in the group. A server joins the group when you create it with `placement_group_id`.
- `created_at` (String (RFC 3339)) When the group was created.
- `updated_at` (String (RFC 3339)) When the group was last updated.
- `team_id` (String) The ID of the team that owns the group. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/).
- `metadata` (Map of String) Your own tags, as string keys and values. At most 10.
