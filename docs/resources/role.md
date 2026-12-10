---
page_title: "drupal_role Resource - Drupal"
subcategory: ""
description: |-
  Tracks an existing Drupal role. It can only be imported: Drupal has no API to create, change or delete roles. Set `permissions` to make Terraform fail when the role in Drupal differs from what you expect. Destroying the resource only removes it from the state.
---

# drupal_role (Resource)

Tracks an existing Drupal role. It can only be imported: Drupal has no API to create, change or delete roles. Set `permissions` to make Terraform fail when the role in Drupal differs from what you expect. Destroying the resource only removes it from the state.

## Roles are read-only

Drupal treats roles as configuration, and core only allows reading configuration over JSON:API and REST ([drupal.org #2300677](https://www.drupal.org/project/drupal/issues/2300677)). Create the role in Drupal, then import it.

| Situation | Result |
|---|---|
| Resource without import | The plan fails |
| `permissions` or `label` set and different in Drupal | The plan fails and lists the differences |
| `permissions` not set | The current permissions are only recorded |
| Role deleted in Drupal | The next plan fails, because the role cannot be created |
| Resource destroyed | The role stays in Drupal |

## Example Usage

```terraform
# Create the role in Drupal first, then import it.
import {
  to = drupal_role.api_reader
  id = "api_reader"
}

resource "drupal_role" "api_reader" {
  name = "api_reader"

  # Optional: fail the plan if the role in Drupal differs.
  permissions = [
    "access content",
  ]
}
```

## Schema

### Required

- `name` (String) Machine name of the role.

### Optional

- `label` (String) Label of the role. If set, it must match Drupal.
- `permissions` (Set of String) Permissions of the role. If set, they must match Drupal exactly.

### Read-Only

- `id` (String) Same as `name`.
- `is_admin` (Boolean) Whether the role has all permissions.

## Import

By machine name:

```shell
terraform import drupal_role.api_reader api_reader
```
