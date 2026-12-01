provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_object_cache_type" "example" {
  name = "12345"
}
