---
page_title: "betterstack_load_balancer_type Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A size of load balancer you can order.
---

# betterstack_load_balancer_type (Data Source)

A size of load balancer you can order.

-> The API describes no create/delete for this object, so the data source is its only Terraform surface.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_load_balancer_type" "example" {
  name = "12345"
}
```

## Schema

### Required

- `name` (String) The ID of the load balancer type to look up.

### Read-Only

- `name` (String) The type's name, such as `LB1`. Send it as `type` when you create or rescale a load balancer.
- `max_connections` (Number) The most connections a load balancer of this type accepts at once.
- `max_services` (Number) The most services a load balancer of this type can have.
- `max_targets` (Number) The most targets a load balancer of this type can have. Each server that a target's tag `selector` matches counts toward the limit.
- `max_certificates` (Number) The most different certificates a load balancer of this type can present across its services.
- `availability` (String) Whether you can order the type.
  - `global`: You can order the type.
  - `unavailable`: The type is deprecated. Load balancers that have it keep running, but you can't create or rescale a load balancer to it.
- `replacement` (String) The name of the type to use instead of this deprecated one, or `null` for a type you can order.
