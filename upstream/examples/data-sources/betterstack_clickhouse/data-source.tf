provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_clickhouse" "example" {
  name = "web-analytics"
}
