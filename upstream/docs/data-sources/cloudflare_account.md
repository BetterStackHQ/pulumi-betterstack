---
page_title: "betterstack_cloudflare_account Data Source - terraform-provider-betterstack"
subcategory: "Cloud availability zones"
description: |-
  A Cloudflare account connected to your team. When you create a server with `cloudflare_records`, we add the DNS records in the account's zones.
---

# betterstack_cloudflare_account (Data Source)

A Cloudflare account connected to your team. When you create a server with `cloudflare_records`, we add the DNS records in the account's zones.

-> The API describes no create/delete for this object, so the data source is its only Terraform surface.

## Example Usage

```terraform
data "betterstack_cloudflare_account" "example" {
  name    = "Acme"
  team_id = "t123"
}
```

## Schema

### Lookup

Set `id`, or filter attributes matching exactly one record.

- `id` (String) Look up by id.
- `name` (String) The account's name.
- `team_id` (String) The ID of the team the account is connected to, such as `t123`.

### Read-Only

- `id` (String) The Cloudflare account ID, such as `023e105f4ecef8ad9ca31a8372d0c353`. Send it as `cloudflare_account_id` in a server's `cloudflare_records`.
- `primary` (Boolean) Whether the account is your team's primary Cloudflare account. The web app picks the primary account first when you add DNS records to a new server. A team with connected accounts has one primary account.
- `available` (Boolean) Whether we can add DNS records in the account. An account is unavailable when Cloudflare no longer grants access to it. Connect the account again in [Better Stack → Integrations → Cloudflare](https://cloud.betterstack.com/team/t0/integrations/cloudflare).
