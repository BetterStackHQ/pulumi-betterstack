provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_mysql" "example" {
  name    = "example"
  type    = "MY1"
  team_id = "t123"
}

resource "betterstack_mysql_scheduled_snapshot" "example" {
  mysql_id  = betterstack_mysql.example.id
  frequency = "hourly"
}
