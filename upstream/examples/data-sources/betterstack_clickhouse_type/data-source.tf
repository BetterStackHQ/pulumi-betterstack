provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_clickhouse_type" "example" {
  name = "12345"
}
