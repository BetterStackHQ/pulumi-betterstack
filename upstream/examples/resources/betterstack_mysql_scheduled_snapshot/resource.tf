provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_mysql" "example" {
  name    = "web-db"
  type    = "MY1"
  team_id = "t123"
}

resource "betterstack_mysql_scheduled_snapshot" "example" {
  mysql_id  = betterstack_mysql.example.id
  frequency = "daily"
}
