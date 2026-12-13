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
  name    = "web-balancer"
  type    = "LB1"
  team_id = "t123"
}
```

## Schema

### Required

- `name` (String) The load balancer's name. Must be unique among your organization's load balancers that aren't `failed` or `destroyed`.
- `type` (String) The load balancer's type, such as `LB1`. Get the types via [List load balancer types](https://betterstack.com/docs/cloud/api/load-balancer-types/list-load-balancer-types/).

### Optional

- `algorithm` (String) How the load balancer picks a target for each connection. Defaults to `round_robin`.
  - `round_robin`: Sends each new connection to the next target in turn.
  - `least_connections`: Sends each new connection to the target with the fewest open connections.
  - `source_ip`: Sends all connections from one client IP to the same target.
- `metadata` (Map of String, Computed) Your own tags, as string keys and values. At most 10. An update replaces every tag, so an empty object removes every tag.
- `network_ids` (Set of String, Computed) The IDs of the networks attached to the load balancer.
- `firewall_ids` (Set of String, Computed) The IDs of the firewalls attached to the load balancer, at most one.
- `term` (String) The billing term. A change applies at once, from `monthly` to `annual` or back. Billing ends the current term and starts the new one. Defaults to `monthly`.
  - `monthly`: Billed each month.
  - `annual`: Paid for a year at a time.
- `team_id` (String, Forces replacement) The ID of the team that owns the load balancer. Defaults to the provider's `team_id`. Required when the provider has none. Can't be changed after the load balancer is created.

### Read-Only

- `id` (String) The ID of this load balancer.
- `id` (String) The load balancer's ID, a UUID.
- `status` (String) The load balancer's state.
  - `provisioning`: We're starting the load balancer.
  - `running`: The load balancer is ready. `status_message` reports any problem. `config_applied_at` says when we last applied your configuration.
  - `rescaling`: We're changing the load balancer's type. The load balancer returns to `running` even when we couldn't apply its configuration yet. `status_message` then says why.
  - `failed`: We couldn't create the load balancer. `status_message` says why.
  - `destroyed`: The load balancer is deleted.
- `status_message` (String) What went wrong when we created or configured the load balancer, or what's wrong with it now. `null` when there's nothing to report.
- `public_ips` (Attributes List) The load balancer's public IP addresses, one IPv4 and one IPv6. (see [below for nested schema](#nestedatt--public_ips))
- `private_ips` (Attributes List) The load balancer's private IP in each attached network. (see [below for nested schema](#nestedatt--private_ips))
- `services` (Attributes List) The services that listen for traffic, with their settings and the latest health of each target. Add a service via [Create a load balancer service](https://betterstack.com/docs/cloud/api/load-balancer-services/create-load-balancer-service/). (see [below for nested schema](#nestedatt--services))
- `targets` (Attributes List) The targets that receive the traffic. A `label_selector` target is one entry, however many servers match it. (see [below for nested schema](#nestedatt--targets))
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

- `id` (String) The service's ID.
- `protocol` (String) The protocol the service listens for.
  - `tcp`: Forwards TCP connections.
  - `http`: Forwards HTTP requests.
  - `https`: Decrypts HTTPS traffic with the service's certificates and forwards HTTP requests.
  - `udp`: Forwards UDP traffic.
- `listen_port` (Number) The port the service listens on.
- `destination_port` (Number) The port on the targets that traffic goes to.
- `redirect_http` (Boolean) Whether HTTP requests are redirected to this HTTPS service.
- `http_timeout_seconds` (Number) How long the service waits for a client or a target to send data during an HTTP request, in seconds.
- `sticky_sessions` (Boolean) Whether a cookie sends each client to the same target.
- `sticky_cookie_name` (String) The name of the sticky session cookie.
- `sticky_cookie_lifetime_seconds` (Number) How long the sticky session cookie lasts, in seconds.
- `proxy_protocol` (String) The PROXY protocol version the targets accept, or `disabled`. Valid values: `disabled`, `v1`, `v2`.
- `certificate_ids` (List of String) The IDs of the certificates the service presents.
- `target_health` (Attributes List) The latest health of each target. (see [below for nested schema](#nestedatt--services--target_health))
- `health_check` (Attributes) How the service checks that its targets are healthy. (see [below for nested schema](#nestedatt--services--health_check))
- `created_at` (String (RFC 3339)) When the service was created.
- `updated_at` (String (RFC 3339)) When the service was last updated.

<a id="nestedatt--services--target_health"></a>
### Nested Schema for `services.target_health`

Optional:

- `service_id` (String) The ID of the service.
- `server_id` (String) The ID of the target server.
- `state` (String) Whether the target is healthy.
  - `up`: The target passes its checks.
  - `down`: The target fails its checks.
  - `unknown`: We have no result for the target yet.
- `state_changed_at` (String (RFC 3339)) When `state` last changed, or `null`.
- `status_message` (String) Why the target is down, or `null`.

<a id="nestedatt--services--health_check"></a>
### Nested Schema for `services.health_check`

Optional:

- `protocol` (String) How we check the targets.
  - `tcp`: Checks that the target accepts a TCP connection.
  - `http`: Sends an HTTP request to the target.
- `port` (Number) The port we check.
- `interval_seconds` (Number) How often we check each target, in seconds.
- `timeout_seconds` (Number) The check timeout in seconds.
- `retries` (Number) How many checks in a row must fail before a target is down.
- `domain` (String) The hostname we send in the `Host` header of an HTTP check.
- `path` (String) The path an HTTP check requests.
- `response` (String) Text the response must contain.
- `status_codes` (String) The status codes that pass, separated by commas. In a pattern, `?` matches one digit and `*` any number of digits.
- `tls` (Boolean) Whether checks connect with TLS.

<a id="nestedatt--targets"></a>
### Nested Schema for `targets`

Optional:

- `id` (String) The target's ID.
- `type` (String) What the target points at.
  - `server`: One server, in `server_id`.
  - `label_selector`: Every server that has the tags in `selector`.
- `server_id` (String) The ID of the server to send traffic to.
- `selector` (String) The tags a server must have to receive traffic, as string pairs. A server must have every pair. Written as JSON, with jsonencode().
- `use_private_ip` (Boolean) Whether to send traffic to the servers' private IP on a network they share with the load balancer, instead of their public IP.
- `created_at` (String (RFC 3339)) When the target was added.
- `updated_at` (String (RFC 3339)) When the target was last updated.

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
