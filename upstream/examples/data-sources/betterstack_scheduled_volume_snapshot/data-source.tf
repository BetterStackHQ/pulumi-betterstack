provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_scheduled_volume_snapshot" "example" {
  id = "12345"
}
