---
page_title: "betterstack_kafka_version Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A Kafka version you can run a new cluster on or upgrade to.
---

# betterstack_kafka_version (Data Source)

A Kafka version you can run a new cluster on or upgrade to.

-> The API describes no create/delete for this object, so the data source is its only Terraform surface.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_kafka_version" "example" {
  engine_version = "4.4"
}
```

## Schema

### Required

- `engine_version` (String) The ID of the Kafka version to look up.

### Read-Only

- `engine_version` (String) The version as major and minor number, such as `4.4`. We pick the patch release and apply patch updates automatically.
- `latest` (Boolean) Whether new clusters get this version by default.
