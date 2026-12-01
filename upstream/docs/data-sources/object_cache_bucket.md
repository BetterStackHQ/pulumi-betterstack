---
page_title: "betterstack_object_cache_bucket Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A bucket an object cache serves. The bucket's origin is a bucket on your own S3-compatible storage.
---

# betterstack_object_cache_bucket (Data Source)

A bucket an object cache serves. The bucket's origin is a bucket on your own S3-compatible storage.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_object_cache_bucket" "example" {
  object_proxy_id = "12345"
  id              = "12345"
}
```

## Schema

### Address

- `object_proxy_id` (String, Required) The ID of the parent this object proxy belongs to. Changing it replaces the resource.

### Required

- `id` (String) The ID of the object cache bucket to look up.

### Read-Only

- `id` (String) The bucket's ID, a UUID.
- `name` (String) The bucket name clients use with the object cache, 3–63 lowercase letters, digits, dots and hyphens, starting and ending with a letter or digit.
- `origin_endpoint` (String) The HTTPS URL of the origin's storage service, such as `https://s3.us-east-1.amazonaws.com`.
- `origin_bucket` (String) The name of the bucket at the origin, at most 255 characters.
- `origin_prefix` (String) A folder in the bucket at the origin to serve as the whole bucket, such as `tenant-a/`. Clients see only the objects under it.
- `origin_region` (String) The origin's region, such as `us-east-1` or `auto`. Defaults to `us-east-1`.
- `origin_force_path_style` (Boolean) Whether we send the bucket name in the URL path to the origin, instead of in the hostname. Defaults to `true`.
- `origin_access_key_id` (String, Sensitive) The access key ID for the origin. We store it encrypted and never return it. An update changes only the origin keys you send.
- `origin_secret_access_key` (String, Sensitive) The secret key for the origin. We store it encrypted and never return it.
- `origin_creation_date` (String (RFC 3339)) When the bucket at the origin was created, as the origin reports it.
- `scoped_credentials` (Boolean) Whether the bucket has its own access keys. When it's `false`, rotate the bucket's keys to create them.
- `created_at` (String (RFC 3339)) When the bucket was added.
