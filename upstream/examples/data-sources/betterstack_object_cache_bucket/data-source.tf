provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_object_cache_bucket" "example" {
  object_cache_id = "12345"
  id              = "12345"
}
