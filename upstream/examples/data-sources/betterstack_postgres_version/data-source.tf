provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_postgres_version" "example" {
  engine_version = "19"
}
