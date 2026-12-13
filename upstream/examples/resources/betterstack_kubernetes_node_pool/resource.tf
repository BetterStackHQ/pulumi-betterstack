provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_kubernetes_cluster" "example" {
  name    = "bookstore-k8s"
  team_id = "t123"
}

resource "betterstack_kubernetes_node_pool" "example" {
  kubernetes_cluster_id = betterstack_kubernetes_cluster.example.id
  name                  = "workers"
  server_type           = "AM2"
}
