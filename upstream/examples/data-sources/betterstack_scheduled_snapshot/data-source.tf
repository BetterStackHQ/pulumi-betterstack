provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_scheduled_snapshot" "example" {
  server_id = "7e297181-f678-4b87-a2cf-704540457066"
}
