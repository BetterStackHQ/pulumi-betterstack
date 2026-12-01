---
page_title: "betterstack_postgres_scheduled_snapshot Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A schedule that creates snapshots of a managed PostgreSQL instance.
---

# betterstack_postgres_scheduled_snapshot (Resource)

A schedule that creates snapshots of a managed PostgreSQL instance.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_postgres" "example" {
  name    = "example"
  type    = "PG1"
  team_id = "t123"
}

resource "betterstack_postgres_scheduled_snapshot" "example" {
  postgres_id = betterstack_postgres.example.id
  frequency   = "hourly"
}
```

## Schema

### Address

This object lives under a parent collection, so its parent is part of its address.

- `postgres_id` (String, Required) The ID of the PostgreSQL instance. Changing it replaces the resource.

### Required

- `frequency` (String) How often we create a snapshot. A month is a calendar month, so its length varies. Valid values: `hourly`, `daily`, `weekly`, `monthly`.

### Read-Only

- `id` (String) The ID of this PostgreSQL scheduled snapshot.
- `id` (String) The schedule's ID, a UUID.
- `server_id` (String) The ID of the server that runs the instance's current primary, which changes when the instance fails over.
- `last_run_at` (String (RFC 3339)) When the schedule last ran, or `null` until the schedule first runs.
- `created_at` (String (RFC 3339)) When the schedule was created.
- `updated_at` (String (RFC 3339)) When the schedule was last updated.

## Import

Import an existing PostgreSQL scheduled snapshot by its ID as `postgres_id/id`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_postgres_scheduled_snapshot.example
  id = "<postgres_id>/12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_postgres_scheduled_snapshot.example <postgres_id>/12345
```
