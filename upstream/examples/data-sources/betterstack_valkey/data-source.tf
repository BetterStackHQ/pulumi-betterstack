provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_valkey" "example" {
  status = "provisioning"
}
