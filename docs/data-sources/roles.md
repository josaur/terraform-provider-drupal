---
page_title: "drupal_roles Data Source - Drupal"
subcategory: ""
description: |-
  Lists all Drupal roles.
---

# drupal_roles (Data Source)

Lists all Drupal roles.

## Example Usage

```terraform
data "drupal_roles" "all" {}

output "role_names" {
  value = [for role in data.drupal_roles.all.roles : role.name]
}
```

## Schema

### Read-Only

- `roles` (List of Object) All roles.
  - `id` (String) Same as `name`.
  - `is_admin` (Boolean) Whether the role has all permissions.
  - `label` (String) Label of the role.
  - `name` (String) Machine name of the role.
  - `permissions` (Set of String) Permissions of the role.
