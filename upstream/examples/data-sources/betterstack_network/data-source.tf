provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_network" "example" {
  id = "12345"
}
