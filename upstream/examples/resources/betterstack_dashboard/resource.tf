# Put a dashboard in a group, with variables
resource "betterstack_dashboard_group" "services" {
  name = "Services"
}

resource "betterstack_dashboard" "checkout" {
  name               = "Checkout service"
  dashboard_group_id = betterstack_dashboard_group.services.id
  refresh_interval   = 60
  date_range_from    = "now-1h"
  date_range_to      = "now"
  variables = [
    { name = "environment", variable_type = "string", values = ["production"], default_values = ["production"] },
    { name = "level", variable_type = "select_with_sql", sql_definition = "coalesce(label('level'), label('severity_text'), label('severity'))", allow_multiple_values = true },
  ]
}

# Set up the PostgreSQL template for a source
resource "betterstack_source" "orders_db" {
  name     = "Orders database"
  platform = "postgresql"
}

data "betterstack_dashboard_template" "postgresql" {
  name = "PostgreSQL"
}

resource "betterstack_dashboard" "orders_db" {
  name                = "Orders database"
  template_id         = data.betterstack_dashboard_template.postgresql.id
  source_id           = betterstack_source.orders_db.id
  resource_group_name = "Databases"
}
