# Call and text people for critical incidents
resource "betterstack_severity" "critical" {
  name = "Critical"
  call = true
  sms  = true
}

# Group severities
resource "betterstack_severity_group" "customer_facing" {
  name = "Customer-facing"
}

resource "betterstack_severity" "outage" {
  name              = "Customer-facing outage"
  call              = true
  severity_group_id = betterstack_severity_group.customer_facing.id
}
