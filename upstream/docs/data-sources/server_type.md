---
page_title: "betterstack_server_type Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A server size, with its vCPUs, memory, disk and bandwidth, and whether you can order it.
---

# betterstack_server_type (Data Source)

A server size, with its vCPUs, memory, disk and bandwidth, and whether you can order it.

-> The API describes no create/delete for this object, so the data source is its only Terraform surface.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_server_type" "example" {
  id = "AM1"
}
```

## Schema

### Required

- `id` (String) The ID of the server type to look up.

### Read-Only

- `name` (String) The type's name, such as `AM4`. Send it as `server_type` when you create a server.
- `family` (String) The family the type belongs to. `AM` has shared AMD CPUs, `AMD` dedicated AMD CPUs and `AMS` spot servers on AMD CPUs. `IS` has shared Intel CPUs and `ISS` spot servers on Intel CPUs. `M` runs on dedicated Mac hardware and `G` on dedicated servers with GPUs.
- `vcpu` (Number) The number of vCPUs.
- `ram_gb` (Number) The memory in GiB.
- `storage_gb` (Number) The root disk size in GiB. A server rescaled down to this type can keep its larger disk.
- `bandwidth_gbit` (Number) The bandwidth limit in gigabits per second. Each network interface of the server gets this limit in each direction.
- `availability` (String) Whether you can order the type.
  - `global`: You can order the type when the zone has capacity for it.
  - `restricted`: You can order the type when the zone has capacity for it, the same as `global`.
  - `unavailable`: The type is deprecated. A create or a rescale to it is refused with `type_deprecated` and the name of its replacement.
- `replacement` (String) The name of the type to use in place of this deprecated one, or `null` for a type we offer.
