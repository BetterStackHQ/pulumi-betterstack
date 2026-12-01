---
page_title: "betterstack_object_cache_bucket Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A bucket an object cache serves. Each one maps to a bucket at your S3-compatible storage provider.
---

# betterstack_object_cache_bucket (Data Source)

A bucket an object cache serves. Each one maps to a bucket at your S3-compatible storage provider.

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
- `origin_endpoint` (String) The HTTPS URL of your storage provider's S3 endpoint, such as `https://s3.us-east-1.amazonaws.com`.
- `origin_bucket` (String) The name of the bucket at your storage provider, at most 255 characters.
- `origin_prefix` (String) A folder in the bucket at your storage provider to serve as the whole bucket, such as `tenant-a/`. Clients see only the objects under it.
- `origin_region` (String) The region of your storage provider, such as `us-east-1` or `auto`.
- `origin_force_path_style` (Boolean) Whether we send the bucket name in the URL path to your storage provider, instead of in the hostname.
- `origin_access_key_id` (String, Sensitive) The access key ID for your storage provider. Not returned after it's saved.
- `origin_secret_access_key` (String, Sensitive) The secret key for your storage provider. Not returned after it's saved.
- `origin_creation_date` (String (RFC 3339)) When the bucket at your storage provider was created, as your storage provider reports it.
- `scoped_credentials` (Boolean) Whether the bucket has its own access keys. When it's `false`, create them with [Rotate an object cache bucket's credentials](https://betterstack.com/docs/cloud/api/object-cache-buckets/rotate-object-cache-bucket-credentials/).
- `created_at` (String (RFC 3339)) When the bucket was added.
