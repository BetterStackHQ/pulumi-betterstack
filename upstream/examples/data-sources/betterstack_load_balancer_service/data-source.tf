provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_load_balancer_service" "example" {
  load_balancer_id = "12345"
  id               = "12345"
}
