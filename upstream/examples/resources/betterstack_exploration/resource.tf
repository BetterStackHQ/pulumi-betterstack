# Chart the error rate
resource "betterstack_exploration" "errors" {
  name  = "Error Rate Analysis"
  chart = { chart_type = "line_chart" }
  queries = [{
    query_type = "sql_expression"
    sql_query  = "SELECT {{time}} AS time, count(*) AS value FROM {{source}} WHERE dt BETWEEN {{start_time}} AND {{end_time}} AND JSONExtract(raw, 'level', 'Nullable(String)') = 'error' GROUP BY time"
  }]
}

# Keep an exploration in a group
resource "betterstack_exploration_group" "production" {
  name = "Production Monitoring"
}

resource "betterstack_exploration" "grouped_errors" {
  name                 = "Error Rate Analysis"
  exploration_group_id = betterstack_exploration_group.production.id
  chart                = { chart_type = "line_chart" }
  queries = [{
    query_type = "sql_expression"
    sql_query  = "SELECT {{time}} AS time, count(*) AS value FROM {{source}} WHERE dt BETWEEN {{start_time}} AND {{end_time}} AND JSONExtract(raw, 'level', 'Nullable(String)') = 'error' GROUP BY time"
  }]
}
