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
