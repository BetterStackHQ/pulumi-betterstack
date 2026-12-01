---
page_title: "betterstack_kubernetes_scheduled_snapshot Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A schedule that creates snapshots of a Kubernetes cluster's control plane.
---

# betterstack_kubernetes_scheduled_snapshot (Data Source)

A schedule that creates snapshots of a Kubernetes cluster's control plane.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_kubernetes_scheduled_snapshot" "example" {
  kubernetes_cluster_id = "12345"
  id                    = "12345"
}
```

## Schema

### Address

- `kubernetes_cluster_id` (String, Required) The ID of the parent this kubernetes cluster belongs to. Changing it replaces the resource.

### Required

- `id` (String) The ID of the Kubernetes scheduled snapshot to look up.

### Read-Only

- `id` (String) The schedule's ID, a UUID.
- `server_id` (String) The ID of the server that runs the cluster's control plane.
- `frequency` (String) How often to create a snapshot. A monthly schedule runs on the same day each month. Valid values: `hourly`, `daily`, `weekly`, `monthly`.
- `last_run_at` (String (RFC 3339)) When the schedule last created a snapshot, or `null` until the schedule first runs.
- `created_at` (String (RFC 3339)) When the schedule was created.
- `updated_at` (String (RFC 3339)) When the schedule was last updated.
