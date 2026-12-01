provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_reserved_ip" "example" {
  id = "12345"
}
