---
page_title: "betterstack_kubernetes_cluster Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A managed Kubernetes cluster, with a control plane and groups of workers in `node_pools`. The control plane runs on a single server.
---

# betterstack_kubernetes_cluster (Resource)

A managed Kubernetes cluster, with a control plane and groups of workers in `node_pools`. The control plane runs on a single server.

~> Destroying a Kubernetes cluster deletes its data for good, so `deletion_protection` is on by default: Terraform refuses to destroy or replace it until you set `deletion_protection = false` and apply.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_kubernetes_cluster" "example" {
  name    = "bookstore-k8s"
  team_id = "t123"
}
```

## Schema

### Required

- `name` (String) The cluster's name, up to 255 characters. Must be unique among your organization's clusters that aren't `failed` or `destroyed`.

### Optional

- `deletion_protection` (Boolean) Whether destroying or replacing this kubernetes cluster is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.
- `version` (String, Computed) The Kubernetes version as major and minor number, such as `1.36`. Defaults to the newest version. Get the versions via [List Kubernetes versions](https://betterstack.com/docs/cloud/api/kubernetes-versions/list-kubernetes-versions/).
- `api_allowed_cidrs` (List of String) The IP ranges allowed to reach the cluster's Kubernetes API, as 1 to 50 IPv4 or IPv6 CIDRs. Responses show the current ranges under `endpoint`. Defaults to `["0.0.0.0/0", "::/0"]`. Better Stack never returns it, so Terraform keeps the value you set.
- `pod_cidr` (String, Forces replacement) The IPv4 range for pods. Can't overlap `service_cidr`, a network you attach, or `100.89.94.0/24`, which we use for the cluster. Defaults to `10.42.0.0/16`.
- `service_cidr` (String, Forces replacement) The IPv4 range for Kubernetes services. Can't overlap `pod_cidr`, a network you attach, or `100.89.94.0/24`, which we use for the cluster. Defaults to `10.43.0.0/16`.
- `network_ids` (Set of String, Computed) The IDs of the private networks attached to the cluster. The list is empty while the cluster has no workers. Must be networks of the cluster's team.
- `firewall_ids` (Set of String, Computed) The IDs of the firewalls attached to the workers. The list is empty while the cluster has no workers.
- `team_id` (String, Forces replacement) The ID of the team that owns the cluster. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/). Defaults to the provider's `team_id`. Required when the provider has none.
- `metadata` (Map of String, Computed) Your own tags, as string keys and values. At most 10. An update replaces every tag. The keys `kubernetes-cluster`, `kubernetes-node-pool` and `kubernetes-service-uid` are reserved for Better Stack and can't be set.

### Read-Only

- `id` (String) The ID of this Kubernetes cluster.
- `id` (String) The cluster's ID, a UUID.
- `patch_version` (String) The exact Kubernetes build we installed for `version`, such as `v1.37.2+k3s1`.
- `available_versions` (List of String) The versions you can upgrade the cluster to now. Holds the next minor version once we offer it.
- `status` (String) The state of the cluster's control plane. The cluster is ready when it's `running` and every node pool has `node_count` workers that are all `ready`.
  - `provisioning`: We're creating the control plane and the workers.
  - `running`: The control plane works. Check `node_pools` to see whether the workers are ready.
  - `degraded`: The control plane or some workers aren't healthy. `status_message` says which.
  - `upgrading`: We're upgrading the control plane and then the workers.
  - `restoring`: We're restoring the control plane from a snapshot.
  - `failed`: We couldn't create the cluster. `status_message` says why.
  - `destroyed`: The cluster is deleted.
- `status_message` (String) What went wrong while creating, scaling or running the cluster, or `null`.
- `endpoint` (Attributes) Where to reach the cluster's Kubernetes API, and from which IP ranges. (see [below for nested schema](#nestedatt--endpoint))
- `nodes_ready` (Number) How many workers were ready when we last checked.
- `nodes_total` (Number) How many workers the cluster has now. Each node pool's `node_count` says how many it should have.
- `node_pools` (Attributes List) The cluster's node pools, each with its workers. Deleted node pools aren't listed. (see [below for nested schema](#nestedatt--node_pools))
- `autoscaler` (Attributes) The state of autoscaling for the cluster. To turn autoscaling on, set `autoscale`, `min_nodes` and `max_nodes` on a node pool. (see [below for nested schema](#nestedatt--autoscaler))
- `kubeconfig_rotated_at` (String (RFC 3339)) When the admin credentials of the kubeconfig were first issued or last rotated, or `null` before they're issued.
- `latest_snapshot_at` (String (RFC 3339)) When the newest `available` snapshot of the control plane was created, or `null` when there is none.
- `created_at` (String (RFC 3339)) When the cluster was created.
- `updated_at` (String (RFC 3339)) When the cluster was last updated.

<a id="nestedatt--endpoint"></a>
### Nested Schema for `endpoint`

Optional:

- `hostname` (String) The host name of the Kubernetes API.
- `port` (Number) The port of the Kubernetes API, always `6443`.
- `api_allowed_cidrs` (List of String) The IP ranges allowed to reach the cluster's Kubernetes API, as 1 to 50 IPv4 or IPv6 CIDRs.

<a id="nestedatt--node_pools"></a>
### Nested Schema for `node_pools`

Optional:

- `id` (String) The node pool's ID, a UUID.
- `name` (String) The node pool's name.
- `server_type` (String) The server type of the workers.
- `node_count` (Number) How many workers the node pool should have.
- `autoscale` (Boolean) Whether the cluster changes the node pool's size for you, between `min_nodes` and `max_nodes`.
- `min_nodes` (Number) The fewest workers the node pool can have while `autoscale` is `true`, or `null` when you haven't set it.
- `max_nodes` (Number) The most workers the node pool can have while `autoscale` is `true`, or `null` when you haven't set it.
- `labels` (String) The Kubernetes labels of the workers, as string pairs. Written as JSON, with jsonencode().
- `taints` (Attributes List) The Kubernetes taints of the workers. (see [below for nested schema](#nestedatt--node_pools--taints))
- `status` (String) The node pool's state. A node pool that's `active` can still have workers that aren't ready. Valid values: `active`, `scaling`, `deleting`, `destroyed`.
- `status_message` (String) Why the node pool has fewer workers than `node_count`, or `null`.
- `nodes_ready` (Number) How many workers of the node pool are `ready`.
- `scaling` (Attributes) How a change of size is going while the node pool is `scaling`, or `null` otherwise. (see [below for nested schema](#nestedatt--node_pools--scaling))
- `nodes` (Attributes List) The node pool's workers. (see [below for nested schema](#nestedatt--node_pools--nodes))

<a id="nestedatt--node_pools--taints"></a>
### Nested Schema for `node_pools.taints`

Required:

- `key` (String) The taint's key.
- `effect` (String) What the taint does to pods that don't tolerate it, as in Kubernetes. Valid values: `NoSchedule`, `PreferNoSchedule`, `NoExecute`.

Optional:

- `value` (String) The taint's value, or `null` when the taint has none.

<a id="nestedatt--node_pools--scaling"></a>
### Nested Schema for `node_pools.scaling`

Optional:

- `from` (Number) The number of workers before the change.
- `to` (Number) The `node_count` to reach.
- `started_at` (String (RFC 3339)) When the change started.
- `estimated_ready_at` (String (RFC 3339)) When we expect the change to be done.

<a id="nestedatt--node_pools--nodes"></a>
### Nested Schema for `node_pools.nodes`

Optional:

- `id` (String) The worker's ID.
- `name` (String) The worker's name in Kubernetes.
- `server_id` (String) The ID of the server that runs the worker, or `null` while the worker is `queued`.
- `status` (String) The worker's state. Valid values: `queued`, `provisioning`, `joining`, `ready`, `not_ready`, `draining`, `replacing`, `destroyed`.
- `version` (String) The Kubernetes version the worker reports.
- `last_seen_at` (String (RFC 3339)) When we last saw the worker ready.

<a id="nestedatt--autoscaler"></a>
### Nested Schema for `autoscaler`

Optional:

- `status` (String) What autoscaling is doing for the cluster.
  - `off`: No node pool of the cluster has `autoscale` on.
  - `active`: The cluster adds and removes workers in each node pool that has `autoscale` on.
  - `paused`: Autoscaling is on hold while we create, upgrade, update or restore the cluster, or while we have a lock on one of its servers. Each node pool keeps its size.
  - `unavailable`: Autoscaling stopped working, and we're repairing it. Each node pool keeps its size.
- `last_seen_at` (String (RFC 3339)) When autoscaling last worked, or `null` when it hasn't worked yet.

-> The cluster's workers show up in your server list, but the cluster manages them. Change how many workers there are via [Update a Kubernetes node pool](https://betterstack.com/docs/cloud/api/kubernetes-node-pools/update-kubernetes-node-pool/), and replace a worker via [Replace a Kubernetes worker](https://betterstack.com/docs/cloud/api/kubernetes-node-pools/recycle-kubernetes-node-pool/). Each node pool uses one server type. Get the types via [List server types](https://betterstack.com/docs/cloud/api/server-types/list-server-types/).

## Import

Import an existing Kubernetes cluster by its ID. Get the ID from the [`betterstack_kubernetes_cluster` data source](../data-sources/kubernetes_cluster.md), which finds it by `name`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_kubernetes_cluster.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_kubernetes_cluster.example 12345
```
