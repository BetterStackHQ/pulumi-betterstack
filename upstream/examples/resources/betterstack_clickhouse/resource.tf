provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_clickhouse" "example" {
  name    = "example"
  type    = "CH1"
  team_id = "t123"
}
