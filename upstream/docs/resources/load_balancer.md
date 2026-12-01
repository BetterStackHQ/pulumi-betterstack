---
page_title: "betterstack_load_balancer Resource - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A managed load balancer that spreads TCP, UDP, HTTP and HTTPS traffic over your servers. A load balancer has services that listen for traffic and targets that receive it.
---

# betterstack_load_balancer (Resource)

A managed load balancer that spreads TCP, UDP, HTTP and HTTPS traffic over your servers. A load balancer has services that listen for traffic and targets that receive it.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

resource "betterstack_load_balancer" "example" {
  name    = "example"
  type    = "LB1"
  team_id = "t123"
}
```

## Schema

### Required

- `name` (String) The load balancer's name.
- `type` (String) The load balancer's type, such as `LB1`.
- `team_id` (String, Forces replacement) The ID of the team that owns the load balancer. Can't be changed after the load balancer is created.

### Optional

- `algorithm` (String) How the load balancer picks a target for each connection. Defaults to `round_robin`.
  - `round_robin`: Sends each new connection to the next target in turn.
  - `least_connections`: Sends each new connection to the target with the fewest open connections.
  - `source_ip`: Sends all connections from one client IP to the same target.
- `metadata` (Dynamic, Computed) Your own tags as string pairs. An update replaces all tags, so an empty object removes every tag.
- `network_ids` (Set of String, Computed) The IDs of the networks attached to the load balancer.
- `firewall_ids` (Set of String, Computed) The IDs of the firewalls attached to the load balancer, at most one.
- `term` (String) The billing term. A change applies at once, from `monthly` to `annual` or back. Billing ends the current term and starts the new one. Sending the current term changes nothing. Defaults to `monthly`.
  - `monthly`: Billed every month.
  - `annual`: Paid for a year.

### Read-Only

- `id` (String) The ID of this load balancer.
- `id` (String) The load balancer's ID, a UUID.
- `status` (String) The load balancer's state.
  - `provisioning`: We're starting the load balancer.
  - `running`: The load balancer is ready. `status_message` reports any problem. `config_applied_at` says when we last applied your configuration.
  - `rescaling`: We're changing the load balancer's type. The load balancer returns to `running` even when the change didn't finish. The load balancer's events say how the change went.
  - `failed`: We couldn't create the load balancer. `status_message` says why.
  - `destroyed`: The load balancer is deleted.
- `status_message` (String) What went wrong while we created or configured the load balancer, or what's wrong with it now. Is `null` when there's nothing to report.
- `public_ips` (Attributes List) The load balancer's public IP addresses, one IPv4 and one IPv6. (see [below for nested schema](#nestedatt--public_ips))
- `private_ips` (Attributes List) The load balancer's private IP in each attached network. (see [below for nested schema](#nestedatt--private_ips))
- `services` (Attributes List) The services that listen for traffic, with their settings and the latest health of each target. Add, update or remove them with `betterstack load-balancer-service`. (see [below for nested schema](#nestedatt--services))
- `targets` (Attributes List) The targets you added. A `label_selector` target shows as one entry, not one per matching server. (see [below for nested schema](#nestedatt--targets))
- `config_applied_at` (String (RFC 3339)) When we last applied the configuration to the load balancer, or `null` until we first apply it.
- `created_at` (String (RFC 3339)) When the load balancer was created.
- `updated_at` (String (RFC 3339)) When the load balancer was last updated.

<a id="nestedatt--public_ips"></a>
### Nested Schema for `public_ips`

Optional:

- `ip` (String)
- `type` (String)

<a id="nestedatt--private_ips"></a>
### Nested Schema for `private_ips`

Optional:

- `network_id` (String)
- `ip_address` (String)

<a id="nestedatt--services"></a>
### Nested Schema for `services`

Optional:

- `id` (String)
- `protocol` (String) Valid values: `tcp`, `http`, `https`, `udp`.
- `listen_port` (Number)
- `destination_port` (Number)
- `redirect_http` (Boolean)
- `http_timeout_seconds` (Number)
- `sticky_sessions` (Boolean)
- `sticky_cookie_name` (String)
- `sticky_cookie_lifetime_seconds` (Number)
- `proxy_protocol` (String) Valid values: `disabled`, `v1`, `v2`.
- `certificate_ids` (List of String)
- `target_health` (Attributes List) (see [below for nested schema](#nestedatt--services--target_health))
- `health_check` (Attributes) (see [below for nested schema](#nestedatt--services--health_check))
- `created_at` (String (RFC 3339))
- `updated_at` (String (RFC 3339))

<a id="nestedatt--services--target_health"></a>
### Nested Schema for `services.target_health`

Optional:

- `service_id` (String)
- `server_id` (String)
- `state` (String) Valid values: `up`, `down`, `unknown`.
- `state_changed_at` (String (RFC 3339))
- `status_message` (String)

<a id="nestedatt--services--health_check"></a>
### Nested Schema for `services.health_check`

Optional:

- `protocol` (String) Valid values: `tcp`, `http`.
- `port` (Number)
- `interval_seconds` (Number)
- `timeout_seconds` (Number)
- `retries` (Number)
- `domain` (String)
- `path` (String)
- `response` (String)
- `status_codes` (String)
- `tls` (Boolean)

<a id="nestedatt--targets"></a>
### Nested Schema for `targets`

Optional:

- `id` (String)
- `type` (String) Valid values: `server`, `label_selector`.
- `server_id` (String)
- `selector` (String) Written as JSON, with jsonencode().
- `use_private_ip` (Boolean)
- `created_at` (String (RFC 3339))
- `updated_at` (String (RFC 3339))

## Import

Import an existing load balancer by its ID. Get the ID from the [`betterstack_load_balancer` data source](../data-sources/load_balancer.md), which finds it by `name`.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_load_balancer.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_load_balancer.example 12345
```
