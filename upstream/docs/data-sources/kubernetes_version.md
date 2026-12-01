---
page_title: "betterstack_kubernetes_version Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A Kubernetes minor version you can run a cluster on, and the exact build we install for it.
---

# betterstack_kubernetes_version (Data Source)

A Kubernetes minor version you can run a cluster on, and the exact build we install for it.

-> The API describes no create/delete for this object, so the data source is its only Terraform surface.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_kubernetes_version" "example" {
  version = "1.37"
}
```

## Schema

### Required

- `version` (String) The ID of the Kubernetes version to look up.

### Read-Only

- `version` (String) The Kubernetes minor version, such as `1.37`. Send it as `version` when you create a cluster.
- `build` (String) The exact Kubernetes build we install for this version, such as `v1.37.2+k3s1`.
- `latest` (Boolean) Whether a new cluster gets this version when you leave out `version`.
