# Monitor a PostgreSQL database
resource "betterstack_collector" "production" {
  name     = "Production Kubernetes"
  platform = "kubernetes"
}

resource "betterstack_collector_target" "postgres" {
  collector_id = betterstack_collector.production.id
  kind         = "postgres"
  host         = "db.example.com"
  port         = 5432
  ssl_mode     = "require"
}

# Monitor Elasticsearch over HTTPS
resource "betterstack_collector_target" "elasticsearch" {
  collector_id = betterstack_collector.production.id
  kind         = "elasticsearch"
  host         = "search.example.com"
  port         = 9200
  scheme       = "https"
}

# Monitor an Nginx service
resource "betterstack_collector_target" "nginx" {
  collector_id = betterstack_collector.production.id
  kind         = "nginx"
  host         = "web-1"
  service      = "edge-nginx"
  listen_ip    = "10.0.0.1"
  port         = 80
}
