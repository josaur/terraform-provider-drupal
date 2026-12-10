# terraform-provider-drupal

Manages Drupal user accounts with Terraform, through the JSON:API module of Drupal core. No custom Drupal code is needed.

| | Name | |
|---|---|---|
| Resource | `drupal_user` | Create, update and cancel accounts, assign roles |
| Resource | `drupal_role` | Track an existing role (import only) |
| Data source | `drupal_role` | One role with its permissions |
| Data source | `drupal_roles` | All roles |
| Data source | `drupal_user` | One account by name |

## Requirements on the Drupal site

- Modules **JSON:API** and **HTTP Basic Authentication** (both part of core) are enabled.
- JSON:API accepts writes: *Configuration > Web services > JSON:API > Accept all JSON:API create, read, update, and delete operations*.
- An account for Terraform with the permissions *Administer users* and *Administer permissions*. Such an account can give itself any role, so protect its password and only use HTTPS.

## Usage

```terraform
provider "drupal" {
  url      = "https://drupal.example.org" # or DRUPAL_URL
  username = "terraform"                  # or DRUPAL_USERNAME
  # password from DRUPAL_PASSWORD
}

resource "drupal_user" "reporting" {
  name  = "svc-reporting"
  mail  = "svc-reporting@example.org"
  roles = ["content_editor"]
}
```

Full documentation: [docs/](docs/index.md). More examples: [examples/](examples/).

## Limitations

### Roles are read-only

Drupal treats roles as configuration, and core only allows reading configuration over JSON:API and REST ([drupal.org #2300677](https://www.drupal.org/project/drupal/issues/2300677)). So the provider cannot create, change or delete roles. Create them in Drupal, then import them:

```terraform
import {
  to = drupal_role.api_reader
  id = "api_reader"
}

resource "drupal_role" "api_reader" {
  name        = "api_reader"
  permissions = ["access content"] # optional: fail the plan if Drupal differs
}
```

Destroying a `drupal_role` only removes it from the state.

### Destroying a user may only block it

Drupal handles the deletion of an account according to its *account cancellation method* (*Configuration > People > Account settings*). The default **blocks** the account and keeps it; the provider then warns, and the user name stays taken. Choose one of the delete methods if accounts should really be removed.

## Import

```shell
terraform import drupal_user.reporting svc-reporting   # user name or UUID
terraform import drupal_role.api_reader api_reader     # machine name
```

## Development

```shell
go build ./...
ci/start-drupal.sh docker 8080
TF_ACC=1 DRUPAL_URL=http://localhost:8080 DRUPAL_USERNAME=admin DRUPAL_PASSWORD=admin go test ./...
```
