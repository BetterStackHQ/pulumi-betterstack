provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_otlp" "example" {
  name           = "metrics-to-telemetry"
  endpoint       = "https://otlp.example.com"
  resource_types = ["server"]
  team_id        = "t123"
}
