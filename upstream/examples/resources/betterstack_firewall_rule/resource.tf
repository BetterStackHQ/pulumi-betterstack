provider "betterstack" {
  availability_zone = "us-west-2a"
}

# Allow SSH and HTTPS from anywhere
resource "betterstack_firewall" "web" {
  name    = "web"
  team_id = "t123"
}

resource "betterstack_firewall_rule" "ssh" {
  firewall_id  = betterstack_firewall.web.id
  direction    = "inbound"
  protocol     = "tcp"
  ip_addresses = ["0.0.0.0/0", "::/0"]
  port_from    = 22
}

resource "betterstack_firewall_rule" "https" {
  firewall_id  = betterstack_firewall.web.id
  direction    = "inbound"
  protocol     = "tcp"
  ip_addresses = ["0.0.0.0/0", "::/0"]
  port_from    = 443
}
