provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_certificate" "example" {
  certificate_type = "managed"
}
