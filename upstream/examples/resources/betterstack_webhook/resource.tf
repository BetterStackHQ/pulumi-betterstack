provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_webhook" "example" {
  name          = "prod-events"
  url           = "https://hooks.example.com/cloud"
  webhook_types = ["server"]
  team_id       = "t123"
}
