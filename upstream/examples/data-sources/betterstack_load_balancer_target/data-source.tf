provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_load_balancer_target" "example" {
  load_balancer_id = "12345"
  id               = "12345"
}
