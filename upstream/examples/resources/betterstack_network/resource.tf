provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_network" "example" {
  name             = "example"
  ip_prefix        = "10.0.0.0"
  ip_prefix_length = 16
  team_id          = "t123"
}
