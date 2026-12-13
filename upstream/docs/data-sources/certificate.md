---
page_title: "betterstack_certificate Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A TLS certificate for the `https` services of your load balancers. You either upload the certificate, or we issue and renew it with Let's Encrypt. A certificate works in every availability zone.
---

# betterstack_certificate (Data Source)

A TLS certificate for the `https` services of your load balancers. You either upload the certificate, or we issue and renew it with Let's Encrypt. A certificate works in every availability zone.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_certificate" "example" {
  certificate_type = "managed"
}
```

## Schema

### Lookup

Set `id`, or filter attributes matching exactly one record.

- `id` (String) Look up by id.
- `name` (String) The certificate's name.
- `certificate_type` (String) Whether you upload the certificate or we issue it.
  - `uploaded`: You upload the certificate. Send `certificate` and `private_key`.
  - `managed`: We issue and renew the certificate with Let's Encrypt. Send `domain_names`.
- `status` (String) Whether the certificate is ready.
  - `pending`: We haven't issued the certificate yet.
  - `issued`: The certificate is ready. An uploaded certificate starts in this state.
  - `failed`: We couldn't issue the certificate. `status_message` says why, and we try again every day.

### Read-Only

- `id` (String) The certificate's ID, a UUID.
- `status_message` (String) Why the certificate isn't issued yet, or why issuing it failed.
- `domain_names` (List of String) The domains the certificate covers, from 1 to 100. A managed certificate requires them and can't use wildcard domains. An uploaded certificate gets its domains from the certificate itself.
- `certificate` (String) The certificate chain in PEM format, with the certificate first. An uploaded certificate requires it. A managed certificate has none until we issue it.
- `private_key` (String, Sensitive) The certificate's private key in PEM format, without a passphrase. An uploaded certificate requires a private key. The key isn't returned after it's saved.
- `fingerprint` (String) The certificate's SHA-256 fingerprint.
- `not_valid_before` (String (RFC 3339)) When the certificate becomes valid.
- `not_valid_after` (String (RFC 3339)) When the certificate expires.
- `last_issued_at` (String (RFC 3339)) When we last issued or renewed a managed certificate. Always `null` for an uploaded certificate.
- `created_at` (String (RFC 3339)) When the certificate was created.
- `updated_at` (String (RFC 3339)) When the certificate was last changed.
- `team_id` (String) The ID of the team that owns the certificate. Get the team ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/).
- `metadata` (Map of String) Your own tags, as string keys and values. At most 10.
