provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_ssh_key" "example" {
  id = "12345"
}
