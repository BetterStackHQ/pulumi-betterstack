provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_valkey_type" "example" {
  name = "12345"
}
