---
page_title: "betterstack_postgres_version Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A PostgreSQL major version you can create a managed PostgreSQL instance with.
---

# betterstack_postgres_version (Data Source)

A PostgreSQL major version you can create a managed PostgreSQL instance with.

-> The API describes no create/delete for this object, so the data source is its only Terraform surface.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_postgres_version" "example" {
  engine_version = "19"
}
```

## Schema

### Required

- `engine_version` (String) The ID of the PostgreSQL version to look up.

### Read-Only

- `engine_version` (String) The PostgreSQL major version, such as `19`.
- `latest` (Boolean) Whether a new instance gets this version when you leave out `engine_version`.
