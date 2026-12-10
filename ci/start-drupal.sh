#!/bin/sh
# Starts a throwaway Drupal site for the acceptance tests.
# Usage: ci/start-drupal.sh [engine] [port]
set -eu
engine=${1:-docker}
port=${2:-8080}
name=drupal-acc

$engine run -d --name $name -p "127.0.0.1:$port:80" docker.io/library/drupal:11-apache >/dev/null
$engine exec $name composer require --no-interaction --no-progress --quiet drush/drush
$engine exec $name mkdir -p /opt/drupal/db
$engine exec $name vendor/bin/drush site:install standard -y \
  --db-url=sqlite://localhost//opt/drupal/db/site.sqlite --account-name=admin --account-pass=admin
$engine exec $name vendor/bin/drush pm:enable jsonapi basic_auth -y
$engine exec $name vendor/bin/drush config:set jsonapi.settings read_only 0 -y
$engine exec $name vendor/bin/drush cache:rebuild
# drush runs as root; the web server must own what it wrote.
$engine exec $name chown -R www-data:www-data web/sites/default/files /opt/drupal/db
