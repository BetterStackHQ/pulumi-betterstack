provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_firewall" "example" {
  name    = "web"
  team_id = "t123"
}
