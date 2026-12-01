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

- `name` (String) The object cache's name, at most 255 characters.
- `type` (String) The object cache's type, such as `OP100`.
- `buckets` (Attributes List) The buckets to serve, from 1 to 20. Each maps a bucket name to a bucket at your storage provider and its keys. We never return the keys. (see [below for nested schema](#nestedatt--buckets))
- `team_id` (String, Forces replacement) The ID of the team that owns the object cache. Can't be changed after the object cache is created.

### Optional

- `eviction_policy` (String) Which cached objects we remove first when the cache is full. Defaults to `least_frequently_used`.
  - `least_frequently_used`: Removes the objects read least often, so a frequently read object survives a flood of one-off reads.
  - `least_recently_used`: Removes the objects read longest ago, which suits workloads that scan through data.
- `max_capacity_gb` (Number, Computed) The cache space to use, in GB, from 10 to `usable_cache_gb`. Defaults to `usable_cache_gb` on create.
- `cache_ttl_seconds` (Number) How long we keep an object in the cache, in seconds, from 60 to 2592000. Defaults to `86400`.
- `listing_cache_ttl_seconds` (Number) How long we keep a bucket listing in the cache, in seconds, from 0 to 86400. `0` turns listing caching off. Defaults to `0`.
- `fsync` (Boolean) Whether a write waits for the origin. With `true`, we confirm a write once the origin stored it. With `false`, we confirm it once it's in the object cache's journal and upload it to the origin later. Defaults to `true`.
- `metadata` (Dynamic, Computed) Your tags, as an object of string keys and values. An update replaces every tag.
- `public_access` (Boolean) Whether the object cache also has a public HTTPS endpoint. We apply a change in the background. Defaults to `false`.
- `public_ipv4` (Boolean, Forces replacement) Whether the object cache has a public IPv4 address. Can't be changed after the object cache is created. Defaults to `false`.
- `placement_group_id` (String, Forces replacement) The ID of your placement group the object cache was created in, or `null` when the object cache is in none. Can't be changed after the object cache is created.
- `network_ids` (Set of String, Computed) The IDs of the networks attached to the object cache.
- `firewall_ids` (Set of String, Computed) The ID of a firewall to attach to the object cache, at most one. Responses don't include it. Better Stack never returns it, so Terraform keeps the value you set.
- `term` (String) The billing term. Defaults to `monthly`. A change applies at once, from `monthly` to `annual` or back. Billing ends the current term and starts the new one. Sending the current term changes nothing. Defaults to `monthly`.
  - `monthly`: Billed every month.
  - `annual`: Paid for a year.

### Read-Only

- `id` (String) The ID of this object cache.
- `id` (String) The object cache's ID, a UUID.
- `usable_cache_gb` (Number) The cache space of the object cache's type, in GB.
- `status` (String) The object cache's state.
  - `provisioning`: We're starting the object cache.
  - `running`: The object cache is ready.
  - `degraded`: Part of the object cache isn't working. `status_message` says why. An original bucket that is down leaves the object cache `running`.
  - `rescaling`: We're changing the object cache's type.
  - `failed`: We couldn't create the object cache. `status_message` says why. Create a new one instead.
  - `destroyed`: The object cache is destroyed.
- `status_message` (String) Why the object cache failed or is `degraded`, or `null` when there's nothing to report.
- `cache_used_gb` (Number) The cache space in use, in GB.
- `config_applied_at` (String (RFC 3339)) When we last applied the configuration to the object cache. Once `config_applied_at` is later than your update, the update is in effect. Stays `null` until we first apply the configuration.
- `endpoints` (Attributes) Where S3 clients connect, an HTTP endpoint in each attached network and the public HTTPS endpoint when `public_access` is on. Clients must use path-style addressing and sign requests with SigV4. (see [below for nested schema](#nestedatt--endpoints))
- `created_at` (String (RFC 3339)) When the object cache was created.
- `updated_at` (String (RFC 3339)) When the object cache was last updated.

<a id="nestedatt--buckets"></a>
### Nested Schema for `buckets`

Required:

- `origin_endpoint` (String) The URL of your storage provider's S3 endpoint, such as `https://s3.eu-central-1.amazonaws.com`. The URL must start with `https://` and use a hostname, not an IP address. The URL can't have a path, a query or a username.
- `origin_bucket` (String)
- `origin_access_key_id` (String)
- `origin_secret_access_key` (String)

Optional:

- `name` (String) The bucket name clients use with the object cache, 3–63 lowercase letters, digits, dots or hyphens. Defaults to `origin_bucket`.
- `origin_prefix` (String) The key prefix in the original bucket that the bucket serves. Leave it out to serve the whole bucket.
- `origin_region` (String)
- `origin_force_path_style` (Boolean)

<a id="nestedatt--endpoints"></a>
### Nested Schema for `endpoints`

Optional:

- `private` (Attributes List) (see [below for nested schema](#nestedatt--endpoints--private))
- `public` (Attributes) (see [below for nested schema](#nestedatt--endpoints--public))

<a id="nestedatt--endpoints--private"></a>
### Nested Schema for `endpoints.private`

Optional:

- `network_id` (String)
- `ip_address` (String)
- `url` (String)

<a id="nestedatt--endpoints--public"></a>
### Nested Schema for `endpoints.public`

Optional:

- `hostname` (String)
- `url` (String)
- `records` (List of String)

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
