---
page_title: "betterstack_object_cache Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  An S3-compatible cache in front of your buckets at another storage provider. The object cache serves reads from fast local disks and passes writes on to the original buckets.
---

# betterstack_object_cache (Resource)

An S3-compatible cache in front of your buckets at another storage provider. The object cache serves reads from fast local disks and passes writes on to the original buckets.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_object_cache" "example" {
  team_id = "t123"
  name    = "my-cache"
  type    = "OP100"
  buckets = [{ origin_endpoint = "https://s3.us-west-2.amazonaws.com", origin_bucket = "my-bucket", origin_access_key_id = "your-access-key-id", origin_secret_access_key = "your-secret-access-key" }]
}
```

## Schema

### Required

- `name` (String) The object cache's name, at most 255 characters. Must be unique among your organization's object caches that aren't `failed` or `destroyed`.
- `type` (String) The object cache's type, such as `OP100`.
- `buckets` (Attributes List) The buckets to serve, from 1 to 20. Each bucket maps a bucket name to a bucket at your storage provider, with its keys. We never return the keys. (see [below for nested schema](#nestedatt--buckets))

### Optional

- `eviction_policy` (String) Which cached objects we remove first when the cache is full. Defaults to `least_frequently_used`.
  - `least_frequently_used`: Removes the objects read least often, so a frequently read object survives a flood of one-off reads.
  - `least_recently_used`: Removes the objects read longest ago, which suits workloads that scan through data.
- `max_capacity_gb` (Number, Computed) The cache space to use, in GB, from 10 to `usable_cache_gb`.
- `cache_ttl_seconds` (Number) How long we keep an object in the cache, in seconds, from 60 to 2592000. Defaults to `86400`.
- `listing_cache_ttl_seconds` (Number) How long we keep a bucket listing in the cache, in seconds, from 0 to 86400. `0` turns listing caching off. Defaults to `0`.
- `fsync` (Boolean) Whether a write waits until your storage provider has stored the object. With `false`, a write is confirmed once the object cache has saved it to its own disk, and the object is uploaded to your storage provider later. Defaults to `true`.
- `metadata` (Map of String, Computed) Your own tags, as string keys and values. At most 10. An update replaces every tag.
- `public_access` (Boolean) Whether the object cache also has a public HTTPS endpoint. A change applies shortly after the response. Defaults to `false`.
- `public_ipv4` (Boolean, Forces replacement) Whether the object cache has a public IPv4 address. Can't be changed after the object cache is created. Defaults to `false`.
- `placement_group_id` (String, Forces replacement) The ID of your placement group the object cache was created in, or `null` when the object cache is in none. Can't be changed after the object cache is created.
- `network_ids` (Set of String, Computed) The IDs of the networks attached to the object cache.
- `firewall_ids` (Set of String, Computed) The ID of a firewall to attach to the object cache, at most one. Responses don't include it. Better Stack never returns it, so Terraform keeps the value you set.
- `term` (String) The billing term. A change applies at once, from `monthly` to `annual` or back. Billing ends the current term and starts the new one. Defaults to `monthly`.
  - `monthly`: Billed each month.
  - `annual`: Paid for a year at a time.
- `team_id` (String, Forces replacement) The ID of the team that owns the object cache. Defaults to the provider's `team_id`. Required when the provider has none. Can't be changed after the object cache is created.

### Read-Only

- `id` (String) The ID of this object cache.
- `id` (String) The object cache's ID, a UUID.
- `usable_cache_gb` (Number) The cache space of the object cache's type, in GB.
- `status` (String) The object cache's state.
  - `provisioning`: We're starting the object cache.
  - `running`: The object cache is ready.
  - `degraded`: Part of the object cache isn't working. `status_message` says why. An original bucket that is down leaves the object cache `running`.
  - `rescaling`: We're changing the object cache's type. The rescale is done when the object cache is `running` with the new `type`. When the object cache turns `degraded`, the rescale didn't finish.
  - `failed`: We couldn't create the object cache. `status_message` says why. Create a new one instead.
  - `destroyed`: The object cache is deleted.
- `status_message` (String) Why the object cache failed or is `degraded`, or `null` when there's nothing to report.
- `cache_used_gb` (Number) The cache space in use, in GB.
- `config_applied_at` (String (RFC 3339)) When the object cache last applied its settings. An update is in effect once `config_applied_at` is later than the update. `null` until the settings are first applied.
- `endpoints` (Attributes) Where S3 clients connect. Clients must use path-style addressing and sign requests with SigV4. (see [below for nested schema](#nestedatt--endpoints))
- `created_at` (String (RFC 3339)) When the object cache was created.
- `updated_at` (String (RFC 3339)) When the object cache was last updated.

<a id="nestedatt--buckets"></a>
### Nested Schema for `buckets`

Required:

- `origin_endpoint` (String) The HTTPS URL of your storage provider's S3 endpoint, such as `https://s3.eu-central-1.amazonaws.com`. Must use a hostname, not an IP address. Can't have credentials, a path, a query or a fragment.
- `origin_bucket` (String) The name of the bucket at your storage provider, at most 255 characters.
- `origin_access_key_id` (String) The access key ID for your storage provider.
- `origin_secret_access_key` (String) The secret key for your storage provider.

Optional:

- `name` (String) The bucket name clients use with the object cache, 3–63 lowercase letters, digits, dots and hyphens, starting and ending with a letter or digit. Must be unique in the object cache. Defaults to `origin_bucket`.
- `origin_prefix` (String) A folder in the bucket at your storage provider to serve as the whole bucket, such as `tenant-a/`. Clients see only the objects under it. Leave it out to serve the whole bucket.
- `origin_region` (String) The region of your storage provider, such as `us-east-1` or `auto`. Defaults to `us-east-1`.
- `origin_force_path_style` (Boolean) Whether we send the bucket name in the URL path to your storage provider, instead of in the hostname. Defaults to `true`.

<a id="nestedatt--endpoints"></a>
### Nested Schema for `endpoints`

Optional:

- `private` (Attributes List) An HTTP endpoint in each attached network. (see [below for nested schema](#nestedatt--endpoints--private))
- `public` (Attributes) The public HTTPS endpoint, or `null` when `public_access` is `false`. (see [below for nested schema](#nestedatt--endpoints--public))

<a id="nestedatt--endpoints--private"></a>
### Nested Schema for `endpoints.private`

Optional:

- `network_id` (String) The ID of the network.
- `ip_address` (String) The object cache's IP address in that network.
- `url` (String) The endpoint's HTTP URL.

<a id="nestedatt--endpoints--public"></a>
### Nested Schema for `endpoints.public`

Optional:

- `hostname` (String) The public hostname.
- `url` (String) The endpoint's HTTPS URL.
- `records` (List of String) The DNS records the hostname has, `AAAA`, and also `A` when `public_ipv4` is `true`.

## Import

Import an existing object cache by its ID. Get the ID from the [`betterstack_object_cache` data source](../data-sources/object_cache.md), which finds it by `name`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_object_cache.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_object_cache.example 12345
```
