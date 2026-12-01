provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_webhook" "example" {
  id = "12345"
}
