data "drupal_roles" "all" {}

output "role_names" {
  value = [for role in data.drupal_roles.all.roles : role.name]
}
