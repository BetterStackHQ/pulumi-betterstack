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
  status = "running"
}
```

## Schema

### Lookup

Set `id`, or filter attributes matching exactly one record.

- `id` (String) Look up by id.
- `name` (String) The object cache's name, at most 255 characters. Must be unique among your organization's object caches that aren't `failed` or `destroyed`.
- `status` (String) The object cache's state.
  - `provisioning`: We're starting the object cache.
  - `running`: The object cache is ready.
  - `degraded`: Part of the object cache isn't working. `status_message` says why. An original bucket that is down leaves the object cache `running`.
  - `rescaling`: We're changing the object cache's type. The rescale is done when the object cache is `running` with the new `type`. When the object cache turns `degraded`, the rescale didn't finish.
  - `failed`: We couldn't create the object cache. `status_message` says why. Create a new one instead.
  - `destroyed`: The object cache is deleted.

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
- `fsync` (Boolean) Whether a write waits until your storage provider has stored the object. With `false`, a write is confirmed once the object cache has saved it to its own disk, and the object is uploaded to your storage provider later.
- `public_access` (Boolean) Whether the object cache also has a public HTTPS endpoint.
- `public_ipv4` (Boolean) Whether the object cache has a public IPv4 address.
- `placement_group_id` (String) The ID of your placement group the object cache was created in, or `null` when the object cache is in none.
- `cache_used_gb` (Number) The cache space in use, in GB.
- `config_applied_at` (String (RFC 3339)) When the object cache last applied its settings. An update is in effect once `config_applied_at` is later than the update. `null` until the settings are first applied.
- `endpoints` (Attributes) Where S3 clients connect. Clients must use path-style addressing and sign requests with SigV4. (see [below for nested schema](#nestedatt--endpoints))
- `buckets` (Attributes List) The buckets to serve, from 1 to 20. Each bucket maps a bucket name to a bucket at your storage provider, with its keys. We never return the keys. (see [below for nested schema](#nestedatt--buckets))
- `network_ids` (Set of String) The IDs of the networks attached to the object cache.
- `firewall_ids` (Set of String) The ID of a firewall to attach to the object cache, at most one. Responses don't include it.
- `term` (String) The billing term.
  - `monthly`: Billed each month.
  - `annual`: Paid for a year at a time.
- `created_at` (String (RFC 3339)) When the object cache was created.
- `updated_at` (String (RFC 3339)) When the object cache was last updated.
- `team_id` (String) The ID of the team that owns the object cache.
- `metadata` (Map of String) Your own tags, as string keys and values. At most 10.

<a id="nestedatt--buckets"></a>
### Nested Schema for `buckets`

Read-Only:

- `name` (String) The bucket name clients use with the object cache, 3–63 lowercase letters, digits, dots and hyphens, starting and ending with a letter or digit. Must be unique in the object cache. Defaults to `origin_bucket`.
- `origin_endpoint` (String) The HTTPS URL of your storage provider's S3 endpoint, such as `https://s3.eu-central-1.amazonaws.com`. Must use a hostname, not an IP address. Can't have credentials, a path, a query or a fragment.
- `origin_bucket` (String) The name of the bucket at your storage provider, at most 255 characters.
- `origin_prefix` (String) A folder in the bucket at your storage provider to serve as the whole bucket, such as `tenant-a/`. Clients see only the objects under it. Leave it out to serve the whole bucket.
- `origin_region` (String) The region of your storage provider, such as `us-east-1` or `auto`. Defaults to `us-east-1`.
- `origin_force_path_style` (Boolean) Whether we send the bucket name in the URL path to your storage provider, instead of in the hostname. Defaults to `true`.
- `origin_access_key_id` (String) The access key ID for your storage provider.
- `origin_secret_access_key` (String) The secret key for your storage provider.

<a id="nestedatt--endpoints"></a>
### Nested Schema for `endpoints`

Read-Only:

- `private` (Attributes List) An HTTP endpoint in each attached network. (see [below for nested schema](#nestedatt--endpoints--private))
- `public` (Attributes) The public HTTPS endpoint, or `null` when `public_access` is `false`. (see [below for nested schema](#nestedatt--endpoints--public))

<a id="nestedatt--endpoints--private"></a>
### Nested Schema for `endpoints.private`

Read-Only:

- `network_id` (String) The ID of the network.
- `ip_address` (String) The object cache's IP address in that network.
- `url` (String) The endpoint's HTTP URL.

<a id="nestedatt--endpoints--public"></a>
### Nested Schema for `endpoints.public`

Read-Only:

- `hostname` (String) The public hostname.
- `url` (String) The endpoint's HTTPS URL.
- `records` (List of String) The DNS records the hostname has, `AAAA`, and also `A` when `public_ipv4` is `true`.
