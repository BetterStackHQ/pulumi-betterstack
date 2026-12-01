provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_postgres_type" "example" {
  name = "12345"
}
