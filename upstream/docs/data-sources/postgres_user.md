---
page_title: "betterstack_postgres_user Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A user of a PostgreSQL instance, with its access level on each database.
---

# betterstack_postgres_user (Data Source)

A user of a PostgreSQL instance, with its access level on each database.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_postgres_user" "example" {
  postgres_id = "12345"
  id          = "12345"
}
```

## Schema

### Address

- `postgres_id` (String, Required) The ID of the parent this postgres belongs to. Changing it replaces the resource.

### Required

- `id` (String) The ID of the PostgreSQL user to look up.

### Read-Only

- `id` (String) The user's ID, a UUID.
- `username` (String) The user name in PostgreSQL. Accepts up to 63 lowercase letters, digits and underscores, starting with a letter or an underscore. Can't be changed after the user is created.
- `default_user` (Boolean) Whether this is the instance's default `admin` user. We manage the default user's access, and the default user can't be deleted.
- `privileges` (Dynamic) The user's access to each database, as an object that maps a database name to an access level, such as `{"appdb": "read_write"}`. A database that isn't in the object gets no access. `read` can read the tables in the `public` schema. `read_write` can also add, change and delete rows and run functions, but can't create tables. `all` can also create tables and schemas and maintain them, such as with `VACUUM`. `none` gives no access.
- `created_at` (String (RFC 3339)) When the user was created.
