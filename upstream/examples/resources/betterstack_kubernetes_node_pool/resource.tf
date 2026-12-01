provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_kubernetes_cluster" "example" {
  name    = "example"
  team_id = "t123"
}

resource "betterstack_kubernetes_node_pool" "example" {
  kubernetes_cluster_id = betterstack_kubernetes_cluster.example.id
  name                  = "example"
  server_type           = "AM2"
}
