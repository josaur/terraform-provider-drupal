data "drupal_role" "content_editor" {
  name = "content_editor"
}

output "content_editor_permissions" {
  value = data.drupal_role.content_editor.permissions
}
