---
page_title: "betterstack_load_balancer_service Data Source - terraform-provider-betterstack"
subcategory: "Cloud"
description: |-
  A port a load balancer listens on, with how it forwards the traffic to the load balancer's targets. Each service checks the targets' health on its own.
---

# betterstack_load_balancer_service (Data Source)

A port a load balancer listens on, with how it forwards the traffic to the load balancer's targets. Each service checks the targets' health on its own.

## Example Usage

```terraform
provider "betterstack" {
  availability_zone = "us-west-2a"
}

data "betterstack_load_balancer_service" "example" {
  load_balancer_id = "12345"
  id               = "12345"
}
```

## Schema

### Address

- `load_balancer_id` (String, Required) The ID of the parent this load balancer belongs to. Changing it replaces the resource.

### Required

- `id` (String) The ID of the load balancer service to look up.

### Read-Only

- `id` (String) The service's ID.
- `protocol` (String) The protocol the service listens for.
  - `tcp`: Forwards TCP connections.
  - `http`: Forwards HTTP requests.
  - `https`: Decrypts HTTPS traffic with the service's certificates and forwards HTTP requests. An `https` service requires at least one certificate in `certificate_ids`.
  - `udp`: Forwards UDP traffic. A `udp` service can't use certificates, `sticky_sessions`, `redirect_http` or `proxy_protocol`.
- `listen_port` (Number) The port the service listens on, 1–65535. Can't be `8402` or `9901`, which the load balancer uses itself. A `tcp` and a `udp` service can use the same port.
- `destination_port` (Number) The port on the targets that traffic goes to, 1–65535.
- `redirect_http` (Boolean) Whether HTTP requests are redirected to this HTTPS service. Only `https` services can redirect.
- `http_timeout_seconds` (Number) How long the service waits for a client or a target to send data during an HTTP request, in seconds, 5–600. Only `http` and `https` services use it.
- `sticky_sessions` (Boolean) Whether a cookie sends each client to the same target. Only `http` and `https` services can use sticky sessions.
- `sticky_cookie_name` (String) The name of the sticky session cookie, 1–64 letters, digits, underscores, dots or hyphens.
- `sticky_cookie_lifetime_seconds` (Number) How long the sticky session cookie lasts, 1–86400 seconds.
- `proxy_protocol` (String) The PROXY protocol version the targets accept, or `disabled`. A `udp` service can't use it. Valid values: `disabled`, `v1`, `v2`.
- `certificate_ids` (List of String) The IDs of the certificates the service presents. Get them via [List certificates](https://betterstack.com/docs/cloud/api/certificates/list-certificates/).
- `health_check` (Attributes) How the service checks that its targets are healthy. (see [below for nested schema](#nestedatt--health_check))
- `target_health` (Attributes List) The latest health of each target, updated about every 30 seconds. (see [below for nested schema](#nestedatt--target_health))
- `created_at` (String (RFC 3339)) When the service was created.
- `updated_at` (String (RFC 3339)) When the service was last updated.

<a id="nestedatt--health_check"></a>
### Nested Schema for `health_check`

Read-Only:

- `protocol` (String) How we check the targets.
  - `tcp`: Checks that the target accepts a TCP connection. The default for `tcp` and `udp` services.
  - `http`: Sends an HTTP request to the target. The default for `http` and `https` services. On a `tcp` or `udp` service, an `http` check needs its own `port`, different from `destination_port`.
- `port` (Number) The port we check, 1–65535. Defaults to `destination_port`.
- `interval_seconds` (Number) How often we check each target, 2–3600 seconds.
- `timeout_seconds` (Number) The check timeout in seconds, 1–60.
- `retries` (Number) How many checks in a row must fail before a target is down, 1–10.
- `domain` (String) The hostname we send in the `Host` header of an HTTP check.
- `path` (String) The path an HTTP check requests, starting with `/`, with no spaces or quotes.
- `response` (String) Text the response must contain, at most 255 characters with no line breaks or quotes.
- `status_codes` (String) The status codes that pass, separated by commas. In a pattern, `?` matches one digit and `*` any number of digits.
- `tls` (Boolean) Whether checks connect with TLS.

<a id="nestedatt--target_health"></a>
### Nested Schema for `target_health`

Read-Only:

- `service_id` (String) The ID of the service.
- `server_id` (String) The ID of the target server.
- `state` (String) Whether the target is healthy.
  - `up`: The target passes its checks.
  - `down`: The target fails its checks.
  - `unknown`: We have no result for the target yet.
- `state_changed_at` (String (RFC 3339)) When `state` last changed, or `null`.
- `status_message` (String) Why the target is down, or `null`.
