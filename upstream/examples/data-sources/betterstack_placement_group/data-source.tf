provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_placement_group" "example" {
  id = "12345"
}
