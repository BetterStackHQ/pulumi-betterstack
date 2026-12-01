---
page_title: "betterstack_object_cache_type Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A size of object cache you can order in this zone.
---

# betterstack_object_cache_type (Data Source)

A size of object cache you can order in this zone.

-> The API describes no create/delete for this object, so the data source is its only Terraform surface.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_object_cache_type" "example" {
  name = "12345"
}
```

## Schema

### Required

- `name` (String) The ID of the object cache type to look up.

### Read-Only

- `name` (String) The type's name, such as `OP100`. Send it as `type` when you create or rescale an object cache.
- `usable_cache_gb` (Number) The cache space on NVMe disks, in GB.
- `max_cached_entries` (Number) The most entries the cache holds.
- `availability` (String) Whether you can order the type.
  - `global`: We offer the type.
  - `unavailable`: The type is deprecated. Object caches that have it keep running, but you can't create or rescale an object cache to it.
- `replacement` (String) The name of the type to use in place of this deprecated one, or `null` for a type we offer.
