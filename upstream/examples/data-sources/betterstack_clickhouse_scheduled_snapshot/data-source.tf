provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_clickhouse_scheduled_snapshot" "example" {
  clickhouse_id = "12345"
  id            = "12345"
}
