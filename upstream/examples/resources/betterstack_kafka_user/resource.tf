provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_kafka" "example" {
  name    = "example"
  type    = "KA1"
  team_id = "t123"
}

resource "betterstack_kafka_user" "example" {
  kafka_id = betterstack_kafka.example.id
  username = "example"
}
