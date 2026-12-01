---
page_title: "betterstack_kafka Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A managed Kafka cluster with one or three brokers, running in KRaft mode.
---

# betterstack_kafka (Data Source)

A managed Kafka cluster with one or three brokers, running in KRaft mode.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_kafka" "example" {
  name = "example"
}
```

## Schema

### Lookup

Set `id`, or filter attributes matching exactly one record.

- `id` (String) Look up by id.
- `name` (String) The cluster's name, at most 255 characters. Must be unique among your organization's clusters that aren't `failed` or `destroyed`.
- `status` (String) The cluster's state.
  - `provisioning`: We're starting the brokers and installing Kafka.
  - `running`: The cluster is ready. Right after it's created, brokers can still be starting.
  - `degraded`: A broker is down, partitions are missing copies or a disk is almost full. `status_message` says which.
  - `rescaling`: We're changing the cluster's type.
  - `upgrading`: We're upgrading the cluster to a newer Kafka version.
  - `failed`: We couldn't create the cluster. `status_message` says why.
  - `destroyed`: The cluster is destroyed.

### Read-Only

- `id` (String) The cluster's ID, a UUID.
- `type` (String) The cluster's type, such as `KA1`.
- `broker_count` (Number) The number of brokers, `1` for development or `3` to keep the cluster running when a broker fails. Can't be changed after the cluster is created.
- `replication_factor` (Number) The number of copies of each partition, the same as `broker_count`. Every broker stores every partition.
- `min_insync_replicas` (Number) The number of copies that must confirm a write, `1` with one broker and `2` with three.
- `usable_storage_gb` (Number) The storage for your topics on each broker, in GiB.
- `max_partitions` (Number) The most partitions the cluster's type allows across all topics.
- `storage_budget_bytes` (Number) The storage budget of each broker, in bytes. All topics together must fit in it.
- `storage_budget_used_bytes` (Number) The storage your topics reserve, in bytes. Each topic reserves its `retention_bytes` times its number of partitions, plus one segment for each partition.
- `partition_count` (Number) The number of partitions across all topics.
- `engine_version` (String) The Kafka version as major and minor, such as `4.4`.
- `engine_patch_version` (String) The exact Kafka release installed, such as `4.4.0`.
- `available_engine_versions` (List of String) The versions you can upgrade the cluster to, which is only the next version we offer. Empty when the cluster runs the newest version.
- `status_message` (String) Why the cluster is in its current state, such as which broker is down, or `null` when there's nothing to report.
- `public_access` (Boolean) Whether the cluster also has public endpoints. Clients connect with TLS and SCRAM on both the private and the public endpoints.
- `endpoint` (Attributes) The addresses clients connect to, with the bootstrap address and one address for each broker. Clients must reach every broker, not only the bootstrap address. The fields that start with `public_` are present only when `public_access` is on. (see [below for nested schema](#nestedatt--endpoint))
- `brokers` (Attributes List) The cluster's brokers, with their addresses on your networks and their last reported health. All brokers have the same role. (see [below for nested schema](#nestedatt--brokers))
- `topics` (Attributes List) The cluster's topics. Add a topic via [Create a Kafka topic](https://betterstack.com/docs/cloud/api/kafka-topics/create-kafka-topic/). (see [below for nested schema](#nestedatt--topics))
- `users` (Attributes List) The cluster's users. Add a user via [Create a Kafka user](https://betterstack.com/docs/cloud/api/kafka-users/create-kafka-user/). Get a user's password via [Get a Kafka user's credentials](https://betterstack.com/docs/cloud/api/kafka-users/credentials-kafka-user/). (see [below for nested schema](#nestedatt--users))
- `network_ids` (Set of String) The IDs of your networks attached to every broker.
- `firewall_ids` (Set of String) The IDs of the firewalls attached to every broker. A cluster can have one firewall.
- `term` (String) The billing term.
  - `monthly`: Billed each month.
  - `annual`: Paid for a year at a time.
- `created_at` (String (RFC 3339)) When the cluster was created.
- `updated_at` (String (RFC 3339)) When the cluster was last updated.
- `team_id` (String) The ID of the team that owns the cluster.
- `metadata` (Dynamic) Your own tags, as string keys and values. At most 10.
- `deletion_protection` (Boolean) Whether destroying or replacing this kafka is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.

<a id="nestedatt--endpoint"></a>
### Nested Schema for `endpoint`

Read-Only:

- `bootstrap_servers` (String)
- `hostname` (String)
- `port` (Number)
- `security_protocol` (String)
- `sasl_mechanism` (String)
- `brokers` (Attributes List) (see [below for nested schema](#nestedatt--endpoint--brokers))
- `public_bootstrap_servers` (String)
- `public_hostname` (String)
- `public_port` (Number)
- `public_brokers` (Attributes List) (see [below for nested schema](#nestedatt--endpoint--public_brokers))

<a id="nestedatt--endpoint--brokers"></a>
### Nested Schema for `endpoint.brokers`

Read-Only:

- `node_id` (String)
- `hostname` (String)

<a id="nestedatt--endpoint--public_brokers"></a>
### Nested Schema for `endpoint.public_brokers`

Read-Only:

- `node_id` (String)
- `hostname` (String)

<a id="nestedatt--brokers"></a>
### Nested Schema for `brokers`

Read-Only:

- `id` (String)
- `node_id` (String)
- `status` (String) Valid values: `provisioning`, `starting`, `running`, `down`.
- `hostname` (String)
- `disk_used_bytes` (Number)
- `under_replicated_partitions` (Number)
- `private_ips` (Attributes List) (see [below for nested schema](#nestedatt--brokers--private_ips))
- `last_seen_at` (String (RFC 3339))

<a id="nestedatt--brokers--private_ips"></a>
### Nested Schema for `brokers.private_ips`

Read-Only:

- `network_id` (String)
- `ip_address` (String)

<a id="nestedatt--topics"></a>
### Nested Schema for `topics`

Read-Only:

- `id` (String)
- `name` (String)
- `partitions` (Number)
- `replication_factor` (Number)
- `retention_bytes` (Number)
- `retention_ms` (Number)
- `cleanup_policy` (String) Valid values: `delete`, `compact`, `compact_delete`.
- `max_message_bytes` (Number)
- `budget_bytes` (Number)
- `created_at` (String (RFC 3339))
- `updated_at` (String (RFC 3339))

<a id="nestedatt--users"></a>
### Nested Schema for `users`

Read-Only:

- `id` (String)
- `username` (String)
- `default_user` (Boolean)
- `privileges` (Attributes List) (see [below for nested schema](#nestedatt--users--privileges))
- `created_at` (String (RFC 3339))
- `updated_at` (String (RFC 3339))

<a id="nestedatt--users--privileges"></a>
### Nested Schema for `users.privileges`

Read-Only:

- `topic_pattern` (String)
- `permission` (String) Valid values: `consume`, `produce`, `produce_consume`.
