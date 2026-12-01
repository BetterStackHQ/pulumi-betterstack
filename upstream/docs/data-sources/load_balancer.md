---
page_title: "betterstack_load_balancer Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A managed load balancer that spreads TCP, UDP, HTTP and HTTPS traffic over your servers. A load balancer has services that listen for traffic and targets that receive it.
---

# betterstack_load_balancer (Data Source)

A managed load balancer that spreads TCP, UDP, HTTP and HTTPS traffic over your servers. A load balancer has services that listen for traffic and targets that receive it.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_load_balancer" "example" {
  status = "provisioning"
}
```

## Schema

### Lookup

Set `id`, or filter attributes matching exactly one record.

- `id` (String) Look up by id.
- `name` (String) The load balancer's name.
- `status` (String) The load balancer's state.
  - `provisioning`: We're starting the load balancer.
  - `running`: The load balancer is ready. `status_message` reports any problem. `config_applied_at` says when we last applied your configuration.
  - `rescaling`: We're changing the load balancer's type. The load balancer returns to `running` even when the change didn't finish. The load balancer's events say how the change went.
  - `failed`: We couldn't create the load balancer. `status_message` says why.
  - `destroyed`: The load balancer is deleted.

### Read-Only

- `id` (String) The load balancer's ID, a UUID.
- `type` (String) The load balancer's type, such as `LB1`.
- `algorithm` (String) How the load balancer picks a target for each connection.
  - `round_robin`: Sends each new connection to the next target in turn.
  - `least_connections`: Sends each new connection to the target with the fewest open connections.
  - `source_ip`: Sends all connections from one client IP to the same target.
- `status_message` (String) What went wrong while we created or configured the load balancer, or what's wrong with it now. Is `null` when there's nothing to report.
- `public_ips` (Attributes List) The load balancer's public IP addresses, one IPv4 and one IPv6. (see [below for nested schema](#nestedatt--public_ips))
- `private_ips` (Attributes List) The load balancer's private IP in each attached network. (see [below for nested schema](#nestedatt--private_ips))
- `network_ids` (Set of String) The IDs of the networks attached to the load balancer.
- `firewall_ids` (Set of String) The IDs of the firewalls attached to the load balancer, at most one.
- `services` (Attributes List) The services that listen for traffic, with their settings and the latest health of each target. Add, update or remove them with `betterstack load-balancer-service`. (see [below for nested schema](#nestedatt--services))
- `targets` (Attributes List) The targets you added. A `label_selector` target shows as one entry, not one per matching server. (see [below for nested schema](#nestedatt--targets))
- `config_applied_at` (String (RFC 3339)) When we last applied the configuration to the load balancer, or `null` until we first apply it.
- `term` (String) The billing term.
  - `monthly`: Billed every month.
  - `annual`: Paid for a year.
- `created_at` (String (RFC 3339)) When the load balancer was created.
- `updated_at` (String (RFC 3339)) When the load balancer was last updated.
- `team_id` (String) The ID of the team that owns the load balancer.
- `metadata` (Dynamic) Your own tags as string pairs.

<a id="nestedatt--public_ips"></a>
### Nested Schema for `public_ips`

Read-Only:

- `ip` (String)
- `type` (String)

<a id="nestedatt--private_ips"></a>
### Nested Schema for `private_ips`

Read-Only:

- `network_id` (String)
- `ip_address` (String)

<a id="nestedatt--services"></a>
### Nested Schema for `services`

Read-Only:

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

Read-Only:

- `service_id` (String)
- `server_id` (String)
- `state` (String) Valid values: `up`, `down`, `unknown`.
- `state_changed_at` (String (RFC 3339))
- `status_message` (String)

<a id="nestedatt--services--health_check"></a>
### Nested Schema for `services.health_check`

Read-Only:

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

Read-Only:

- `id` (String)
- `type` (String) Valid values: `server`, `label_selector`.
- `server_id` (String)
- `selector` (String) Written as JSON, with jsonencode().
- `use_private_ip` (Boolean)
- `created_at` (String (RFC 3339))
- `updated_at` (String (RFC 3339))
