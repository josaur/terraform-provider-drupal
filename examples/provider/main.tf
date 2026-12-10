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
