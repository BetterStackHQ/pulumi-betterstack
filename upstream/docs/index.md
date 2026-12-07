---
page_title: "Better Stack Provider"
description: |-
  Manage Better Stack resources for Cloud, uptime monitoring, on-call, telemetry and error tracking with one provider and one global API token.
---

# Better Stack Provider

The `betterstack` provider manages [Better Stack](https://betterstack.com) resources. The provider covers Cloud's servers,
networking, storage, managed services and Kubernetes, as well as uptime monitors, heartbeats, on-call and
escalation, status pages, log sources, collectors, dashboards, error tracking and everything else in the
Better Stack API, with 93 resources, 113 data sources
and one global API token.

Moving from the `better-uptime` or `logtail` provider? See the
[migration guide](guides/migration.md).

## Example Usage

```terraform
terraform {
  required_providers {
    betterstack = {
      source = "BetterStackHQ/betterstack"
    }
  }
}

provider "betterstack" {
  # Falls back to the BETTERSTACK_API_TOKEN environment variable.
  api_token = var.betterstack_api_token
}

variable "betterstack_api_token" {
  type      = string
  sensitive = true
  default   = null
}

resource "betterstack_monitor" "example" {
  url = "https://uptime.betterstack.com"
}
```

Monitors, heartbeats, sources and some other resources start with `deletion_protection = true`, so
`terraform destroy` stops at them until you set it to `false` and run `terraform apply`.

## API tokens

A global API token works with every resource. Create one in [Better Stack → API tokens → Global tokens](https://betterstack.com/settings/global-api-tokens),
and set `team_id` when it can reach several teams.

Create a team API token in [Better Stack → API tokens → Team-based tokens](https://betterstack.com/settings/api-tokens/0).
A team API token works only with the product it was created for:

- A Cloud API token works with Cloud's servers, networking, storage, managed services and Kubernetes.
- An Incidents API token works with uptime monitoring, on-call, status pages, team members and roles.
- A Telemetry API token works with sources, collectors, dashboards, metrics, error tracking and ClickHouse connections of its own team.

Teams need a global API token. With another product's resources, a team API token
is refused with `401 Invalid Team API token`, though the token itself is valid. To manage more than one product with team
API tokens, configure the provider once per product and pick it on each resource:

```terraform
provider "betterstack" {
  alias     = "incidents"
  api_token = var.incidents_api_token
}

provider "betterstack" {
  alias     = "telemetry"
  api_token = var.telemetry_api_token
}

resource "betterstack_monitor" "website" {
  provider     = betterstack.incidents
  url          = "https://example.com"
  monitor_type = "status"
}

resource "betterstack_source" "app" {
  provider = betterstack.telemetry
  name     = "App"
  platform = "http"
}
```

## Schema

### Optional

- `api_token` (String, Sensitive) Better Stack API token. Falls back to the `BETTERSTACK_API_TOKEN` environment variable.
- `endpoint` (String) The API base URL to use instead of Better Stack's, such as a test server.
- `api_retry_max` (Number) How many times a failed request is retried. Defaults to `4`.
- `api_retry_wait_min` (Number) The shortest wait before a retry, in seconds. Defaults to `10`.
- `api_retry_wait_max` (Number) The longest wait before a retry, in seconds, also when Better Stack asks to wait longer. Defaults to `300`.
- `api_timeout` (Number) How long one request may take, in seconds. Defaults to `60`, and `0` turns the timeout off.
- `api_rate_limit` (Number) The most requests per second. Defaults to `8`, and `0` turns the limit off.
- `api_rate_burst` (Number) How many requests may go out at once above the rate. Defaults to twice the rate, at least `10`, when set to `0`.
- `team_id` (String) Selects the team when the API token can reach several.
- `availability_zone` (String) Use the zone your resources are in, such as `us-west-2a`. Each zone is separate. Falls back to the BETTERSTACK_AVAILABILITY_ZONE environment variable.

Retry waits can't be negative, and `api_retry_wait_min` can't be more than `api_retry_wait_max`.
A create, or another change that isn't safe to repeat, is retried only after Better Stack answers
that too many requests were sent, never after a network error.
