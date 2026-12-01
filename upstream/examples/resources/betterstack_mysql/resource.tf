provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_mysql" "example" {
  name    = "example"
  type    = "MY1"
  team_id = "t123"
}
