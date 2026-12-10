---
page_title: "drupal_user Data Source - Drupal"
subcategory: ""
description: |-
  Fetches a Drupal user by name.
---

# drupal_user (Data Source)

Fetches a Drupal user by name.

## Example Usage

```terraform
data "drupal_user" "admin" {
  name = "admin"
}
```

## Schema

### Required

- `name` (String) User name.

### Read-Only

- `id` (String) UUID of the user.
- `mail` (String) E-mail address.
- `roles` (Set of String) Machine names of the roles.
- `status` (Boolean) Whether the account is active.
- `uid` (Number) Numeric user ID.
