---
page_title: "betterstack_kafka_topic Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A topic on a managed Kafka cluster. Clients can't create topics on the cluster, so create them via [Create a Kafka topic](https://betterstack.com/docs/cloud/api/kafka-topics/create-kafka-topic/).
---

# betterstack_kafka_topic (Data Source)

A topic on a managed Kafka cluster. Clients can't create topics on the cluster, so create them via [Create a Kafka topic](https://betterstack.com/docs/cloud/api/kafka-topics/create-kafka-topic/).

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_kafka_topic" "example" {
  kafka_id = "12345"
  id       = "12345"
}
```

## Schema

### Address

- `kafka_id` (String, Required) The ID of the parent this kafka belongs to. Changing it replaces the resource.

### Required

- `id` (String) The ID of the Kafka topic to look up.

### Read-Only

- `id` (String) The topic's ID, a UUID. Get, update and delete a topic by this ID, never by its name.
- `name` (String) The topic's name, unique in the cluster, 1–249 letters, digits, dots, hyphens and underscores. Can't be `.` or `..` or start with `__`.
- `partitions` (Number) The number of partitions, at least 1. All topics together must fit within the cluster type's `max_partitions`.
- `replication_factor` (Number) The number of copies of each partition, the same as the cluster's number of brokers.
- `retention_bytes` (Number) The most data to keep in each partition, in bytes, at least 1048576.
- `retention_ms` (Number) How long to keep messages, in milliseconds, at least 60000. `-1` keeps them with no time limit, and `retention_bytes` still limits their size.
- `cleanup_policy` (String) How Kafka removes old messages.
  - `delete`: Deletes messages older than the retention time or past the retention size.
  - `compact`: Keeps only the latest message for each key.
  - `compact_delete`: Keeps only the latest message for each key, and also deletes messages past retention. Kafka calls it `compact,delete`.
- `max_message_bytes` (Number) The largest message the topic accepts, in bytes, from 1024 to 8388608.
- `budget_bytes` (Number) The most disk space the topic can use on each broker, in bytes. The budget is `partitions` times `retention_bytes`, plus one segment for each partition.
- `created_at` (String (RFC 3339)) When the topic was created.
- `updated_at` (String (RFC 3339)) When the topic was last updated.
- `deletion_protection` (Boolean) Whether destroying or replacing this kafka topic is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.
