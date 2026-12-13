---
page_title: "betterstack_webhook Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A URL we notify when your resources in this zone change.
---

# betterstack_webhook (Data Source)

A URL we notify when your resources in this zone change.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_webhook" "example" {
  id = "12345"
}
```

## Schema

### Required

- `id` (String) The ID of the webhook to look up.

### Read-Only

- `id` (String) The webhook's ID, a UUID.
- `name` (String) The webhook's name.
- `url` (String) The URL we send notifications to.
- `webhook_types` (List of String) The kinds of resources we notify about. Accepts `server`, `snapshot`, `reserved_ip`, `network`, `firewall`, `ssh_key`, `placement_group`, `scheduled_snapshot`, `load_balancer`, `certificate`, `volume`, `volume_snapshot`, `scheduled_volume_snapshot`, `valkey`, `mysql`, `postgres`, `clickhouse`, `kafka`, `object_proxy`, `sandbox`, `sandbox_snapshot` and `sandbox_secret`. `object_proxy` covers object caches. A notification names its kind in its `object` field.
- `status` (String) Whether we send notifications to the webhook.
  - `active`: We send notifications.
  - `paused`: We send no notifications until you set it back to `active`.
- `failed_deliveries` (Number) The number of notifications in a row that we couldn't deliver. A delivered notification resets the count to `0`.
- `secret` (String, Sensitive) The secret we sign notifications with. Each notification has an `X-Signature` header, `sha256=` followed by the HMAC-SHA256 of the body made with this secret. We create the secret with the webhook, and every response includes it.
- `created_at` (String (RFC 3339)) When the webhook was created.
- `updated_at` (String (RFC 3339)) When the webhook was last updated.
- `team_id` (String) The ID of the team that owns the webhook. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/).
