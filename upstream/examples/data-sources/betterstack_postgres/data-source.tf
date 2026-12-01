provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_postgres" "example" {
  status = "provisioning"
}
