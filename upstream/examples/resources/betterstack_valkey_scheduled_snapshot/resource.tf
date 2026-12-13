provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_valkey" "example" {
  name    = "web-cache"
  type    = "VK1"
  team_id = "t123"
}

resource "betterstack_valkey_scheduled_snapshot" "example" {
  valkey_id = betterstack_valkey.example.id
  frequency = "daily"
}
