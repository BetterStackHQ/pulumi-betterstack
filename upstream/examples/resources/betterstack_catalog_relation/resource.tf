# Track who owns each service
resource "betterstack_catalog_relation" "services" {
  name = "Services"
  attributes = [
    { name = "Service", primary = true },
    { name = "Owner" },
  ]
}

# Match alerts by service and environment together
resource "betterstack_catalog_relation" "service_environments" {
  name        = "Service environments"
  description = "Who owns each service in each environment"
  match_mode  = "all"
  attributes = [
    { name = "Service", primary = true },
    { name = "Environment", primary = true },
    { name = "Owner" },
    { name = "Escalation policy" },
  ]
}
