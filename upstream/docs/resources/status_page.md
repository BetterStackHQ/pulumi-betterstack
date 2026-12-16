---
page_title: "betterstack_status_page Resource - terraform-provider-betterstack"
subcategory: "Incidents"
description: |-
  A public or private status page that communicates service health to your users.
---

# betterstack_status_page (Resource)

A public or private status page that communicates service health to your users.

~> Destroying a status page deletes its data for good, so `deletion_protection` is on by default: Terraform refuses to destroy or replace it until you set `deletion_protection = false` and apply.

-> Replaces `betteruptime_status_page`. Existing state moves over with a `moved {}` block; see the [migration guide](../guides/migration.md).

## Example Usage

### Serve a status page from your own domain

```terraform
resource "betterstack_status_page" "public" {
  company_name      = "Example, Inc."
  company_url       = "https://example.org"
  subdomain         = "example-inc-status"
  custom_domain     = "status.example.org"
  timezone          = "UTC"
  design            = "v2"
  theme             = "system"
  subscribable      = true
  automatic_reports = true
}
```

### Show monitors in sections

```terraform
resource "betterstack_monitor" "website" {
  url                = "https://uptime.betterstack.com"
  pronounceable_name = "Website"
}

resource "betterstack_monitor" "api" {
  url                   = "https://uptime.betterstack.com/api/v2/monitors"
  monitor_type          = "expected_status_code"
  expected_status_codes = [401]
  pronounceable_name    = "API"
}

resource "betterstack_status_page" "services" {
  company_name = "Example, Inc."
  subdomain    = "example-inc-services"
  timezone     = "UTC"
  sections = [
    { name = "Website", resources = [{ resource_type = "Monitor", resource_id = betterstack_monitor.website.id, public_name = "Website", widget_type = "history" }] },
    { name = "API", resources = [{ resource_type = "Monitor", resource_id = betterstack_monitor.api.id, public_name = "Public API", widget_type = "response_times" }] },
  ]
}
```

## Schema

### Required

- `company_name` (String) Company name shown on the page.
- `subdomain` (String) Subdomain of the page's default address. Must be unique across Better Stack, up to 63 characters of letters, digits, dashes and underscores.
- `timezone` (String) Time zone the page shows times in, as an IANA name such as `Europe/Prague`. A short name such as `Tokyo` is also accepted.

### Optional

- `deletion_protection` (Boolean) Whether destroying or replacing this status page is refused. Defaults to `true`. Set it to `false` and apply before you delete or replace it on purpose. The setting is kept in state and never sent to Better Stack.
- `organization_id` (String, Forces replacement) The ID of the organization the page belongs to, such as `123`. Get the ID from `organization_id` in [List teams](https://betterstack.com/docs/uptime/api/teams/list/). Required on create when you sign in with OAuth and can access more than one organization.
- `company_url` (String) Company website URL.
- `custom_domain` (String) A host name you own to serve the page from, such as `status.example.com`. Point its CNAME record to `statuspage.betteruptime.com`.
- `contact_url` (String) URL visitors can use to get in touch, such as a support page or a `mailto:` address like `mailto:support@example.com`.
- `logo_url` (String) The logo shown in light mode. Responses return the URL of the stored logo. Accepts the URL of an image under 20 MB, and we fetch the logo from it. Remove the argument to remove the logo.
- `dark_logo_url` (String) The logo shown in dark mode. Responses return the URL of the stored logo. Accepts the URL of an image under 20 MB, and we fetch the logo from it. Remove the argument to remove the logo.
- `logo_remote_url` (String) The URL the light mode logo was fetched from. Remove the argument to remove the logo. When you send this and `logo_url`, `logo_url` is used.
- `dark_logo_remote_url` (String) The URL the dark mode logo was fetched from. Remove the argument to remove the logo. When you send this and `dark_logo_url`, `dark_logo_url` is used.
- `favicon_remote_url` (String) The URL the favicon was fetched from. Accepts the URL of an image under 20 MB, and we fetch the favicon from it. Remove the argument to remove the favicon.
- `custom_css` (String) Custom CSS added to the page.
- `custom_javascript` (String) Custom JavaScript added to the page.
- `google_analytics_id` (String) Your Google Analytics ID, such as `G-XXXXXXXX`. Must start with `G-`, `UA-` or `GTM-`.
- `min_incident_length` (Number) Shortest incident the page shows, in seconds. `0` shows every incident. Must be less than a year. Defaults to `0`.
- `subscribable` (Boolean) Whether visitors can subscribe to updates. Defaults to `false`.
- `hide_from_search_engines` (Boolean) Whether to hide the page from search engines with a `noindex` tag. Defaults to `false`.
- `password_enabled` (Boolean, Computed) Whether visitors need a password to view the page. Off unless you turn it on or set `password`. Turning it on needs a password, sent in `password` or saved earlier.
- `password` (String, Sensitive) The password visitors enter to view the page. Never returned. Sending a password turns on `password_enabled`, unless the same request sends `password_enabled`. An empty password removes the password and turns off `password_enabled`. An empty password sent with `password_enabled` set to `true` is refused. Better Stack never returns it, so Terraform keeps the value you set.
- `require_sso` (Boolean) Whether visitors must sign in with SSO to view the page. Needs SSO set up for your organization, and can't be on together with `password_enabled`. Defaults to `false`.
- `published` (Boolean) Whether the page is published and publicly visible. An unpublished page is a draft. Publishing a draft fails when the organization already has as many published status pages as its plan allows. Defaults to `true`.
- `history` (Number) Number of days of history the page shows, from 7 to 365. Defaults to `90`.
- `treat_not_monitored_as_operational` (Boolean) Whether the days a resource wasn't monitored show as operational in its history and count toward its uptime, instead of showing as not monitored. Defaults to `false`.
- `design` (String) Page design. Defaults to `v1`.
  - `v1`: The classic design.
  - `v2`: The modern design.
- `theme` (String) Color theme. Only the `v2` design uses it. Valid values: `light`, `dark`, `system`. Defaults to `light`.
- `layout` (String) Header layout of the page. Only the `v2` design uses it. Valid values: `vertical`, `horizontal`. Defaults to `vertical`.
- `automatic_reports` (Boolean) Whether status page reports are created automatically for new incidents. Defaults to `false`.
- `status_page_group_id` (String) The ID of the status page group the page belongs to. Get the ID via [List status page groups](https://betterstack.com/docs/uptime/api/list-all-status-page-groups/).
- `whitelabeled` (Boolean) Whether to remove Better Stack branding from the page. Defaults to `false`.
- `announcement` (String) Announcement banner text.
- `announcement_embed_visible` (Boolean) Whether the embeddable widget shows the announcement. Defaults to `true`.
- `announcement_embed_link` (String) Link the announcement points to on the embeddable widget. Defaults to the status page.
- `announcement_embed_css` (String) Your own CSS for the announcement on the embeddable widget.
- `navigation_links` (Attributes List, Computed) Up to four links in the page's navigation, each with `text` and `href`. Only the `v2` design shows them. An empty list removes them all. (see [below for nested schema](#nestedatt--navigation_links))
- `ip_allowlist` (List of String, Computed) IP addresses or CIDR ranges allowed to view the page. Entries starting with `#` are comments. Set it to `[]` to let anyone view it.
- `sections` (Attributes List, Computed) The page's sections and their resources, in display order. Only an update accepts it. Sending it replaces the whole structure, and sections and resources are matched by `id`. A section or resource without an `id` is created, and one you leave out is removed from the page. Removing a resource doesn't change the monitor or other resource it shows. An attribute you leave out of a resource keeps its value. Leave `sections` out to keep the structure as it is. In Terraform, an item without an id keeps the id of the existing item with the same `name`, so a reorder or a move updates it in place. An item that matches none keeps the id of the existing item at its position when no other item took that one, so a rename updates it in place too. (see [below for nested schema](#nestedatt--sections))

### Read-Only

- `id` (String) The ID of this status page.
- `favicon_url` (String) The icon browsers show in the page's tab, as the URL of the stored favicon. Only the `v2` design shows it.
- `aggregate_state` (String) The page's overall status.
  - `operational`: No resource on the page is down, degraded or in maintenance.
  - `degraded`: A resource is degraded and none is down.
  - `downtime`: A resource is down.
  - `maintenance`: A resource is in maintenance and none is down or degraded.
- `public_url` (String) The address visitors open the page at.
- `created_at` (String (RFC 3339)) When the status page was created.
- `updated_at` (String (RFC 3339)) When the status page was last updated.

<a id="nestedatt--navigation_links"></a>
### Nested Schema for `navigation_links`

Optional:

- `text` (String) The link's text, such as `Maintenance`.
- `href` (String) Where the link goes, a full URL, or `/`, `/maintenance` or `/incidents` for the status page's own pages.

<a id="nestedatt--sections"></a>
### Nested Schema for `sections`

Optional:

- `id` (String) The section's ID. Leave it out for a new section. Send the ID to keep the section, even when you move it.
- `name` (String) Section name.
- `resources` (Attributes List) The section's resources, in display order. Leave it out to keep the section's resources as they are. A new section starts empty. In Terraform, an item without an id keeps the id of the existing item with the same `resource_type` and `resource_id`, or else the same `resource_type` and `public_name`, so a reorder or a move updates it in place. (see [below for nested schema](#nestedatt--sections--resources))

<a id="nestedatt--sections--resources"></a>
### Nested Schema for `sections.resources`

Optional:

- `id` (String) The resource's ID. Leave it out for a new resource. Send the ID to keep the resource and its subscribers, even when you move it to another section.
- `resource_type` (String) Type of the underlying resource. Required for a new resource.
  - `Monitor`: Shows a monitor.
  - `MonitorGroup`: Shows a monitor group.
  - `Heartbeat`: Shows a heartbeat.
  - `HeartbeatGroup`: Shows a heartbeat group.
  - `WebhookIntegration`: Shows an integration that creates incidents from another tool's alerts, such as Datadog or Grafana.
  - `EmailIntegration`: Shows an e-mail integration.
  - `IncomingWebhook`: Shows an incoming webhook.
  - `AmazonSnsIntegration`: Shows an Amazon SNS integration.
  - `ManuallyTrackedItem`: Shows a manually tracked item, which we create when you leave out `resource_id`.
  - `LogsChart`: Shows a dashboard chart, given in `chart_id`.
  - `CatalogReference`: Shows a catalog value, given in `catalog_reference`.
  - `ThirdPartyService`: Shows the status of a third-party service. A third-party service resource can only be added in the status page editor. When you send the resource back with its `id`, it keeps the services it shows.
- `resource_id` (String) ID of the underlying monitor, heartbeat, group or other record. Required for a new resource. A `ManuallyTrackedItem` doesn't need it, since we create the item for you. A `LogsChart` resource shows the chart in `chart_id` instead, and a `CatalogReference` resource the value in `catalog_reference`. `resource_id` is `null` for both. A `resource_id` sent for either is refused.
- `catalog_reference` (Attributes) For a `CatalogReference` resource, the catalog value it shows, as on a status page resource. Send it in place of `resource_id`, and the value is found, or created if it doesn't exist yet. `null` for every other type. (see [below for nested schema](#nestedatt--sections--resources--catalog_reference))
- `chart_id` (String) For a `LogsChart` resource, the ID of the dashboard chart it shows, as on a status page resource. The chart must be on one of your organization's dashboards. `null` for every other type.
- `public_name` (String) Name shown publicly. Required for a new resource.
- `explanation` (String) Text shown to visitors in a tooltip next to the resource.
- `widget_type` (String) How the resource is shown on the page.
  - `plain`: Shows only the current status.
  - `history`: Shows the current status and a history of it.
  - `intraday_history`: Shows the current status and a detailed history of it.
  - `response_times`: Shows a history of the status and a response times chart, for a monitor or a logs chart.
  - `intraday_response_times`: Shows a detailed history of the status and a response times chart, for a monitor or a logs chart.
  - `chart_only`: Shows only the chart, for a logs chart.
- `mark_as_down_for` (String) Which incidents, past and open, mark this resource down. The setting has no effect on a `ManuallyTrackedItem`, which has no incidents.
  - `no_incident`: No incident marks the resource down.
  - `any_incident`: Every incident of the resource marks it down.
  - `incident_matching_metadata`: An incident marks the resource down when its metadata matches `mark_as_down_metadata_rule`.
- `mark_as_down_metadata_rule` (Attributes) Metadata rule used when `mark_as_down_for` is `incident_matching_metadata`, as on a status page resource. A user is `u123` or their e-mail, and a team is `t123`. Get a user's ID via [List team members](https://betterstack.com/docs/uptime/api/team-members/list/), and a team's ID via [List teams](https://betterstack.com/docs/uptime/api/teams/list/). The setting has no effect on a `ManuallyTrackedItem`, which has no incidents. (see [below for nested schema](#nestedatt--sections--resources--mark_as_down_metadata_rule))
- `mark_as_degraded_for` (String) Which incidents, past and open, mark this resource degraded. The setting has no effect on a `ManuallyTrackedItem`, which has no incidents.
  - `no_incident`: No incident marks the resource degraded.
  - `any_incident`: Every incident of the resource marks it degraded.
  - `incident_matching_metadata`: An incident marks the resource degraded when its metadata matches `mark_as_degraded_metadata_rule`.
- `mark_as_degraded_metadata_rule` (Attributes) Metadata rule used when `mark_as_degraded_for` is `incident_matching_metadata`, in the shape of `mark_as_down_metadata_rule`. The setting has no effect on a `ManuallyTrackedItem`, which has no incidents. (see [below for nested schema](#nestedatt--sections--resources--mark_as_degraded_metadata_rule))

<a id="nestedatt--sections--resources--catalog_reference"></a>
### Nested Schema for `sections.resources.catalog_reference`

Optional:

- `key` (String) The catalog relation's name.
- `value` (Attributes) The catalog value to show, a plain string or a catalog item. (see [below for nested schema](#nestedatt--sections--resources--catalog_reference--value))

<a id="nestedatt--sections--resources--catalog_reference--value"></a>
### Nested Schema for `sections.resources.catalog_reference.value`

Optional:

- `type` (String) `String` for a plain value, or the type of the catalog item, such as `User` or `Team`.
- `value` (String) The plain value, when `type` is `String`.
- `item_id` (String) The catalog item's ID, when `type` isn't `String`. A user is `u123` or their e-mail, and a team is `t123`.
- `name` (String) The catalog item's name. Set it instead of `item_id` to find the item.
- `email` (String) The user's e-mail, when `type` is `User`. Set it instead of `item_id` to find the user.

<a id="nestedatt--sections--resources--mark_as_down_metadata_rule"></a>
### Nested Schema for `sections.resources.mark_as_down_metadata_rule`

Optional:

- `key` (String) The incident metadata key to match.
- `values` (Attributes List) The values to match. An incident matches when its metadata under `key` holds one of them. (see [below for nested schema](#nestedatt--sections--resources--mark_as_down_metadata_rule--values))

<a id="nestedatt--sections--resources--mark_as_down_metadata_rule--values"></a>
### Nested Schema for `sections.resources.mark_as_down_metadata_rule.values`

Optional:

- `type` (String) `String` for a plain value, or the type of the catalog item, such as `User` or `Team`.
- `value` (String) The plain value, when `type` is `String`.
- `item_id` (String) The catalog item's ID, when `type` isn't `String`. A user is `u123` or their e-mail, and a team is `t123`. Get the user ID via [List team members](https://betterstack.com/docs/uptime/api/team-members/list/).
- `name` (String) The catalog item's name. Set it instead of `item_id` to find the item.
- `email` (String) The user's e-mail, when `type` is `User`. Set it instead of `item_id` to find the user.

<a id="nestedatt--sections--resources--mark_as_degraded_metadata_rule"></a>
### Nested Schema for `sections.resources.mark_as_degraded_metadata_rule`

Optional:

- `key` (String) The incident metadata key to match.
- `values` (Attributes List) The values to match. An incident matches when its metadata under `key` holds one of them. (see [below for nested schema](#nestedatt--sections--resources--mark_as_degraded_metadata_rule--values))

<a id="nestedatt--sections--resources--mark_as_degraded_metadata_rule--values"></a>
### Nested Schema for `sections.resources.mark_as_degraded_metadata_rule.values`

Optional:

- `type` (String) `String` for a plain value, or the type of the catalog item, such as `User` or `Team`.
- `value` (String) The plain value, when `type` is `String`.
- `item_id` (String) The catalog item's ID, when `type` isn't `String`. A user is `u123` or their e-mail, and a team is `t123`. Get the user ID via [List team members](https://betterstack.com/docs/uptime/api/team-members/list/).
- `name` (String) The catalog item's name. Set it instead of `item_id` to find the item.
- `email` (String) The user's e-mail, when `type` is `User`. Set it instead of `item_id` to find the user.

-> The `logo_url`, `logo_remote_url`, `dark_logo_url`, `dark_logo_remote_url` and `favicon_remote_url` attributes must be absolute URLs, or the change is refused. Leaving out an image's fields keeps the image.

## Import

Import an existing status page by its ID.

With Terraform 1.5 or later, use an `import` block:

```terraform
import {
  to = betterstack_status_page.example
  id = "12345"
}
```

Or run `terraform import`:

```shell
terraform import betterstack_status_page.example 12345
```
