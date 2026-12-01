---
page_title: "betterstack_ssh_key Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  An SSH key for the root user of your servers. We add it to a server when the server is created, or later when you attach it.
---

# betterstack_ssh_key (Data Source)

An SSH key for the root user of your servers. We add it to a server when the server is created, or later when you attach it.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_ssh_key" "example" {
  id = "12345"
}
```

## Schema

### Required

- `id` (String) The ID of the SSH key to look up.

### Read-Only

- `slug` (String) The key's name, unique in its team. The name is up to 255 characters long and starts and ends with a letter or digit. Dots, hyphens and underscores are allowed in between. A deleted key's slug stays taken until the key is removed from every zone.
- `public_key` (String) Exactly one OpenSSH public key. Never send a private key. The CLI can read it from a file or from standard input, or import it from GitHub. The public key can't be changed after the key is created.
- `server_ids` (Set of String) The IDs of the servers to add the new key to, at most 100, in any zone. Only running servers get the key, and the key is created even when a server can't get it.
- `created_at` (String (RFC 3339)) When the key was created.
- `updated_at` (String (RFC 3339)) When the key was last updated.
- `team_id` (String) The ID of the team that owns the key. `betterstack team list` shows it.
- `metadata` (Dynamic) Your tags, as an object of string keys and values, at most 10.
