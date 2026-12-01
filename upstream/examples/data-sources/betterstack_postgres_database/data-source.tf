provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_postgres_database" "example" {
  postgres_id = "12345"
  id          = "12345"
}
