---
page_title: "betterstack_kafka_topic Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A topic on a managed Kafka cluster. Clients can't create topics on the cluster, so create them via [Create a Kafka topic](https://betterstack.com/docs/cloud/api/kafka-topics/create-kafka-topic/).
---

# betterstack_kafka_topic (Resource)

A topic on a managed Kafka cluster. Clients can't create topics on the cluster, so create them via [Create a Kafka topic](https://betterstack.com/docs/cloud/api/kafka-topics/create-kafka-topic/).

~> Destroying a Kafka topic deletes its data for good, so `deletion_protection` is on by default: Terraform refuses to destroy or replace it until you set `deletion_protection = false` and apply.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_kafka" "example" {
  name    = "example"
  type    = "KA1"
  team_id = "t123"
}

resource "betterstack_kafka_topic" "example" {
  kafka_id = betterstack_kafka.example.id
  name     = "example"
}
```

## Schema

### Address

This object lives under a parent collection, so its parent is part of its address.

- `kafka_id` (String, Required) The ID of the parent this kafka belongs to. Changing it replaces the resource.

### Required

- `name` (String, Forces replacement) The topic's name, unique in the cluster, 1–249 letters, digits, dots, hyphens and underscores. Can't be `.` or `..` or start with `__`.

### Optional

- `deletion_protection` (Boolean) Whether destroying or replacing this kafka topic is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.
- `partitions` (Number, Computed) The number of partitions, at least 1. All topics together must fit within the cluster type's `max_partitions`. On update, you can only increase it.
- `retention_bytes` (Number, Computed) The most data to keep in each partition, in bytes, at least 1048576. All topics together, plus one segment for each partition, must fit in the cluster's storage budget.
- `retention_ms` (Number, Computed) How long to keep messages, in milliseconds, at least 60000. `-1` keeps them with no time limit, and `retention_bytes` still limits their size.
- `cleanup_policy` (String, Computed) How Kafka removes old messages.
  - `delete`: Deletes messages older than the retention time or past the retention size.
  - `compact`: Keeps only the latest message for each key.
  - `compact_delete`: Keeps only the latest message for each key, and also deletes messages past retention. Kafka calls it `compact,delete`.
- `max_message_bytes` (Number, Computed) The largest message the topic accepts, in bytes, from 1024 to 8388608.

### Read-Only

- `id` (String) The ID of this Kafka topic.
- `id` (String) The topic's ID, a UUID. Get, update and delete a topic by this ID, never by its name.
- `replication_factor` (Number) The number of copies of each partition, the same as the cluster's number of brokers.
- `budget_bytes` (Number) The most disk space the topic can use on each broker, in bytes. The budget is `partitions` times `retention_bytes`, plus one segment for each partition.
- `created_at` (String (RFC 3339)) When the topic was created.
- `updated_at` (String (RFC 3339)) When the topic was last updated.

## Import

Import an existing Kafka topic by its ID as `kafka_id/id`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_kafka_topic.example
  id = "<kafka_id>/12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_kafka_topic.example <kafka_id>/12345
```
