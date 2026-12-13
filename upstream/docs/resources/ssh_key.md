---
page_title: "betterstack_ssh_key Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  An SSH key for the root user of your servers. We add it to a server when the server is created, or later when you attach it.
---

# betterstack_ssh_key (Resource)

An SSH key for the root user of your servers. We add it to a server when the server is created, or later when you attach it.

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
```

## Schema

### Required

- `slug` (String, Forces replacement) The key's name. Must be unique in its team, up to 255 characters long, and start and end with a letter or digit. Dots, hyphens and underscores are allowed in between. A deleted key's `slug` stays taken until the key is removed from every zone.
- `public_key` (String, Forces replacement) One OpenSSH public key, such as the contents of a `.pub` file. Never send a private key. Can't be changed after the key is created.

### Optional

- `metadata` (Map of String, Computed) Your own tags, as string keys and values. At most 10. An update replaces every tag. Set it to an empty object to remove them all.
- `server_ids` (Set of String, Computed) The IDs of the servers to add the new key to, at most 100, in any zone. Only running servers get the key. The key is created even when a server can't get it. Better Stack never returns it, so Terraform keeps the value you set.
- `team_id` (String, Forces replacement) The ID of the team that owns the key. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/). Defaults to the provider's `team_id`. Required when the provider has none.

### Read-Only

- `id` (String) The ID of this SSH key.
- `key_type` (String) The type of the key, such as `ssh-ed25519`. A server accepts the key only when its image lists the type in `ssh_key_types`.
- `created_at` (String (RFC 3339)) When the key was created.
- `updated_at` (String (RFC 3339)) When the key was last updated.

-> Every zone has the same SSH keys. A key you create in one zone is copied to every zone, and a key you delete is removed from every zone. Attach and detach change only the servers of the zone you call.

-> A `slug` is unique in its team. When more than one of your teams has a key with the same `slug`, send `team_id` to get, update, delete, attach or detach it.

## Import

Import an existing SSH key by its ID.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_ssh_key.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_ssh_key.example 12345
```
