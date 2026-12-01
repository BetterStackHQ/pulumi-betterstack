provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_mysql" "example" {
  status = "provisioning"
}
