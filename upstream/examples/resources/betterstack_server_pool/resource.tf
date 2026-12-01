provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_server_pool" "example" {
  team_id     = "t123"
  name        = "web"
  server_type = "AM1"
  image       = "ubuntu-26-04"
  min_size    = 0
  max_size    = 1
}
