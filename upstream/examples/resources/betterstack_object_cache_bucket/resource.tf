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
  object_cache_id          = betterstack_object_cache.example.id
  origin_endpoint          = "https://s3.us-west-2.amazonaws.com"
  origin_bucket            = "my-bucket"
  origin_access_key_id     = "fixture-r2-key-id"
  origin_secret_access_key = "fixture-r2-secret"
}
