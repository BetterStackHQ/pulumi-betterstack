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

- `slug` (String) The key's name. Must be unique in its team, up to 255 characters long, and start and end with a letter or digit. Dots, hyphens and underscores are allowed in between. A deleted key's `slug` stays taken until the key is removed from every zone.
- `public_key` (String) One OpenSSH public key, such as the contents of a `.pub` file. Never send a private key.
- `key_type` (String) The type of the key, such as `ssh-ed25519`, which is the first word of `public_key`. A server accepts the key only when its image lists the type in `ssh_key_types`.
- `server_ids` (Set of String) The IDs of the servers to add the new key to, at most 100, in any zone. Only running servers get the key. The key is created even when a server can't get it.
- `created_at` (String (RFC 3339)) When the key was created.
- `updated_at` (String (RFC 3339)) When the key was last updated.
- `team_id` (String) The ID of the team that owns the key. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/).
- `metadata` (Dynamic) Your own tags, as string keys and values. At most 10.
