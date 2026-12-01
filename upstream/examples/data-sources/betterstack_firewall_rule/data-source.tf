provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_firewall_rule" "example" {
  firewall_id = "12345"
  id          = "12345"
}
