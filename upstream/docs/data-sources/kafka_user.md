---
page_title: "betterstack_kafka_user Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A user of a Kafka cluster. Clients sign in as a user with SCRAM, and can use only the topics the user's privileges allow.
---

# betterstack_kafka_user (Data Source)

A user of a Kafka cluster. Clients sign in as a user with SCRAM, and can use only the topics the user's privileges allow.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_kafka_user" "example" {
  kafka_id = "12345"
  id       = "12345"
}
```

## Schema

### Address

- `kafka_id` (String, Required) The ID of the parent this kafka belongs to. Changing it replaces the resource.

### Required

- `id` (String) The ID of the Kafka user to look up.

### Read-Only

- `id` (String) The user's ID, a UUID. Requests for one user use this ID, never the `username`.
- `username` (String) The name clients sign in with, unique in the cluster, up to 64 lowercase letters, digits, hyphens and underscores, starting with a letter or digit. Can't start with `betterstack`.
- `default_user` (Boolean) Whether this is the cluster's `default` user, which every cluster comes with. You can't delete the `default` user, but you can change its privileges.
- `privileges` (Attributes List) The topics the user can use and what it can do on them, up to 25 entries. A user with no privileges has an empty list. (see [below for nested schema](#nestedatt--privileges))
- `created_at` (String (RFC 3339)) When the user was created.
- `updated_at` (String (RFC 3339)) When the user was last updated.

<a id="nestedatt--privileges"></a>
### Nested Schema for `privileges`

Read-Only:

- `topic_pattern` (String) A topic name, or a prefix followed by a trailing `*`, made of letters, digits, dots, hyphens and underscores, up to 249 characters. `*` alone matches every topic.
- `permission` (String) What the user can do on the matching topics.
  - `consume`: Read and describe the matching topics, and join consumer groups.
  - `produce`: Write and describe the matching topics, and use transactions and the `enable.idempotence` producer setting.
  - `produce_consume`: Both `consume` and `produce`.
