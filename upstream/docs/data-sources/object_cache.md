---
page_title: "betterstack_object_cache Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  An S3-compatible cache in front of your buckets at another storage provider. The object cache serves reads from fast local disks and passes writes on to the original buckets.
---

# betterstack_object_cache (Data Source)

An S3-compatible cache in front of your buckets at another storage provider. The object cache serves reads from fast local disks and passes writes on to the original buckets.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_object_cache" "example" {
  status = "provisioning"
}
```

## Schema

### Lookup

Set `id`, or filter attributes matching exactly one record.

- `id` (String) Look up by id.
- `name` (String) The object cache's name, at most 255 characters.
- `status` (String) The object cache's state.
  - `provisioning`: We're starting the object cache.
  - `running`: The object cache is ready.
  - `degraded`: Part of the object cache isn't working. `status_message` says why. An original bucket that is down leaves the object cache `running`.
  - `rescaling`: We're changing the object cache's type.
  - `failed`: We couldn't create the object cache. `status_message` says why. Create a new one instead.
  - `destroyed`: The object cache is destroyed.

### Read-Only

- `id` (String) The object cache's ID, a UUID.
- `type` (String) The object cache's type, such as `OP100`.
- `usable_cache_gb` (Number) The cache space of the object cache's type, in GB.
- `status_message` (String) Why the object cache failed or is `degraded`, or `null` when there's nothing to report.
- `eviction_policy` (String) Which cached objects we remove first when the cache is full.
  - `least_frequently_used`: Removes the objects read least often, so a frequently read object survives a flood of one-off reads.
  - `least_recently_used`: Removes the objects read longest ago, which suits workloads that scan through data.
- `max_capacity_gb` (Number) The cache space to use, in GB, from 10 to `usable_cache_gb`.
- `cache_ttl_seconds` (Number) How long we keep an object in the cache, in seconds, from 60 to 2592000.
- `listing_cache_ttl_seconds` (Number) How long we keep a bucket listing in the cache, in seconds, from 0 to 86400. `0` turns listing caching off.
- `fsync` (Boolean) Whether a write waits for the origin. With `true`, we confirm a write once the origin stored it. With `false`, we confirm it once it's in the object cache's journal and upload it to the origin later.
- `public_access` (Boolean) Whether the object cache also has a public HTTPS endpoint.
- `public_ipv4` (Boolean) Whether the object cache has a public IPv4 address.
- `placement_group_id` (String) The ID of your placement group the object cache was created in, or `null` when the object cache is in none.
- `cache_used_gb` (Number) The cache space in use, in GB.
- `config_applied_at` (String (RFC 3339)) When we last applied the configuration to the object cache. Once `config_applied_at` is later than your update, the update is in effect. Stays `null` until we first apply the configuration.
- `endpoints` (Attributes) Where S3 clients connect, an HTTP endpoint in each attached network and the public HTTPS endpoint when `public_access` is on. Clients must use path-style addressing and sign requests with SigV4. (see [below for nested schema](#nestedatt--endpoints))
- `buckets` (Attributes List) The buckets to serve, from 1 to 20. Each maps a bucket name to a bucket at your storage provider and its keys. We never return the keys. (see [below for nested schema](#nestedatt--buckets))
- `network_ids` (Set of String) The IDs of the networks attached to the object cache.
- `firewall_ids` (Set of String) The ID of a firewall to attach to the object cache, at most one. Responses don't include it.
- `term` (String) The billing term. Defaults to `monthly`.
  - `monthly`: Billed every month.
  - `annual`: Paid for a year.
- `created_at` (String (RFC 3339)) When the object cache was created.
- `updated_at` (String (RFC 3339)) When the object cache was last updated.
- `team_id` (String) The ID of the team that owns the object cache.
- `metadata` (Dynamic) Your tags, as an object of string keys and values.

<a id="nestedatt--buckets"></a>
### Nested Schema for `buckets`

Read-Only:

- `name` (String) The bucket name clients use with the object cache, 3–63 lowercase letters, digits, dots or hyphens. Defaults to `origin_bucket`.
- `origin_endpoint` (String) The URL of your storage provider's S3 endpoint, such as `https://s3.eu-central-1.amazonaws.com`. The URL must start with `https://` and use a hostname, not an IP address. The URL can't have a path, a query or a username.
- `origin_bucket` (String)
- `origin_prefix` (String) The key prefix in the original bucket that the bucket serves. Leave it out to serve the whole bucket.
- `origin_region` (String)
- `origin_force_path_style` (Boolean)
- `origin_access_key_id` (String)
- `origin_secret_access_key` (String)

<a id="nestedatt--endpoints"></a>
### Nested Schema for `endpoints`

Read-Only:

- `private` (Attributes List) (see [below for nested schema](#nestedatt--endpoints--private))
- `public` (Attributes) (see [below for nested schema](#nestedatt--endpoints--public))

<a id="nestedatt--endpoints--private"></a>
### Nested Schema for `endpoints.private`

Read-Only:

- `network_id` (String)
- `ip_address` (String)
- `url` (String)

<a id="nestedatt--endpoints--public"></a>
### Nested Schema for `endpoints.public`

Read-Only:

- `hostname` (String)
- `url` (String)
- `records` (List of String)
