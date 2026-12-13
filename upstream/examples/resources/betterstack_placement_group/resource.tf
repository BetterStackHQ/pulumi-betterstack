provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_placement_group" "example" {
  name           = "db-spread"
  placement_type = "spread"
  team_id        = "t123"
}
