---
page_title: "betterstack_mysql_type Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A size of managed MySQL instance you can order.
---

# betterstack_mysql_type (Data Source)

A size of managed MySQL instance you can order.

-> The API describes no create/delete for this object, so the data source is its only Terraform surface.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_mysql_type" "example" {
  name = "12345"
}
```

## Schema

### Required

- `name` (String) The ID of the MySQL type to look up.

### Read-Only

- `name` (String) The type's name, such as `MY8`. Send it as `type` when you create or rescale an instance.
- `usable_disk_gb` (Number) The disk space for your data, in GiB.
- `max_connections` (Number) The most connections an instance of this type accepts at once.
- `availability` (String) Whether you can order the type.
  - `global`: We offer the type.
  - `unavailable`: The type is deprecated. Instances that have it keep running, but you can't create or rescale an instance to it.
- `replacement` (String) The name of the type to use in place of this deprecated one, or `null` for a type we offer.
