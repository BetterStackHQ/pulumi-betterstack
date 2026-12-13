---
page_title: "betterstack_certificate Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A TLS certificate for the `https` services of your load balancers. You either upload the certificate, or we issue and renew it with Let's Encrypt. A certificate works in every availability zone.
---

# betterstack_certificate (Resource)

A TLS certificate for the `https` services of your load balancers. You either upload the certificate, or we issue and renew it with Let's Encrypt. A certificate works in every availability zone.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_certificate" "example" {
  team_id          = "t123"
  name             = "example"
  certificate_type = "managed"
  domain_names     = ["example.com"]
}
```

## Schema

### Required

- `name` (String) The certificate's name.

### Optional

- `certificate_type` (String, Forces replacement) Whether you upload the certificate or we issue it. Defaults to `uploaded`.
  - `uploaded`: You upload the certificate. Send `certificate` and `private_key`.
  - `managed`: We issue and renew the certificate with Let's Encrypt. Send `domain_names`.
- `domain_names` (List of String, Forces replacement) The domains the certificate covers, from 1 to 100. A managed certificate requires them and can't use wildcard domains. An uploaded certificate gets its domains from the certificate itself.
- `certificate` (String, Forces replacement) The certificate chain in PEM format, with the certificate first. An uploaded certificate requires it. A managed certificate has none until we issue it.
- `metadata` (Map of String, Computed) Your own tags, as string keys and values. At most 10. An update replaces every tag. Set it to an empty object to remove them all.
- `private_key` (String, Sensitive, Forces replacement) The certificate's private key in PEM format, without a passphrase. An uploaded certificate requires a private key. The key isn't returned after it's saved. Better Stack never returns it, so Terraform keeps the value you set.
- `team_id` (String, Forces replacement) The ID of the team that owns the certificate. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/). Defaults to the provider's `team_id`. Required when the provider has none.

### Read-Only

- `id` (String) The ID of this certificate.
- `id` (String) The certificate's ID, a UUID.
- `status` (String) Whether the certificate is ready.
  - `pending`: We haven't issued the certificate yet.
  - `issued`: The certificate is ready. An uploaded certificate starts in this state.
  - `failed`: We couldn't issue the certificate. `status_message` says why, and we try again every day.
- `status_message` (String) Why the certificate isn't issued yet, or why issuing it failed.
- `fingerprint` (String) The certificate's SHA-256 fingerprint.
- `not_valid_before` (String (RFC 3339)) When the certificate becomes valid.
- `not_valid_after` (String (RFC 3339)) When the certificate expires.
- `last_issued_at` (String (RFC 3339)) When we last issued or renewed a managed certificate. Always `null` for an uploaded certificate.
- `created_at` (String (RFC 3339)) When the certificate was created.
- `updated_at` (String (RFC 3339)) When the certificate was last changed.

## Import

Import an existing certificate by its ID. Get the ID from the [`betterstack_certificate` data source](../data-sources/certificate.md), which finds it by `name`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_certificate.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_certificate.example 12345
```
