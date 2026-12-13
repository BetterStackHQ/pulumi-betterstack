---
page_title: "betterstack_placement_group Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A group of servers that we either spread across different hosts or pack onto as few hosts as we can, as long as there's room.
---

# betterstack_placement_group (Resource)

A group of servers that we either spread across different hosts or pack onto as few hosts as we can, as long as there's room.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_placement_group" "example" {
  name           = "db-spread"
  placement_type = "spread"
  team_id        = "t123"
}
```

## Schema

### Required

- `name` (String) The group's name.
- `placement_type` (String, Forces replacement) How we place the group's servers. When there isn't room, the server is still created, on another host. Can't be changed after the group is created.
  - `spread`: We put each server on a different host when we can.
  - `compact`: We put the servers on as few hosts as we can.

### Optional

- `metadata` (Map of String, Computed) Your own tags, as string keys and values. At most 10. An update replaces every tag. Set it to an empty object to remove them all.
- `team_id` (String, Forces replacement) The ID of the team that owns the group. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/). Defaults to the provider's `team_id`. Required when the provider has none.

### Read-Only

- `id` (String) The ID of this placement group.
- `id` (String) The placement group's ID, a UUID.
- `server_ids` (List of String) The IDs of the servers in the group. A server joins the group when you create it with `placement_group_id`.
- `created_at` (String (RFC 3339)) When the group was created.
- `updated_at` (String (RFC 3339)) When the group was last updated.

## Import

Import an existing placement group by its ID.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_placement_group.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_placement_group.example 12345
```
