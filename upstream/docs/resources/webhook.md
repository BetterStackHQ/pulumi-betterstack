---
page_title: "betterstack_webhook Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A URL we notify when your resources in this zone change.
---

# betterstack_webhook (Resource)

A URL we notify when your resources in this zone change.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_webhook" "example" {
  name          = "example"
  url           = "https://example.com"
  webhook_types = ["server"]
  team_id       = "t123"
}
```

## Schema

### Required

- `name` (String) The webhook's name.
- `url` (String) The URL we send notifications to. Use an HTTPS URL to protect what the notifications contain. To check that the URL receives notifications, use [Test a webhook](https://betterstack.com/docs/cloud/api/webhooks/test-webhook/).
- `webhook_types` (List of String) The kinds of resources we notify about. Accepts `server`, `snapshot`, `reserved_ip`, `network`, `firewall`, `ssh_key`, `placement_group`, `scheduled_snapshot`, `load_balancer`, `certificate`, `volume`, `volume_snapshot`, `scheduled_volume_snapshot`, `valkey`, `mysql`, `postgres`, `clickhouse`, `kafka` and `object_proxy`. `object_proxy` covers object caches. A notification names its kind in its `object` field.
- `team_id` (String, Forces replacement) The ID of the team that owns the webhook. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/).

### Optional

- `status` (String) Whether we send notifications to the webhook. Defaults to `active`.
  - `active`: We send notifications.
  - `paused`: We send no notifications until you set it back to `active`.

### Read-Only

- `id` (String) The ID of this webhook.
- `id` (String) The webhook's ID, a UUID.
- `failed_deliveries` (Number) The number of notifications in a row that we couldn't deliver. A delivered notification resets the count to `0`.
- `secret` (String, Sensitive) The secret we sign notifications with. Each notification has an `X-Signature` header, `sha256=` followed by the HMAC-SHA256 of the body made with this secret. We create the secret with the webhook, and every response includes it. To print it, declare an output with `sensitive = true` and run `terraform output -raw <name>`.
- `created_at` (String (RFC 3339)) When the webhook was created.
- `updated_at` (String (RFC 3339)) When the webhook was last updated.

-> The servers behind managed services, such as a MySQL instance's nodes, send no notifications.

## Import

Import an existing webhook by its ID.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_webhook.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_webhook.example 12345
```
