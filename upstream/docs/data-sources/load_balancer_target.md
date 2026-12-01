---
page_title: "betterstack_load_balancer_target Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A server, or every server with a set of tags, that a load balancer sends traffic to.
---

# betterstack_load_balancer_target (Data Source)

A server, or every server with a set of tags, that a load balancer sends traffic to.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_load_balancer_target" "example" {
  load_balancer_id = "12345"
  id               = "12345"
}
```

## Schema

### Address

- `load_balancer_id` (String, Required) The ID of the parent this load balancer belongs to. Changing it replaces the resource.

### Required

- `id` (String) The ID of the load balancer target to look up.

### Read-Only

- `id` (String) The target's ID.
- `type` (String) What the target points at.
  - `server`: One server. Send `server_id` and leave out `selector`.
  - `label_selector`: Every server whose metadata matches `selector`. Send `selector` and leave out `server_id`.
- `server_id` (String) The ID of the server to send traffic to.
- `selector` (Dynamic) The tags a server must have to receive traffic, as string pairs. A server must have every pair.
- `use_private_ip` (Boolean) Whether to send traffic to the servers' private IP on a network they share with the load balancer, instead of their public IP.
- `created_at` (String (RFC 3339)) When the target was added.
- `updated_at` (String (RFC 3339)) When the target was last updated.
