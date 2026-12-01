---
page_title: "betterstack_kafka_type Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A size of managed Kafka cluster you can order.
---

# betterstack_kafka_type (Data Source)

A size of managed Kafka cluster you can order.

-> The API describes no create/delete for this object, so the data source is its only Terraform surface.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_kafka_type" "example" {
  name = "12345"
}
```

## Schema

### Required

- `name` (String) The ID of the Kafka type to look up.

### Read-Only

- `name` (String) The type's name, such as `KA1`. Send it as `type` when you create or rescale a cluster.
- `usable_storage_gb` (Number) The storage for your topics on each broker, in GiB. Every broker stores every partition, so this is also the cluster's storage for topics.
- `max_partitions` (Number) The most partitions a cluster of this type can have across all its topics.
- `vcpu` (Number) The number of vCPUs of each broker.
- `ram_gb` (Number) The RAM of each broker, in GiB.
- `availability` (String) Whether you can order the type.
  - `global`: We offer the type.
  - `unavailable`: The type is deprecated. Clusters that have it keep running, but you can't create or rescale a cluster to it.
- `replacement` (String) The name of the type to use in place of this deprecated one, or `null` for a type we offer.
