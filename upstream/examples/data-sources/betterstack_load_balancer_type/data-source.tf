provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_load_balancer_type" "example" {
  name = "12345"
}
