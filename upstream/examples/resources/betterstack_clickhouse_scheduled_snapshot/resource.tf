provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_clickhouse" "example" {
  name    = "web-analytics"
  type    = "CH1"
  team_id = "t123"
}

resource "betterstack_clickhouse_scheduled_snapshot" "example" {
  clickhouse_id = betterstack_clickhouse.example.id
  frequency     = "hourly"
}
