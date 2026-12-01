provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_mysql_version" "example" {
  engine_version = "9.7"
}
