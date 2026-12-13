provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_load_balancer" "example" {
  name    = "web-balancer"
  type    = "LB1"
  team_id = "t123"
}

resource "betterstack_load_balancer_target" "example" {
  load_balancer_id = betterstack_load_balancer.example.id
  type             = "label_selector"
  selector         = { role = "web" }
}
