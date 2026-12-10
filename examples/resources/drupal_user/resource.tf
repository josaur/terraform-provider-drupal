data "drupal_role" "content_editor" {
  name = "content_editor"
}

# A service account. Without a password it cannot log in interactively.
resource "drupal_user" "reporting" {
  name  = "svc-reporting"
  mail  = "svc-reporting@example.org"
  roles = [data.drupal_role.content_editor.name]
}
