provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_postgres" "example" {
  name    = "example"
  type    = "PG1"
  team_id = "t123"
}
