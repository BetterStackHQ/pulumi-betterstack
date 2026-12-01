# Name the team that owns a service
resource "betterstack_catalog_relation" "services" {
  name = "Services"
  attributes = [
    { name = "Service", primary = true },
    { name = "Owner" },
  ]
}

resource "betterstack_catalog_record" "checkout" {
  catalog_relation_id = betterstack_catalog_relation.services.id
  attributes = [
    { attribute = { name = "Service" }, values = [{ type = "String", value = "checkout-api" }] },
    { attribute = { name = "Owner" }, values = [{ type = "String", value = "Payments team" }] },
  ]
}

# Route a service to its escalation policy
data "betterstack_severity" "high" {
  name = "High severity"
}

resource "betterstack_escalation_policy" "payments" {
  name  = "Payments on-call"
  steps = [{ type = "escalation", wait_before = 0, severity_id = data.betterstack_severity.high.id, step_members = [{ type = "current_on_call" }] }]
}

resource "betterstack_catalog_relation" "routing" {
  name = "Service routing"
  attributes = [
    { name = "Service", primary = true },
    { name = "Escalation policy" },
  ]
}

resource "betterstack_catalog_record" "payments" {
  catalog_relation_id = betterstack_catalog_relation.routing.id
  attributes = [
    { attribute = { name = "Service" }, values = [{ type = "String", value = "payments-api" }] },
    { attribute = { name = "Escalation policy" }, values = [{ type = "EscalationPolicy", item_id = betterstack_escalation_policy.payments.id }] },
  ]
}
