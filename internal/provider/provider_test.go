package provider_test

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/josaur/terraform-provider-drupal/internal/provider"
)

// The acceptance tests need a Drupal site with the modules jsonapi (writable)
// and basic_auth, installed with the standard profile.

var factories = map[string]func() (tfprotov6.ProviderServer, error){
	"drupal": providerserver.NewProtocol6WithError(provider.New("test")()),
}

func preCheck(t *testing.T) {
	t.Helper()
	for _, name := range []string{"DRUPAL_URL", "DRUPAL_USERNAME", "DRUPAL_PASSWORD"} {
		if os.Getenv(name) == "" {
			t.Fatal(name + " must be set for acceptance tests")
		}
	}
}

func client() *provider.Client {
	return provider.NewClient(os.Getenv("DRUPAL_URL"), os.Getenv("DRUPAL_USERNAME"), os.Getenv("DRUPAL_PASSWORD"))
}

// checkUserCancelled accepts a deleted or a blocked account: which one happens
// is a setting of the site.
func checkUserCancelled(name string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if user, err := client().UserByName(name); err == nil && user.Status {
			return fmt.Errorf("user %s is still active", name)
		}
		return nil
	}
}

func checkLogin(name, password string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		req, err := http.NewRequest(http.MethodGet, os.Getenv("DRUPAL_URL")+"/jsonapi", nil)
		if err != nil {
			return err
		}
		req.SetBasicAuth(name, password)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return errors.New("login failed: " + resp.Status)
		}
		return nil
	}
}

func TestAccUser(t *testing.T) {
	const addr = "drupal_user.test"
	// Cancelled accounts stay behind, so every run needs a new name.
	name := "tf-acc-" + acctest.RandString(8)
	mail := name + "@example.org"
	changed := "changed-" + mail
	config := func(body string) string {
		return strings.NewReplacer("NAME", name, "CHANGED", changed, "MAIL", mail).Replace(body)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { preCheck(t) },
		ProtoV6ProviderFactories: factories,
		CheckDestroy:             checkUserCancelled(name),
		Steps: []resource.TestStep{
			{
				Config: config(`
resource "drupal_user" "test" {
  name     = "NAME"
  mail     = "MAIL"
  password = "tf-acc-Secret-1"
  roles    = ["content_editor"]
}`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "status", "true"),
					resource.TestCheckResourceAttr(addr, "roles.#", "1"),
					resource.TestCheckResourceAttrSet(addr, "uid"),
					checkLogin(name, "tf-acc-Secret-1"),
				),
			},
			{ResourceName: addr, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"password"}},
			{ResourceName: addr, ImportState: true, ImportStateId: name, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"password"}},
			{
				Config: config(`
resource "drupal_user" "test" {
  name     = "NAME"
  mail     = "CHANGED"
  password = "tf-acc-Secret-2"
}
data "drupal_user" "test" {
  name = drupal_user.test.name
}`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "roles.#", "0"),
					resource.TestCheckResourceAttr(addr, "mail", changed),
					resource.TestCheckResourceAttrPair("data.drupal_user.test", "id", addr, "id"),
					checkLogin(name, "tf-acc-Secret-2"),
				),
			},
			{
				Config: config(`
resource "drupal_user" "test" {
  name   = "NAME"
  mail   = "CHANGED"
  status = false
}`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "status", "false"),
					resource.TestCheckResourceAttr(addr, "mail", changed),
				),
			},
		},
	})
}

func TestAccUserUnknownRole(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { preCheck(t) },
		ProtoV6ProviderFactories: factories,
		CheckDestroy:             checkUserCancelled("tf-acc-norole"),
		Steps: []resource.TestStep{{
			Config: `
resource "drupal_user" "test" {
  name  = "tf-acc-norole"
  mail  = "tf-acc-norole@example.org"
  roles = ["tf_acc_missing"]
}`,
			ExpectError: regexp.MustCompile(`does not\s+exist`),
		}},
	})
}

func TestAccRoleImport(t *testing.T) {
	const tracked = `
import {
  to = drupal_role.test
  id = "content_editor"
}
resource "drupal_role" "test" {
  name = "content_editor"
}
`
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { preCheck(t) },
		ProtoV6ProviderFactories: factories,
		// Destroying must leave the role in Drupal.
		CheckDestroy: func(*terraform.State) error {
			_, err := client().Role("content_editor")
			return err
		},
		Steps: []resource.TestStep{
			{
				Config: tracked,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("drupal_role.test", "label", "Content editor"),
					resource.TestCheckResourceAttrSet("drupal_role.test", "permissions.#"),
				),
			},
			{ResourceName: "drupal_role.test", ImportState: true, ImportStateVerify: true},
			{
				Config: `
resource "drupal_role" "test" {
  name        = "content_editor"
  permissions = ["tf acc permission"]
}`,
				ExpectError: regexp.MustCompile(`Role permissions differ`),
			},
			{
				Config: `
data "drupal_role" "current" {
  name = "content_editor"
}
resource "drupal_role" "test" {
  name        = "content_editor"
  label       = data.drupal_role.current.label
  permissions = data.drupal_role.current.permissions
}`,
			},
		},
	})
}

func TestAccRoleCannotBeCreated(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { preCheck(t) },
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      `resource "drupal_role" "test" { name = "tf_acc_new" }`,
			ExpectError: regexp.MustCompile(`Roles cannot be created`),
		}},
	})
}

func TestAccRoleDataSources(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { preCheck(t) },
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: `
data "drupal_role" "admin" {
  name = "administrator"
}
data "drupal_roles" "all" {}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.drupal_role.admin", "is_admin", "true"),
					resource.TestCheckResourceAttrSet("data.drupal_roles.all", "roles.3.name"),
				),
			},
			{
				Config:      `data "drupal_role" "missing" { name = "tf_acc_missing" }`,
				ExpectError: regexp.MustCompile(`not found`),
			},
		},
	})
}
