provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_kubernetes_version" "example" {
  version = "1.37"
}
