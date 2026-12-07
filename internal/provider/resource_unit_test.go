package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/typesense/typesense-go/v3/typesense"
)

// These tests run each resource against a fake Typesense server, to check how
// it handles API responses that a healthy server in acceptance tests never
// returns: resources deleted outside Terraform (404) and server errors (500).

// fakeTypesense answers "METHOD /path" with the given status and JSON body.
// Any request without a route gets defaultStatus.
type fakeRoute struct {
	status int
	body   string
}

func newFakeTypesense(t *testing.T, defaultStatus int, routes map[string]fakeRoute) *typesense.Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		route, ok := routes[r.Method+" "+r.URL.Path]
		if !ok {
			route = fakeRoute{status: defaultStatus, body: `{"message": "fake response"}`}
		}
		w.WriteHeader(route.status)
		_, _ = w.Write([]byte(route.body))
	}))
	t.Cleanup(server.Close)

	return typesense.NewClient(
		typesense.WithServer(server.URL),
		typesense.WithAPIKey("test"),
		typesense.WithNumRetries(0),
		typesense.WithConnectionTimeout(5*time.Second),
	)
}

type unitTestResource interface {
	resource.Resource
	resource.ResourceWithConfigure
	resource.ResourceWithImportState
}

type resourceCase struct {
	name     string
	resource func() unitTestResource
	model    any
}

func resourceCases() []resourceCase {
	return []resourceCase{
		{
			name:     "alias",
			resource: func() unitTestResource { return &AliasResource{} },
			model: &AliasResourceModel{
				Id:             types.StringValue("products"),
				Name:           types.StringValue("products"),
				CollectionName: types.StringValue("products_v1"),
			},
		},
		{
			name:     "api_key",
			resource: func() unitTestResource { return &ApiKeyResource{} },
			model: &ApiKeyResourceModel{
				Id:          types.StringValue("1"),
				Description: types.StringValue("search"),
				Actions:     []types.String{types.StringValue("documents:search")},
				Collections: []types.String{types.StringValue("*")},
				ExpiresAt:   types.Int64Null(),
				Value:       types.StringValue("secret"),
				ValuePrefix: types.StringValue("secr"),
			},
		},
		{
			name:     "collection",
			resource: func() unitTestResource { return &CollectionResource{} },
			model: &CollectionResourceModel{
				Id:                  types.StringValue("products"),
				Name:                types.StringValue("products"),
				DefaultSortingField: types.StringNull(),
				EnableNestedFields:  types.BoolValue(false),
				DeletionProtection:  types.BoolValue(false),
			},
		},
		{
			name:     "document",
			resource: func() unitTestResource { return &DocumentResource{} },
			model: &DocumentResourceModel{
				Id:             types.StringValue("products.doc.1"),
				Name:           types.StringValue("doc.1"),
				CollectionName: types.StringValue("products"),
				Document:       jsontypes.NewNormalizedValue(`{"title":"Shoe"}`),
			},
		},
		{
			name:     "synonym",
			resource: func() unitTestResource { return &SynonymResource{} },
			model: &SynonymResourceModel{
				Id:             types.StringValue("products.shoes"),
				Name:           types.StringValue("shoes"),
				CollectionName: types.StringValue("products"),
				Root:           types.StringNull(),
				Synonyms:       []types.String{types.StringValue("shoe"), types.StringValue("sneaker")},
			},
		},
	}
}

// newState builds a state for r holding model.
func newState(t *testing.T, r unitTestResource, model any) tfsdk.State {
	t.Helper()
	ctx := context.Background()

	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)

	state := tfsdk.State{
		Schema: schemaResp.Schema,
		Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
	}
	if diags := state.Set(ctx, model); diags.HasError() {
		t.Fatalf("unable to build state: %v", diags)
	}
	return state
}

func configured(t *testing.T, r unitTestResource, client *typesense.Client) unitTestResource {
	t.Helper()
	var resp resource.ConfigureResponse
	r.Configure(context.Background(), resource.ConfigureRequest{ProviderData: client}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configure failed: %v", resp.Diagnostics)
	}
	return r
}

func TestResourceRead_NotFoundRemovesResource(t *testing.T) {
	for _, tc := range resourceCases() {
		t.Run(tc.name, func(t *testing.T) {
			r := configured(t, tc.resource(), newFakeTypesense(t, http.StatusNotFound, nil))
			state := newState(t, r, tc.model)

			resp := resource.ReadResponse{State: state}
			r.Read(context.Background(), resource.ReadRequest{State: state}, &resp)

			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected error: %v", resp.Diagnostics)
			}
			if !resp.State.Raw.IsNull() {
				t.Fatal("resource deleted outside Terraform must be removed from state")
			}
		})
	}
}

func TestResourceRead_ServerErrorKeepsResource(t *testing.T) {
	for _, tc := range resourceCases() {
		t.Run(tc.name, func(t *testing.T) {
			r := configured(t, tc.resource(), newFakeTypesense(t, http.StatusInternalServerError, nil))
			state := newState(t, r, tc.model)

			resp := resource.ReadResponse{State: state}
			r.Read(context.Background(), resource.ReadRequest{State: state}, &resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("a server error must be reported")
			}
			if resp.State.Raw.IsNull() {
				t.Fatal("a server error must not remove the resource from state")
			}
		})
	}
}

func TestResourceDelete_NotFoundSucceeds(t *testing.T) {
	for _, tc := range resourceCases() {
		t.Run(tc.name, func(t *testing.T) {
			r := configured(t, tc.resource(), newFakeTypesense(t, http.StatusNotFound, nil))
			state := newState(t, r, tc.model)

			resp := resource.DeleteResponse{State: state}
			r.Delete(context.Background(), resource.DeleteRequest{State: state}, &resp)

			if resp.Diagnostics.HasError() {
				t.Fatalf("deleting a resource that is already gone must succeed: %v", resp.Diagnostics)
			}
		})
	}
}

func TestResourceDelete_ServerErrorFails(t *testing.T) {
	for _, tc := range resourceCases() {
		t.Run(tc.name, func(t *testing.T) {
			r := configured(t, tc.resource(), newFakeTypesense(t, http.StatusInternalServerError, nil))
			state := newState(t, r, tc.model)

			resp := resource.DeleteResponse{State: state}
			r.Delete(context.Background(), resource.DeleteRequest{State: state}, &resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("a server error must be reported")
			}
		})
	}
}

func TestResourceConfigure_WrongProviderDataType(t *testing.T) {
	for _, tc := range resourceCases() {
		t.Run(tc.name, func(t *testing.T) {
			var resp resource.ConfigureResponse
			tc.resource().Configure(context.Background(), resource.ConfigureRequest{ProviderData: "not a client"}, &resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("wrong provider data type must be reported")
			}
		})
	}
}

func TestResourceImportState_InvalidId(t *testing.T) {
	for _, tc := range resourceCases() {
		if tc.name != "document" && tc.name != "synonym" {
			continue // only these use a composite <collection>.<name> ID
		}
		t.Run(tc.name, func(t *testing.T) {
			r := tc.resource()
			state := newState(t, r, tc.model)

			resp := resource.ImportStateResponse{State: state}
			r.ImportState(context.Background(), resource.ImportStateRequest{ID: "no-dot"}, &resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("an import ID without a collection must be rejected")
			}
		})
	}
}

// Each API call of a document update can fail; the error must be reported
// and the state must not be written.
func TestDocumentUpdate_ServerErrors(t *testing.T) {
	const (
		collectionPath = "/collections/products"
		documentPath   = "/collections/products/documents/doc.1"
	)
	collectionOK := fakeRoute{status: http.StatusOK, body: `{"name": "products", "fields": [], "num_documents": 1, "created_at": 1}`}
	documentOK := fakeRoute{status: http.StatusOK, body: `{"id": "doc.1", "title": "Boot"}`}

	tests := map[string]map[string]fakeRoute{
		"collection lookup fails": {},
		"patch fails": {
			"GET " + collectionPath: collectionOK,
		},
		"read back fails": {
			"GET " + collectionPath: collectionOK,
			"PATCH " + documentPath: documentOK,
		},
	}

	for name, routes := range tests {
		t.Run(name, func(t *testing.T) {
			r := configured(t, &DocumentResource{}, newFakeTypesense(t, http.StatusInternalServerError, routes))

			prior := &DocumentResourceModel{
				Id:             types.StringValue("products.doc.1"),
				Name:           types.StringValue("doc.1"),
				CollectionName: types.StringValue("products"),
				Document:       jsontypes.NewNormalizedValue(`{"title":"Shoe"}`),
			}
			planned := *prior
			planned.Document = jsontypes.NewNormalizedValue(`{"title":"Boot"}`)

			state := newState(t, r, prior)
			plan := tfsdk.Plan{Schema: state.Schema, Raw: newState(t, r, &planned).Raw}

			resp := resource.UpdateResponse{State: state}
			r.Update(context.Background(), resource.UpdateRequest{State: state, Plan: plan}, &resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("a server error must be reported")
			}
		})
	}
}

func TestEmbeddedFieldNames(t *testing.T) {
	client := newFakeTypesense(t, http.StatusOK, map[string]fakeRoute{
		"GET /collections/products": {status: http.StatusOK, body: `{
			"name": "products", "num_documents": 0, "created_at": 1,
			"fields": [
				{"name": "title", "type": "string"},
				{"name": "embedding", "type": "float[]", "embed": {"from": ["title"], "model_config": {"model_name": "ts/clip-vit-b-p32"}}}
			]
		}`},
	})

	collection, err := client.Collection("products").Retrieve(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	got := embeddedFieldNames(collection.Fields)
	if _, ok := got["embedding"]; !ok || len(got) != 1 {
		t.Fatalf("got %v, want only embedding", got)
	}
}
