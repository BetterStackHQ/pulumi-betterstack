---
page_title: "betterstack_object_cache_bucket Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A bucket an object cache serves. Each one maps to a bucket at your S3-compatible storage provider.
---

# betterstack_object_cache_bucket (Resource)

A bucket an object cache serves. Each one maps to a bucket at your S3-compatible storage provider.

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

resource "betterstack_object_cache_bucket" "example" {
  object_proxy_id          = betterstack_object_cache.example.id
  origin_endpoint          = "https://s3.us-west-2.amazonaws.com"
  origin_bucket            = "my-bucket"
  origin_access_key_id     = "12345"
  origin_secret_access_key = "example"
}
```

## Schema

### Address

This object lives under a parent collection, so its parent is part of its address.

- `object_proxy_id` (String, Required) The ID of the parent this object proxy belongs to. Changing it replaces the resource.

### Required

- `origin_endpoint` (String, Forces replacement) The HTTPS URL of your storage provider's S3 endpoint, such as `https://s3.us-east-1.amazonaws.com`. Must use a hostname, not an IP address. Can't have credentials, a path, a query or a fragment. Can't be changed after the bucket is added.
- `origin_bucket` (String, Forces replacement) The name of the bucket at your storage provider, at most 255 characters. Can't be changed after the bucket is added.
- `origin_access_key_id` (String, Sensitive) The access key ID for your storage provider. Not returned after it's saved. Better Stack never returns it, so Terraform keeps the value you set.
- `origin_secret_access_key` (String, Sensitive) The secret key for your storage provider. Not returned after it's saved. Better Stack never returns it, so Terraform keeps the value you set.

### Optional

- `name` (String, Forces replacement) The bucket name clients use with the object cache, 3–63 lowercase letters, digits, dots and hyphens, starting and ending with a letter or digit. Must be unique in the object cache. Defaults to `origin_bucket`. Can't be changed after the bucket is added.
- `origin_force_path_style` (Boolean) Whether we send the bucket name in the URL path to your storage provider, instead of in the hostname. Defaults to `true`.
- `origin_prefix` (String, Forces replacement) A folder in the bucket at your storage provider to serve as the whole bucket, such as `tenant-a/`. Clients see only the objects under it. Leave it out to serve the whole bucket. Can't be changed after the bucket is added.
- `origin_region` (String) The region of your storage provider, such as `us-east-1` or `auto`. Defaults to `us-east-1`.

### Read-Only

- `id` (String) The ID of this object cache bucket.
- `id` (String) The bucket's ID, a UUID.
- `origin_creation_date` (String (RFC 3339)) When the bucket at your storage provider was created, as your storage provider reports it.
- `scoped_credentials` (Boolean) Whether the bucket has its own access keys. When it's `false`, create them with [Rotate an object cache bucket's credentials](https://betterstack.com/docs/cloud/api/object-cache-buckets/rotate-object-cache-bucket-credentials/).
- `created_at` (String (RFC 3339)) When the bucket was added.

## Import

Import an existing object cache bucket by its ID as `object_proxy_id/id`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_object_cache_bucket.example
  id = "<object_proxy_id>/12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_object_cache_bucket.example <object_proxy_id>/12345
```
