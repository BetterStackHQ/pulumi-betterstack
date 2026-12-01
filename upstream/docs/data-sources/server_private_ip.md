---
page_title: "betterstack_server_private_ip Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A private IP of a server in one of its private networks.
---

# betterstack_server_private_ip (Data Source)

A private IP of a server in one of its private networks.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_server_private_ip" "example" {
  server_id = "12345"
  id        = "12345"
}
```

## Schema

### Address

- `server_id` (String, Required) The ID of the server that has the address. Changing it replaces the resource.

### Required

- `id` (String) The ID of the server private IP to look up.

### Read-Only

- `id` (String) The ID of the private IP on the server, a UUID.
- `network_id` (String) The ID of the private network the address is in.
- `ip_address` (String) The private IP address.
- `created_at` (String (RFC 3339)) When the address was assigned.
- `updated_at` (String (RFC 3339)) When the private IP was last updated.
