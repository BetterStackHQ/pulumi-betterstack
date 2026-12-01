provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_kafka_version" "example" {
  engine_version = "4.4"
}
