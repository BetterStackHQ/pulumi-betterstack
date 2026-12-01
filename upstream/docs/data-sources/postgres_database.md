---
page_title: "betterstack_postgres_database Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A database inside a managed PostgreSQL instance.
---

# betterstack_postgres_database (Data Source)

A database inside a managed PostgreSQL instance.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_postgres_database" "example" {
  postgres_id = "12345"
  id          = "12345"
}
```

## Schema

### Address

- `postgres_id` (String, Required) The ID of the parent this postgres belongs to. Changing it replaces the resource.

### Required

- `id` (String) The ID of the PostgreSQL database to look up.

### Read-Only

- `id` (String) The database's ID, a UUID.
- `name` (String) The database's name. Accepts up to 63 lowercase letters, digits and underscores, and must start with a letter or an underscore. Can't be `postgres`, `template0` or `template1`.
- `created_at` (String (RFC 3339)) When the database was created.
- `deletion_protection` (Boolean) Whether destroying or replacing this postgres database is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.
