---
page_title: "betterstack_kubernetes_node_pool Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A group of workers in a Kubernetes cluster, all of one server type. You add, scale and remove workers through the cluster's node pools.
---

# betterstack_kubernetes_node_pool (Resource)

A group of workers in a Kubernetes cluster, all of one server type. You add, scale and remove workers through the cluster's node pools.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_kubernetes_cluster" "example" {
  name    = "example"
  team_id = "t123"
}

resource "betterstack_kubernetes_node_pool" "example" {
  kubernetes_cluster_id = betterstack_kubernetes_cluster.example.id
  name                  = "example"
  server_type           = "AM2"
}
```

## Schema

### Address

This object lives under a parent collection, so its parent is part of its address.

- `kubernetes_cluster_id` (String, Required) The ID of the parent this kubernetes cluster belongs to. Changing it replaces the resource.

### Required

- `name` (String, Forces replacement) The node pool's name, unique among the cluster's node pools. Up to 30 lowercase letters, digits and hyphens, starting and ending with a letter or digit.
- `server_type` (String, Forces replacement) The server type of the workers. List the server types with `betterstack server-type list`. The server type can't be changed after the node pool is created.

### Optional

- `node_count` (Number) How many workers the node pool should have, from 0 to 100. The node pools of a cluster can have 100 workers in total. `nodes` lists the workers the node pool has now. Defaults to `1`.
- `labels` (Dynamic, Computed) The Kubernetes labels of the workers, as string pairs, or an empty object when there are none.
- `taints` (Attributes List, Computed) The Kubernetes taints of the workers, or an empty list when there are none. (see [below for nested schema](#nestedatt--taints))

### Read-Only

- `id` (String) The ID of this Kubernetes node pool.
- `id` (String) The node pool's ID, a UUID.
- `status` (String) The node pool's state. The node pool is ready when the cluster is `running` and every worker of the node pool is `ready`.
  - `active`: The node pool isn't changing size. The node pool's workers can still be joining or being replaced.
  - `scaling`: We're adding or removing workers to reach `node_count`. Scaling happens after you change `node_count`, or when the node pool has more or fewer workers than `node_count`.
  - `deleting`: We're removing the node pool.
  - `destroyed`: The node pool is deleted.
- `status_message` (String) Why the node pool has fewer workers than `node_count`, such as a quota limit, no capacity for the server type in the zone, or a server we couldn't create. Is `null` again once the node pool reaches `node_count`.
- `nodes_ready` (Number) How many workers of the node pool are `ready`.
- `scaling` (Attributes) How a change of size is going while `status` is `scaling`, or `null` otherwise. (see [below for nested schema](#nestedatt--scaling))
- `nodes` (Attributes List) The node pool's workers, sorted by `name`. New workers show up at once as `queued`, then go through `provisioning` and `joining` to `ready`. (see [below for nested schema](#nestedatt--nodes))

<a id="nestedatt--taints"></a>
### Nested Schema for `taints`

Required:

- `key` (String) The taint's key.
- `effect` (String) What the taint does to pods that don't tolerate it, as in Kubernetes. Valid values: `NoSchedule`, `PreferNoSchedule`, `NoExecute`.

Optional:

- `value` (String) The taint's value, or `null` when the taint has none.

<a id="nestedatt--scaling"></a>
### Nested Schema for `scaling`

Optional:

- `from` (Number) The number of workers before the change.
- `to` (Number) The `node_count` to reach.
- `started_at` (String (RFC 3339)) When the change started.
- `estimated_ready_at` (String (RFC 3339)) When we expect the change to be done. When workers are added, it's based on the usual time a worker of the server type needs to be ready in this zone. When workers are removed, it's the latest time every removed worker is gone.

<a id="nestedatt--nodes"></a>
### Nested Schema for `nodes`

Optional:

- `id` (String) The worker's ID. Use it to recycle the worker.
- `name` (String) The worker's name in Kubernetes.
- `server_id` (String) The ID of the server that runs the worker, or `null` while the worker is `queued`.
- `status` (String) The worker's state.
  - `queued`: We'll create the worker.
  - `provisioning`: We're creating the worker's server.
  - `joining`: The worker is joining the cluster.
  - `ready`: The worker is ready in Kubernetes.
  - `not_ready`: The worker joined, but Kubernetes reports it as not ready.
  - `draining`: We're moving pods off the worker before we remove it.
  - `replacing`: We're creating a new worker to replace this one.
  - `destroyed`: The worker is removed.
- `version` (String) The Kubernetes version the worker reports.
- `last_seen_at` (String (RFC 3339)) When we last saw the worker ready.

-> Workers are ordinary servers of a server type, and they count toward your server quotas. The cluster manages its workers, so the server endpoints refuse to change them.

## Import

Import an existing Kubernetes node pool by its ID as `kubernetes_cluster_id/id`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_kubernetes_node_pool.example
  id = "<kubernetes_cluster_id>/12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_kubernetes_node_pool.example <kubernetes_cluster_id>/12345
```
