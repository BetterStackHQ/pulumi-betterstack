provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_certificate" "example" {
  team_id          = "t123"
  name             = "example"
  certificate_type = "managed"
  domain_names     = ["example.com"]
}
