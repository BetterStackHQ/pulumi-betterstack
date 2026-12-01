provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_mysql_scheduled_snapshot" "example" {
  mysql_id = "12345"
  id       = "12345"
}
