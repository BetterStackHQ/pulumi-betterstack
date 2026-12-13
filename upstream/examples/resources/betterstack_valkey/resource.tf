provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_valkey" "example" {
  name    = "web-cache"
  type    = "VK1"
  team_id = "t123"
}
