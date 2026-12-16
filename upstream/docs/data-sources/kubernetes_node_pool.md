---
page_title: "betterstack_kubernetes_node_pool Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A group of workers in a Kubernetes cluster, all of one server type. You add, scale and remove workers through the cluster's node pools.
---

# betterstack_kubernetes_node_pool (Data Source)

A group of workers in a Kubernetes cluster, all of one server type. You add, scale and remove workers through the cluster's node pools.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_kubernetes_node_pool" "example" {
  kubernetes_cluster_id = "12345"
  id                    = "12345"
}
```

## Schema

### Address

- `kubernetes_cluster_id` (String, Required) The ID of the Kubernetes cluster. Changing it replaces the resource.

### Required

- `id` (String) The ID of the Kubernetes node pool to look up.

### Read-Only

- `id` (String) The node pool's ID, a UUID.
- `name` (String) The node pool's name, unique among the cluster's node pools.
- `server_type` (String) The server type of the workers.
- `node_count` (Number) How many workers the node pool should have, from 0 to 100. The node pools of a cluster can have 100 workers in total. `nodes` lists the workers the node pool has now. While `autoscale` is `true`, the cluster changes `node_count` between `min_nodes` and `max_nodes`.
- `autoscale` (Boolean) Whether the cluster changes the node pool's size for you, between `min_nodes` and `max_nodes`. The cluster adds a worker when a pod has no room, and removes a worker the cluster doesn't need.
- `min_nodes` (Number) The fewest workers the node pool can have while `autoscale` is `true`, or `null` when you haven't set it.
- `max_nodes` (Number) The most workers the node pool can have while `autoscale` is `true`, or `null` when you haven't set it. Workers are billed as servers, so `max_nodes` limits what the node pool can cost.
- `labels` (Map of String) The Kubernetes labels of the workers, as string pairs, or an empty object when there are none.
- `taints` (Attributes List) The Kubernetes taints of the workers, or an empty list when there are none. (see [below for nested schema](#nestedatt--taints))
- `status` (String) The node pool's state. The node pool is ready when the cluster is `running` and every worker of the node pool is `ready`.
  - `active`: The node pool isn't changing size. The node pool's workers can still be joining or being replaced.
  - `scaling`: We're adding or removing workers to reach `node_count`.
  - `deleting`: We're removing the node pool.
  - `destroyed`: The node pool is deleted.
- `status_message` (String) Why the node pool has fewer workers than `node_count`, such as a quota limit, no capacity for the server type in the zone, or a server we couldn't create. `null` again once the node pool reaches `node_count`.
- `nodes_ready` (Number) How many workers of the node pool are `ready`.
- `scaling` (Attributes) How a change of size is going while `status` is `scaling`, or `null` otherwise. (see [below for nested schema](#nestedatt--scaling))
- `nodes` (Attributes List) The node pool's workers. New workers show up at once as `queued`, then go through `provisioning` and `joining` to `ready`. (see [below for nested schema](#nestedatt--nodes))

<a id="nestedatt--taints"></a>
### Nested Schema for `taints`

Read-Only:

- `key` (String) The taint's key.
- `value` (String) The taint's value, or `null` when the taint has none.
- `effect` (String) What the taint does to pods that don't tolerate it, as in Kubernetes. Valid values: `NoSchedule`, `PreferNoSchedule`, `NoExecute`.

<a id="nestedatt--scaling"></a>
### Nested Schema for `scaling`

Read-Only:

- `from` (Number) The number of workers before the change.
- `to` (Number) The `node_count` to reach.
- `started_at` (String (RFC 3339)) When the change started.
- `estimated_ready_at` (String (RFC 3339)) When we expect the change to be done.

<a id="nestedatt--nodes"></a>
### Nested Schema for `nodes`

Read-Only:

- `id` (String) The worker's ID. Use it to recycle or remove the worker.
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
