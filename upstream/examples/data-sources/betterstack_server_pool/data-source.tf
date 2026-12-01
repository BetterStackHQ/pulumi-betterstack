provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_server_pool" "example" {
  id = "12345"
}
