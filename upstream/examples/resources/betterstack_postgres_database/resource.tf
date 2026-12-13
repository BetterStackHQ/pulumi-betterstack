provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_postgres" "example" {
  name    = "web-pgdb"
  type    = "PG1"
  team_id = "t123"
}

resource "betterstack_postgres_database" "example" {
  postgres_id = betterstack_postgres.example.id
  name        = "defaultdb"
}
