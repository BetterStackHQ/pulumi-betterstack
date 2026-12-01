---
page_title: "betterstack_valkey_version Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A Valkey version you can run a Valkey instance on.
---

# betterstack_valkey_version (Data Source)

A Valkey version you can run a Valkey instance on.

-> The API describes no create/delete for this object, so the data source is its only Terraform surface.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_valkey_version" "example" {
  engine_version = "9.1"
}
```

## Schema

### Required

- `engine_version` (String) The ID of the Valkey version to look up.

### Read-Only

- `engine_version` (String) The Valkey version as major and minor, such as `9.1`.
- `latest` (Boolean) Whether a new instance gets this version when you leave out `engine_version`.
