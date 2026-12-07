package provider

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/typesense/typesense-go/v3/typesense"
	"github.com/typesense/typesense-go/v3/typesense/api"
)

func testAccClient() *typesense.Client {
	return typesense.NewClient(
		typesense.WithServer(os.Getenv("TYPESENSE_API_ADDRESS")),
		typesense.WithAPIKey(os.Getenv("TYPESENSE_API_KEY")),
	)
}

// Changing enable_nested_fields cannot be done through the collection update
// API, so it must force a replacement instead of failing after apply.
func TestAccCollectionResource_EnableNestedFieldsForcesReplace(t *testing.T) {
	config := func(enabled bool) string {
		return fmt.Sprintf(`
resource "typesense_collection" "test" {
  name                 = "test_collection_nested_toggle"
  enable_nested_fields = %t

  fields {
    name = "title"
    type = "string"
  }
}
`, enabled)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(false),
				Check:  resource.TestCheckResourceAttr("typesense_collection.test", "enable_nested_fields", "false"),
			},
			{
				Config: config(true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("typesense_collection.test", plancheck.ResourceActionReplace),
					},
				},
				Check: resource.TestCheckResourceAttr("typesense_collection.test", "enable_nested_fields", "true"),
			},
		},
	})
}

// Changing the value of an API key must replace the key, not call Update
// (which always errors).
func TestAccApiKeyResource_ValueChangeForcesReplace(t *testing.T) {
	config := func(value string) string {
		return fmt.Sprintf(`
resource "typesense_api_key" "test" {
  description = "regression value change"
  actions     = ["documents:search"]
  collections = ["*"]
  value       = %q
}
`, value)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("regression-key-value-1"),
				Check:  resource.TestCheckResourceAttr("typesense_api_key.test", "value", "regression-key-value-1"),
			},
			{
				Config: config("regression-key-value-2"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("typesense_api_key.test", plancheck.ResourceActionReplace),
					},
				},
				Check: resource.TestCheckResourceAttr("typesense_api_key.test", "value", "regression-key-value-2"),
			},
		},
	})
}

// Repointing an alias must update it in place so it never disappears.
func TestAccAliasResource_RepointInPlace(t *testing.T) {
	config := func(target string) string {
		return fmt.Sprintf(`
resource "typesense_collection" "blue" {
  name = "test_alias_repoint_blue"
  fields {
    name = "title"
    type = "string"
  }
}

resource "typesense_collection" "green" {
  name = "test_alias_repoint_green"
  fields {
    name = "title"
    type = "string"
  }
}

resource "typesense_alias" "test" {
  name            = "test_alias_repoint"
  collection_name = typesense_collection.%s.name
}
`, target)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("blue"),
				Check:  resource.TestCheckResourceAttr("typesense_alias.test", "collection_name", "test_alias_repoint_blue"),
			},
			{
				Config: config("green"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("typesense_alias.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("typesense_alias.test", "collection_name", "test_alias_repoint_green"),
					resource.TestCheckResourceAttr("typesense_alias.test", "id", "test_alias_repoint"),
				),
			},
		},
	})
}

// Removing a key from the document must remove it on the server, and the plan
// must be empty afterwards (the framework checks this after every step).
// The document ID contains dots to cover ID parsing.
func TestAccDocumentResource_RemoveKeyAndDottedId(t *testing.T) {
	config := func(document string) string {
		return fmt.Sprintf(`
resource "typesense_collection" "test" {
  name = "test_collection_doc_remove_key"

  fields {
    name = "title"
    type = "string"
  }

  fields {
    name     = "subtitle"
    type     = "string"
    optional = true
  }
}

resource "typesense_document" "test" {
  name            = "doc.with.dots"
  collection_name = typesense_collection.test.name
  document        = jsonencode(%s)
}
`, document)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(`{ title = "Shoe", subtitle = "Red" }`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("typesense_document.test", "id", "test_collection_doc_remove_key.doc.with.dots"),
					resource.TestCheckResourceAttr("typesense_document.test", "document", `{"subtitle":"Red","title":"Shoe"}`),
				),
			},
			{
				ResourceName:      "typesense_document.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: config(`{ title = "Shoe" }`),
				Check:  resource.TestCheckResourceAttr("typesense_document.test", "document", `{"title":"Shoe"}`),
			},
			{
				// Re-adding the key proves it was really removed above:
				// otherwise the refresh would already show it and plan nothing.
				Config: config(`{ title = "Shoe", subtitle = "Blue" }`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("typesense_document.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr("typesense_document.test", "document", `{"subtitle":"Blue","title":"Shoe"}`),
			},
			{
				// A key written by an application, outside Terraform, must not
				// show as drift and must survive a Terraform update.
				PreConfig: func() {
					_, err := testAccClient().Collection("test_collection_doc_remove_key").Document("doc.with.dots").
						Update(context.Background(), map[string]interface{}{"app_key": "kept"}, &api.DocumentIndexParameters{})
					if err != nil {
						t.Fatalf("unable to write app_key: %s", err)
					}
				},
				Config: config(`{ title = "Boot", subtitle = "Blue" }`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("typesense_document.test", "document", `{"subtitle":"Blue","title":"Boot"}`),
					func(*terraform.State) error {
						doc, err := testAccClient().Collection("test_collection_doc_remove_key").Document("doc.with.dots").Retrieve(context.Background())
						if err != nil {
							return err
						}
						if doc["app_key"] != "kept" {
							return fmt.Errorf("app_key was not kept, document is %v", doc)
						}
						return nil
					},
				),
			},
		},
	})
}

// A multi-way synonym has no root; create must not store "" where the plan has null.
func TestAccSynonymResource_NoRootAndDottedId(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "typesense_collection" "test" {
  name = "test_collection_synonym_dots"
  fields {
    name = "title"
    type = "string"
  }
}

resource "typesense_synonym" "test" {
  name            = "shoes.v1"
  collection_name = typesense_collection.test.name
  synonyms        = ["shoe", "sneaker"]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("typesense_synonym.test", "id", "test_collection_synonym_dots.shoes.v1"),
					resource.TestCheckNoResourceAttr("typesense_synonym.test", "root"),
				),
			},
			{
				ResourceName:      "typesense_synonym.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
