---
page_title: "betterstack_mysql_scheduled_snapshot Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A schedule that creates snapshots of a MySQL instance at a regular interval.
---

# betterstack_mysql_scheduled_snapshot (Resource)

A schedule that creates snapshots of a MySQL instance at a regular interval.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_mysql" "example" {
  name    = "example"
  type    = "MY1"
  team_id = "t123"
}

resource "betterstack_mysql_scheduled_snapshot" "example" {
  mysql_id  = betterstack_mysql.example.id
  frequency = "hourly"
}
```

## Schema

### Address

This object lives under a parent collection, so its parent is part of its address.

- `mysql_id` (String, Required) The ID of the MySQL instance the schedule belongs to. Changing it replaces the resource.

### Required

- `frequency` (String) How often we create a snapshot. A month is a calendar month. Valid values: `hourly`, `daily`, `weekly`, `monthly`.

### Read-Only

- `id` (String) The ID of this MySQL scheduled snapshot.
- `id` (String) The schedule's ID, a UUID.
- `server_id` (String) The ID of the server that runs the instance's current primary, which changes when the instance fails over.
- `last_run_at` (String (RFC 3339)) When the schedule last created a snapshot, or `null` before the first one.
- `created_at` (String (RFC 3339)) When the schedule was created.
- `updated_at` (String (RFC 3339)) When the schedule was last updated.

## Import

Import an existing MySQL scheduled snapshot by its ID as `mysql_id/id`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_mysql_scheduled_snapshot.example
  id = "<mysql_id>/12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_mysql_scheduled_snapshot.example <mysql_id>/12345
```
