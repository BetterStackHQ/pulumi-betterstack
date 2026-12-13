provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_kubernetes_cluster" "example" {
  name    = "bookstore-k8s"
  team_id = "t123"
}

resource "betterstack_kubernetes_scheduled_snapshot" "example" {
  kubernetes_cluster_id = betterstack_kubernetes_cluster.example.id
  frequency             = "daily"
}
