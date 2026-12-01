---
page_title: "betterstack_load_balancer_target Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A server, or every server with a set of tags, that a load balancer sends traffic to.
---

# betterstack_load_balancer_target (Resource)

A server, or every server with a set of tags, that a load balancer sends traffic to.

~> Better Stack can't update a load balancer target in place, so changing any argument replaces it.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_load_balancer" "example" {
  name    = "example"
  type    = "LB1"
  team_id = "t123"
}

resource "betterstack_load_balancer_target" "example" {
  load_balancer_id = betterstack_load_balancer.example.id
  type             = "label_selector"
  selector         = { role = "web" }
}
```

## Schema

### Address

This object lives under a parent collection, so its parent is part of its address.

- `load_balancer_id` (String, Required) The ID of the parent this load balancer belongs to. Changing it replaces the resource.

### Required

- `type` (String, Forces replacement) What the target points at.
  - `server`: One server. Send `server_id` and leave out `selector`.
  - `label_selector`: Every server whose metadata matches `selector`. Send `selector` and leave out `server_id`.

### Optional

- `server_id` (String, Forces replacement) The ID of the server to send traffic to. The server must be in the load balancer's team. A load balancer can have each server as a target once.
- `selector` (Dynamic, Forces replacement) The tags a server must have to receive traffic, as string pairs. A server must have every pair. Keys and values can't be empty.
- `use_private_ip` (Boolean, Forces replacement) Whether to send traffic to the servers' private IP on a network they share with the load balancer, instead of their public IP. Defaults to `false`.

### Read-Only

- `id` (String) The ID of this load balancer target.
- `id` (String) The target's ID.
- `created_at` (String (RFC 3339)) When the target was added.
- `updated_at` (String (RFC 3339)) When the target was last updated.

## Import

Import an existing load balancer target by its ID as `load_balancer_id/id`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_load_balancer_target.example
  id = "<load_balancer_id>/12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_load_balancer_target.example <load_balancer_id>/12345
```
