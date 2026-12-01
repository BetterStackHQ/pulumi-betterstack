provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_server" "example" {
  status = "starting"
}
