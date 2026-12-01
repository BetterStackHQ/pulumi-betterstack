provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_kubernetes_node_pool" "example" {
  kubernetes_cluster_id = "12345"
  id                    = "12345"
}
