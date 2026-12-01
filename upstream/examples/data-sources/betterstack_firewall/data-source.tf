provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_firewall" "example" {
  id = "12345"
}
