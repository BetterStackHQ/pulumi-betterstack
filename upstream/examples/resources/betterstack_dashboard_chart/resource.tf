# Chart errors over time
resource "betterstack_dashboard" "app" {
  name = "Production app"
}

resource "betterstack_dashboard_chart" "errors" {
  dashboard_id = betterstack_dashboard.app.id
  chart_type   = "line_chart"
  name         = "Errors"
  queries = [{
    query_type = "sql_expression"
    sql_query  = "SELECT {{time}} AS time, sumIf(logs_count, lower(coalesce(label('level'), label('severity_text'), label('severity'))) = 'error') AS value FROM {{source}} WHERE dt >= {{start_time}} AND dt < {{end_time}} GROUP BY time"
  }]
}

# Show the error count in red above 100
resource "betterstack_dashboard_chart" "error_count" {
  dashboard_id = betterstack_dashboard.app.id
  chart_type   = "number_chart"
  name         = "Errors"
  w            = 3
  settings     = { color_mode = "high_red", color_upper_threshold = 100, color_lower_threshold = 10 }
  queries = [{
    query_type = "sql_expression"
    sql_query  = "SELECT sumIf(logs_count, lower(coalesce(label('level'), label('severity_text'), label('severity'))) = 'error') AS value FROM {{source}} WHERE dt >= {{start_time}} AND dt < {{end_time}}"
  }]
}

# Link a runbook in a text chart
resource "betterstack_dashboard_chart" "runbook" {
  dashboard_id = betterstack_dashboard.app.id
  chart_type   = "static_text_chart"
  name         = "Runbook"
  x            = 0
  y            = 0
  w            = 12
  h            = 2
  queries      = [{ query_type = "static_text", static_text = "On call? Start with the [checkout runbook](https://wiki.example.com/runbooks/checkout)." }]
}
