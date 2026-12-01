---
page_title: "betterstack_clickhouse_version Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A ClickHouse LTS version you can run a managed ClickHouse instance on.
---

# betterstack_clickhouse_version (Data Source)

A ClickHouse LTS version you can run a managed ClickHouse instance on.

-> The API describes no create/delete for this object, so the data source is its only Terraform surface.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_clickhouse_version" "example" {
  engine_version = "26.8"
}
```

## Schema

### Required

- `engine_version` (String) The ID of the ClickHouse version to look up.

### Read-Only

- `engine_version` (String) The ClickHouse LTS version as major and minor, such as `26.8`. We install its latest patch release and keep it updated.
- `latest` (Boolean) Whether a new instance gets this version when you leave out `engine_version`.
