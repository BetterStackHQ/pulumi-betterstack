---
page_title: "betterstack_kubernetes_scheduled_snapshot Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A schedule that creates snapshots of a Kubernetes cluster's control plane.
---

# betterstack_kubernetes_scheduled_snapshot (Resource)

A schedule that creates snapshots of a Kubernetes cluster's control plane.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_kubernetes_cluster" "example" {
  name    = "example"
  team_id = "t123"
}

resource "betterstack_kubernetes_scheduled_snapshot" "example" {
  kubernetes_cluster_id = betterstack_kubernetes_cluster.example.id
  frequency             = "hourly"
}
```

## Schema

### Address

This object lives under a parent collection, so its parent is part of its address.

- `kubernetes_cluster_id` (String, Required) The ID of the parent this kubernetes cluster belongs to. Changing it replaces the resource.

### Required

- `frequency` (String) How often to create a snapshot. A monthly schedule runs on the same day each month. Valid values: `hourly`, `daily`, `weekly`, `monthly`.

### Read-Only

- `id` (String) The ID of this Kubernetes scheduled snapshot.
- `id` (String) The schedule's ID, a UUID.
- `server_id` (String) The ID of the server that runs the cluster's control plane.
- `last_run_at` (String (RFC 3339)) When the schedule last created a snapshot, or `null` until the schedule first runs.
- `created_at` (String (RFC 3339)) When the schedule was created.
- `updated_at` (String (RFC 3339)) When the schedule was last updated.

-> Deleting the cluster deletes its schedules.

## Import

Import an existing Kubernetes scheduled snapshot by its ID as `kubernetes_cluster_id/id`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_kubernetes_scheduled_snapshot.example
  id = "<kubernetes_cluster_id>/12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_kubernetes_scheduled_snapshot.example <kubernetes_cluster_id>/12345
```
