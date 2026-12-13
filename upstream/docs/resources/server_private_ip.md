---
page_title: "betterstack_server_private_ip Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A private IP of a server in one of its private networks.
---

# betterstack_server_private_ip (Resource)

A private IP of a server in one of its private networks.

~> Better Stack can't update a server private IP in place, so changing any argument replaces it.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_ssh_key" "example" {
  slug       = "my-laptop"
  public_key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIEF0uIiLF54lpavoiG7O95cChLJ80vbi0Nh08Kf3+G/a me@example.com"
  team_id    = "t123"
}

resource "betterstack_network" "example" {
  name             = "internal"
  ip_prefix        = "10.0.0.0"
  ip_prefix_length = 16
  team_id          = "t123"
}

resource "betterstack_server" "example" {
  team_id     = "t123"
  name        = "web-1"
  server_type = "AM1"
  image       = "ubuntu-26-04"
  ssh_keys    = [betterstack_ssh_key.example.slug]
  network_ids = [betterstack_network.example.id]
}

resource "betterstack_server_private_ip" "example" {
  server_id  = betterstack_server.example.id
  network_id = betterstack_network.example.id
}
```

## Schema

### Address

This object lives under a parent collection, so its parent is part of its address.

- `server_id` (String, Required) The ID of the server that has the address. Changing it replaces the resource.

### Required

- `network_id` (String, Forces replacement) The ID of the private network the address is in. The server must already be attached to the network.

### Optional

- `ip_address` (String, Forces replacement) The private IP address. Must be in the network's IP range. Leave it out to get the next free address.

### Read-Only

- `id` (String) The ID of this server private IP.
- `id` (String) The ID of the private IP on the server, a UUID.
- `created_at` (String (RFC 3339)) When the address was assigned.
- `updated_at` (String (RFC 3339)) When the private IP was last updated.

## Import

Import an existing server private IP by its ID as `server_id/id`. Get the ID via [List server private IPs](https://betterstack.com/docs/cloud/api/server-private-ips/list-server-private-ips/).

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_server_private_ip.example
  id = "<server_id>/12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_server_private_ip.example <server_id>/12345
```
