# Chart request durations from your logs
resource "betterstack_source" "app" {
  name     = "Production app"
  platform = "ubuntu"
}

resource "betterstack_extracted_metric" "duration" {
  source_id      = betterstack_source.app.id
  name           = "duration_ms"
  sql_expression = "JSONExtract(raw, 'message_json', 'duration_ms', 'Nullable(Float64)')"
  aggregations   = ["avg", "histogram", "min", "max"]
}

# Extract a label to filter by
resource "betterstack_extracted_metric" "log_type" {
  source_id      = betterstack_source.app.id
  name           = "log_type"
  sql_expression = "JSONExtract(raw, 'message_json', 'log_type', 'Nullable(String)')"
}
