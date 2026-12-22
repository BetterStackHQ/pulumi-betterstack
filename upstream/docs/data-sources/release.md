---
page_title: "betterstack_release Data Source - terraform-provider-betterstack"
subcategory: "Errors"
description: |-
  A release of an error-tracking application, detected automatically or registered through the API so it appears the moment it deploys.
---

# betterstack_release (Data Source)

A release of an error-tracking application, detected automatically or registered through the API so it appears the moment it deploys.

## Example Usage

```terraform
data "betterstack_release" "example" {
  application_id = "12345"
}
```

## Schema

### Lookup

Set `id`, or filter attributes matching exactly one record.

- `id` (String) Look up by id.
- `version` (String) Release version or commit ref.
- `application_id` (String) IDs of the applications to register this release on. For a connected application, the release is registered on the application it's connected to. Leave it out to register the release on every application already reporting this version. When no application reports this version, nothing is registered and the response is still 201.

### Read-Only

- `environment` (List of String) Environments this release was deployed to. A single string is accepted too. Added to any environments the release already has.
- `application_name` (String) Name of the application this release belongs to. `null` when you can view errors but not applications.
- `environments` (List of String) Environments this release was deployed to. Registering only a version, without `applications`, adds the environment to that version's release on every application that has one.
- `origin` (String) How the release first became known.
  - `detected`: The release was found in the first event that carries its version.
  - `reported`: The release was registered through this API, MCP or the Sentry CLI.
- `first_seen_at` (String (RFC 3339)) When the release was registered or first seen in an event, whichever came first. Later registrations and events don't change it.
- `last_seen_at` (String (RFC 3339)) When an event last carried the release. A registered release shows its registration time until its first event.
- `created_at` (String (RFC 3339)) When the release was created.
- `updated_at` (String (RFC 3339)) When the release was last updated.
- `team_id` (String) The ID of the team the release is for, such as `t123`. Get it via [List teams](https://betterstack.com/docs/uptime/api/teams/list/). When you send only a version, the release is registered only on this team's applications.
