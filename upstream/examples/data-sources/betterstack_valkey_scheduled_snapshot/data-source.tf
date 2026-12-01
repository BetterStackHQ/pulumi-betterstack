provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_valkey_scheduled_snapshot" "example" {
  valkey_id = "12345"
  id        = "12345"
}
