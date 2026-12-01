provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_reserved_ip" "example" {
  type    = "ipv4"
  team_id = "t123"
}
