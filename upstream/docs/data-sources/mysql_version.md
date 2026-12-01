---
page_title: "betterstack_mysql_version Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A MySQL LTS version you can create an instance with.
---

# betterstack_mysql_version (Data Source)

A MySQL LTS version you can create an instance with.

-> The API describes no create/delete for this object, so the data source is its only Terraform surface.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_mysql_version" "example" {
  engine_version = "9.7"
}
```

## Schema

### Required

- `engine_version` (String) The ID of the MySQL version to look up.

### Read-Only

- `engine_version` (String) The MySQL LTS version, as major and minor, such as `9.7`.
- `latest` (Boolean) Whether a new instance gets this version when you leave out `engine_version`.
