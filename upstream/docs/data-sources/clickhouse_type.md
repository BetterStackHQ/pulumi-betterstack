---
page_title: "betterstack_clickhouse_type Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A size of ClickHouse instance you can order.
---

# betterstack_clickhouse_type (Data Source)

A size of ClickHouse instance you can order.

-> The API describes no create/delete for this object, so the data source is its only Terraform surface.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_clickhouse_type" "example" {
  name = "CH1"
}
```

## Schema

### Required

- `name` (String) The ID of the ClickHouse type to look up.

### Read-Only

- `name` (String) The type name. Send it as `type` when you create or rescale a ClickHouse instance.
- `usable_disk_gb` (Number) Storage for your data, in GiB.
- `max_concurrent_queries` (Number) The most queries that can run at the same time.
- `vcpu` (Number) The number of virtual CPUs.
- `ram_gb` (Number) Memory, in GiB.
- `availability` (String) Whether you can order the type.
  - `global`: You can order the type.
  - `unavailable`: The type is deprecated. Instances on it keep running, but you can't create or rescale to it.
- `replacement` (String) The type to use instead of this deprecated one, or `null` for a type you can order.
