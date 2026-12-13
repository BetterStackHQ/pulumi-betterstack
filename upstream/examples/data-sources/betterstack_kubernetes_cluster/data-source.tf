provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_kubernetes_cluster" "example" {
  name = "bookstore-k8s"
}
