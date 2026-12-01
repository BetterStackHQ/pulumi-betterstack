---
page_title: "betterstack_postgres_database Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A database inside a managed PostgreSQL instance.
---

# betterstack_postgres_database (Resource)

A database inside a managed PostgreSQL instance.

~> Destroying a PostgreSQL database deletes its data for good, so `deletion_protection` is on by default: Terraform refuses to destroy or replace it until you set `deletion_protection = false` and apply.

~> Better Stack can't update a PostgreSQL database in place, so changing any argument replaces it.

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

resource "betterstack_postgres_database" "example" {
  postgres_id = betterstack_postgres.example.id
  name        = "example"
}
```

## Schema

### Address

This object lives under a parent collection, so its parent is part of its address.

- `postgres_id` (String, Required) The ID of the parent this postgres belongs to. Changing it replaces the resource.

### Required

- `name` (String, Forces replacement) The database's name. Accepts up to 63 lowercase letters, digits and underscores, and must start with a letter or an underscore. Can't be `postgres`, `template0` or `template1`.

### Optional

- `deletion_protection` (Boolean, Forces replacement) Whether destroying or replacing this postgres database is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.

### Read-Only

- `id` (String) The ID of this PostgreSQL database.
- `id` (String) The database's ID, a UUID.
- `created_at` (String (RFC 3339)) When the database was created.

## Import

Import an existing PostgreSQL database by its ID as `postgres_id/id`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_postgres_database.example
  id = "<postgres_id>/12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_postgres_database.example <postgres_id>/12345
```
