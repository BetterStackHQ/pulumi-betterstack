provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_clickhouse_version" "example" {
  engine_version = "26.8"
}
