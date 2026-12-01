---
page_title: "betterstack_image Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  An operating system image a server can be created from.
---

# betterstack_image (Data Source)

An operating system image a server can be created from.

-> The API describes no create/delete for this object, so the data source is its only Terraform surface.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_image" "example" {
  id = "ubuntu-26-04"
}
```

## Schema

### Required

- `id` (String) The ID of the image to look up.

### Read-Only

- `slug` (String) The image's name, such as `ubuntu-26-04`. Send it as `image` when you create a server.
