provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_kafka_topic" "example" {
  kafka_id = "12345"
  id       = "12345"
}
