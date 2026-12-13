provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_ssh_key" "example" {
  slug       = "my-laptop"
  public_key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIEF0uIiLF54lpavoiG7O95cChLJ80vbi0Nh08Kf3+G/a me@example.com"
  team_id    = "t123"
}

resource "betterstack_network" "example" {
  name             = "internal"
  ip_prefix        = "10.0.0.0"
  ip_prefix_length = 16
  team_id          = "t123"
}

resource "betterstack_server" "example" {
  team_id     = "t123"
  name        = "web-1"
  server_type = "AM1"
  image       = "ubuntu-26-04"
  ssh_keys    = [betterstack_ssh_key.example.slug]
  network_ids = [betterstack_network.example.id]
}

resource "betterstack_volume" "example" {
  name      = "pvc-1769fb8d-6be3-4b70-810e-21004154a69b"
  size_gb   = 10
  server_id = betterstack_server.example.id
}

resource "betterstack_scheduled_volume_snapshot" "example" {
  volume_id = betterstack_volume.example.id
  frequency = "daily"
}
