provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_server_type" "example" {
  id = "12345"
}
