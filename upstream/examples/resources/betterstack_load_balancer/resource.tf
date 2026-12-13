provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_load_balancer" "example" {
  name    = "web-balancer"
  type    = "LB1"
  team_id = "t123"
}
