provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_valkey_version" "example" {
  engine_version = "9.1"
}
