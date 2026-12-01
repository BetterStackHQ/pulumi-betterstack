provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_mysql_type" "example" {
  name = "12345"
}
