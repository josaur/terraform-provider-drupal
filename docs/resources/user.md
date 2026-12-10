---
page_title: "drupal_user Resource - Drupal"
subcategory: ""
description: |-
  Manages a Drupal user account, for example a service account. Destroying the resource cancels the account the way the site is configured to: by default Drupal blocks it and keeps it, and the provider warns about that.
---

# drupal_user (Resource)

Manages a Drupal user account, for example a service account. Destroying the resource cancels the account the way the site is configured to: by default Drupal blocks it and keeps it, and the provider warns about that.

## Destroying a user

Drupal deletes an account according to its *account cancellation method* (*Configuration > People > Account settings*). The default **blocks** the account and keeps it, although the API reports success. The provider checks this and warns. The user name then stays taken, so creating the same user again fails until you import the blocked account.

## Roles

`roles` is authoritative: roles assigned in Drupal but not listed here are removed on the next apply. The built-in role `authenticated` is implicit and must not be listed.

## CiviCRM

On a site with CiviCRM, creating the user also creates a contact. The data source `civicrm_user_contact` of the `josaur/civicrm` provider finds it by `uid`.

## Example Usage

```terraform
data "drupal_role" "content_editor" {
  name = "content_editor"
}

# A service account. Without a password it cannot log in interactively.
resource "drupal_user" "reporting" {
  name  = "svc-reporting"
  mail  = "svc-reporting@example.org"
  roles = [data.drupal_role.content_editor.name]
}
```

## Schema

### Required

- `mail` (String) E-mail address. Drupal requires it to be unique.
- `name` (String) User name.

### Optional

- `password` (String, Sensitive) Password. It is stored in the Terraform state and never read back, so changes made in Drupal are not detected. Leave it out for accounts that only use API keys.
- `roles` (Set of String) Machine names of the roles of the user. The list is authoritative. The roles must already exist. Do not list `authenticated`.
- `status` (Boolean) Whether the account is active. Defaults to true.

### Read-Only

- `id` (String) UUID of the user.
- `uid` (Number) Numeric user ID.

## Import

By user name or UUID:

```shell
terraform import drupal_user.reporting svc-reporting
```
