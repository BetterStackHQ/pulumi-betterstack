---
page_title: "betterstack_errors_github_integration Data Source - terraform-provider-betterstack"
subcategory: "Errors"
description: |-
  An Error tracking GitHub integration, which links your GitHub repositories to Error tracking.
---

# betterstack_errors_github_integration (Data Source)

An Error tracking GitHub integration, which links your GitHub repositories to Error tracking.

-> The API describes no create/delete for this object, so the data source is its only Terraform surface.

## Example Usage

```terraform
data "betterstack_errors_github_integration" "example" {
  account_login = "acme"
}
```

## Schema

### Lookup

Set `id`, or filter attributes matching exactly one record.

- `id` (String) Look up by id.
- `account_login` (String) The GitHub user or organization the Better Stack GitHub App is installed on.

### Optional

- `team_id` (String) ID of the team the GitHub account is connected to, such as `t123`. Defaults to the provider's `team_id`. Set it to look the object up in another team.

### Read-Only

- `account_type` (String) Whether the GitHub account is an organization or a user. Valid values: `Organization`, `User`.
- `status` (String) The state of the GitHub App on this account.
  - `active`: The GitHub App works on this account.
  - `suspended`: The account's owner suspended the GitHub App on GitHub.
- `can_create_pull_requests` (Boolean) Whether the GitHub App can push branches and open pull requests. The value is `false` until the account's owner accepts the updated GitHub App permissions on GitHub.
- `settings_url` (String) The GitHub page where the account's owner picks which repositories the GitHub App can access.
- `repositories` (Attributes List) The repositories of this GitHub account the team uses. (see [below for nested schema](#nestedatt--repositories))
- `team_name` (String) Name of the team the GitHub account is connected to.

<a id="nestedatt--repositories"></a>
### Nested Schema for `repositories`

Read-Only:

- `id` (String) ID of the repository.
- `full_name` (String) The repository's owner and name, such as `acme/api`.
- `default_branch` (String) The repository's default branch.
