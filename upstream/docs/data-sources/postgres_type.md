---
page_title: "betterstack_postgres_type Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A PostgreSQL plan you can create an instance with.
---

# betterstack_postgres_type (Data Source)

A PostgreSQL plan you can create an instance with.

-> The API describes no create/delete for this object, so the data source is its only Terraform surface.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_postgres_type" "example" {
  name = "12345"
}
```

## Schema

### Required

- `name` (String) The ID of the PostgreSQL type to look up.

### Read-Only

- `name` (String) The plan's name. Send it as `type` when you create or rescale a PostgreSQL instance.
- `usable_storage_gb` (Number) The disk space for your data, in GiB.
- `max_connections` (Number) The most direct connections to PostgreSQL at once.
- `max_pooled_connections` (Number) The most client connections to PgBouncer at once.
- `vcpu` (Number) The number of virtual CPUs on each member.
- `ram_gb` (Number) The memory on each member, in GiB.
- `availability` (String) Whether you can order the plan.
  - `global`: You can order the plan.
  - `unavailable`: The plan is deprecated. Instances on it keep running, but you can't create or rescale to it.
- `replacement` (String) The plan to use instead of this deprecated one, or `null` for an offered plan.
