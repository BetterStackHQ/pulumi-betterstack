provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_kubernetes_scheduled_snapshot" "example" {
  kubernetes_cluster_id = "12345"
  id                    = "12345"
}
