# Register a release of an application
resource "betterstack_application" "web" {
  name     = "web-app"
  platform = "ruby_errors"
}

resource "betterstack_release" "v1_2_3" {
  version        = "v1.2.3"
  application_id = betterstack_application.web.id
  environment    = ["production"]
}

# Register a commit deployed to staging
resource "betterstack_release" "staging" {
  version        = "9f3c2a1"
  application_id = betterstack_application.web.id
  environment    = ["staging"]
}
