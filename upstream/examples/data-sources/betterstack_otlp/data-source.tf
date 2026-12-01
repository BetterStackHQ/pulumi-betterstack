provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_otlp" "example" {
  team_id = "t123"
}
