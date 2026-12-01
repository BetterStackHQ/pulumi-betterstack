# Add a section for errors
resource "betterstack_dashboard" "app" {
  name = "Production app"
}

resource "betterstack_dashboard_section" "errors" {
  dashboard_id = betterstack_dashboard.app.id
  name         = "Errors"
  y            = 10
}

# Collapse a section below the last chart
resource "betterstack_dashboard_section" "background_jobs" {
  dashboard_id = betterstack_dashboard.app.id
  name         = "Background jobs"
  collapsed    = true
}
