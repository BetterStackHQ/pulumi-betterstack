provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_ssh_key" "example" {
  slug       = "my-laptop"
  public_key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIEF0uIiLF54lpavoiG7O95cChLJ80vbi0Nh08Kf3+G/a me@example.com"
  team_id    = "t123"
}
