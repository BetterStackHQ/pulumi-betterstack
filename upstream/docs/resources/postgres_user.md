---
page_title: "betterstack_postgres_user Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A user of a PostgreSQL instance, with its access level on each database.
---

# betterstack_postgres_user (Resource)

A user of a PostgreSQL instance, with its access level on each database.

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

resource "betterstack_postgres_user" "example" {
  postgres_id = betterstack_postgres.example.id
  username    = "example"
}
```

## Schema

### Address

This object lives under a parent collection, so its parent is part of its address.

- `postgres_id` (String, Required) The ID of the parent this postgres belongs to. Changing it replaces the resource.

### Required

- `username` (String, Forces replacement) The user's name in PostgreSQL. Accepts up to 63 lowercase letters, digits and underscores, and must start with a letter or an underscore. Can't be `postgres` or `pgbouncer`, or start with `pg_`. Can't be changed after the user is created.

### Optional

- `privileges` (Dynamic, Computed) The user's access to each database, as an object that maps a database name to an access level, such as `{"appdb": "read_write"}`. A database that isn't in the object gets no access. `read` can read the tables in the `public` schema. `read_write` can also add, change and delete rows and run functions, but can't create tables. `all` can also create tables and schemas and maintain them, such as with `VACUUM`. `none` gives no access. Each key must be a database of this instance. Leave it out for no access to any database. On update, the object you send replaces the user's access to every database.

### Read-Only

- `id` (String) The ID of this PostgreSQL user.
- `id` (String) The user's ID, a UUID.
- `default_user` (Boolean) Whether this is the instance's default `admin` user. The default user's access can't be changed. The default user can't be deleted.
- `created_at` (String (RFC 3339)) When the user was created.

## Import

Import an existing PostgreSQL user by its ID as `postgres_id/id`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_postgres_user.example
  id = "<postgres_id>/12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_postgres_user.example <postgres_id>/12345
```
