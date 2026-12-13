provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_volume" "example" {
  name = "pvc-1769fb8d-6be3-4b70-810e-21004154a69b"
}
