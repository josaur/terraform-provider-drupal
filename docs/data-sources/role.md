---
page_title: "drupal_role Data Source - Drupal"
subcategory: ""
description: |-
  Fetches a Drupal role by its machine name.
---

# drupal_role (Data Source)

Fetches a Drupal role by its machine name.

## Example Usage

```terraform
data "drupal_role" "content_editor" {
  name = "content_editor"
}

output "content_editor_permissions" {
  value = data.drupal_role.content_editor.permissions
}
```

## Schema

### Required

- `name` (String) Machine name of the role.

### Read-Only

- `id` (String) Same as `name`.
- `is_admin` (Boolean) Whether the role has all permissions.
- `label` (String) Label of the role.
- `permissions` (Set of String) Permissions of the role.
