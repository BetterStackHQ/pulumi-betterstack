provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_kubernetes_cluster" "example" {
  status = "provisioning"
}
