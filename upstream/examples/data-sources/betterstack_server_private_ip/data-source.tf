provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_server_private_ip" "example" {
  server_id = "12345"
  id        = "12345"
}
