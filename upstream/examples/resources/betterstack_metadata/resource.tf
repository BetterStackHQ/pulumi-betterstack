# Tag a monitor with the team that owns it
resource "betterstack_monitor" "website" {
  url                = "https://uptime.betterstack.com"
  pronounceable_name = "Website"
}

resource "betterstack_metadata" "owner" {
  owner_type = "Monitor"
  owner_id   = betterstack_monitor.website.id
  key        = "Owner"
  values     = [{ type = "String", value = "Platform team" }]
}

# Point a monitor at the escalation policy that owns it
data "betterstack_severity" "high" {
  name = "High severity"
}

resource "betterstack_escalation_policy" "payments" {
  name  = "Payments on-call"
  steps = [{ type = "escalation", wait_before = 0, severity_id = data.betterstack_severity.high.id, step_members = [{ type = "current_on_call" }] }]
}

resource "betterstack_monitor" "checkout" {
  url                = "https://uptime.betterstack.com"
  pronounceable_name = "Checkout"
}

resource "betterstack_metadata" "escalation" {
  owner_type = "Monitor"
  owner_id   = betterstack_monitor.checkout.id
  key        = "Escalation policy"
  values     = [{ type = "EscalationPolicy", item_id = betterstack_escalation_policy.payments.id }]
}
