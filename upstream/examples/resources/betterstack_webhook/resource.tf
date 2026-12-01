provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_webhook" "example" {
  name          = "example"
  url           = "https://example.com"
  webhook_types = ["server"]
  team_id       = "t123"
}
