provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_image" "example" {
  id = "ubuntu-26-04"
}
