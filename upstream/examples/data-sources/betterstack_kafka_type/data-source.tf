provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_kafka_type" "example" {
  name = "KA1"
}
