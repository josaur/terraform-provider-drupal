---
page_title: "Drupal Provider"
description: |-
  Manages Drupal users through the JSON:API module and reads roles.
---

# Drupal Provider

Manages Drupal users through the JSON:API module and reads roles. It only uses modules of Drupal core, no custom code on the site.

## Example Usage

```terraform
terraform {
  required_providers {
    drupal = {
      source = "josaur/drupal"
    }
  }
}

# The password can also come from DRUPAL_PASSWORD.
provider "drupal" {
  url      = "https://drupal.example.org"
  username = "terraform"
}
```

## Preparing the Drupal site

1. Enable the modules **JSON:API** and **HTTP Basic Authentication** (*Extend*).
2. Allow writes: *Configuration > Web services > JSON:API*, choose *Accept all JSON:API create, read, update, and delete operations*.
3. Create an account for Terraform with the permissions *Administer users* and *Administer permissions* (needed to assign and read roles). Such an account can give itself any role, so treat its password like an administrator password and use HTTPS only.
4. Optional: if destroying a `drupal_user` should delete the account, change the *account cancellation method*. The default only blocks it.

## Schema

All settings can also come from environment variables.

### Optional

- `password` (String, Sensitive) Password of that account. Or set DRUPAL_PASSWORD.
- `url` (String) Base URL of the Drupal site. Or set DRUPAL_URL.
- `username` (String) Account used for HTTP basic authentication. Or set DRUPAL_USERNAME.


## Resources and data sources

| Type | Name | Purpose |
|---|---|---|
| Resource | [drupal_user](resources/user.md) | Create, update and cancel accounts, assign roles |
| Resource | [drupal_role](resources/role.md) | Track an existing role (import only) |
| Data source | [drupal_role](data-sources/role.md) | One role with its permissions |
| Data source | [drupal_roles](data-sources/roles.md) | All roles |
| Data source | [drupal_user](data-sources/user.md) | One account by name |

## Troubleshooting

| Message | Cause |
|---|---|
| `HTTP 405` when saving a user | JSON:API is still read-only |
| `not found. Is the jsonapi module enabled?` | The module is off, or the URL is wrong |
| `Drupal hid records from user` | The Terraform account lacks permissions |
| `HTTP 422 ... is already taken` | An account with this name or e-mail exists, possibly a blocked one |
