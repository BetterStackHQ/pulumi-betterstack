---
page_title: "betterstack_postgres_type Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A size of PostgreSQL instance you can order, with its CPUs, memory, disk and connection limits.
---

# betterstack_postgres_type (Data Source)

A size of PostgreSQL instance you can order, with its CPUs, memory, disk and connection limits.

-> The API describes no create/delete for this object, so the data source is its only Terraform surface.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_postgres_type" "example" {
  name = "PG1"
}
```

## Schema

### Required

- `name` (String) The ID of the PostgreSQL type to look up.

### Read-Only

- `name` (String) The type's name, such as `PG1`. Send it as `type` when you create or rescale a PostgreSQL instance.
- `usable_storage_gb` (Number) The disk space for your data, in GiB.
- `max_connections` (Number) How many clients can connect straight to PostgreSQL at once, without going through PgBouncer.
- `max_pooled_connections` (Number) How many clients can connect through PgBouncer at once.
- `vcpu` (Number) The number of virtual CPUs on each node.
- `ram_gb` (Number) The memory on each node, in GiB.
- `availability` (String) Whether you can create instances of this type.
  - `global`: You can create instances of this type.
  - `unavailable`: The type is deprecated. Instances of this type keep running, but you can't create an instance of it or rescale to it.
- `replacement` (String) The type to use instead of this deprecated one, or `null` when the type is offered.
