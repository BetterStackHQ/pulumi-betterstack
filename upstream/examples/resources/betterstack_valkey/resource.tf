provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_valkey" "example" {
  name    = "example"
  type    = "VK1"
  team_id = "t123"
}
