provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_scheduled_snapshot" "example" {
  server_id = "12345"
}
