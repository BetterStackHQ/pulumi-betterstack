provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_volume" "example" {
  status = "creating"
}
