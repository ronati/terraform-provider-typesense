package provider

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/typesense/typesense-go/v3/typesense"
	"github.com/typesense/typesense-go/v3/typesense/api"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &DocumentResource{}
var _ resource.ResourceWithImportState = &DocumentResource{}

func NewDocumentResource() resource.Resource {
	return &DocumentResource{}
}

type DocumentResource struct {
	client *typesense.Client
}

type DocumentResourceModel struct {
	Id             types.String         `tfsdk:"id"`
	Name           types.String         `tfsdk:"name"`
	CollectionName types.String         `tfsdk:"collection_name"`
	Document       jsontypes.Normalized `tfsdk:"document"`
}

func (r *DocumentResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_document"
}

func (r *DocumentResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Every record you index in Typesense is called a Document",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Id identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name identifier, it will be used as id, so needs to be URL-friendly",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"collection_name": schema.StringAttribute{
				MarkdownDescription: "Collection name",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"document": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Document object in JSON format",
				CustomType:          jsontypes.NormalizedType{},
			},
		},
	}
}

func (r *DocumentResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*typesense.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *typesense.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

func (r *DocumentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data DocumentResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	document, err := parseJsonStringToMap(data.Document.ValueString())

	if err != nil {
		resp.Diagnostics.AddError("JSON format error", fmt.Sprintf("Unable to parse document json, got error: %s", err))
		return
	}

	collectionName := data.CollectionName.ValueString()
	documentId := data.Name.ValueString()
	document["id"] = documentId

	_, err = r.client.Collection(collectionName).Documents().Create(ctx, document, &api.DocumentIndexParameters{})

	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create document, got error: %s", err))
		return
	}

	data.Id = types.StringValue(createId(collectionName, documentId))

	retrieved, err := r.client.Collection(collectionName).Document(documentId).Retrieve(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to retrieve created document, got error: %s", err))
		return
	}

	resp.Diagnostics.Append(applyDocument(&data, retrieved, documentKeys(document))...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DocumentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data DocumentResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Only track the keys already managed in state. After import the state has
	// no document yet, so every key the server returns is kept.
	var managedKeys map[string]struct{}
	if !data.Document.IsNull() && !data.Document.IsUnknown() {
		prior, err := parseJsonStringToMap(data.Document.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("JSON format error", fmt.Sprintf("Unable to parse document json from state, got error: %s", err))
			return
		}
		managedKeys = documentKeys(prior)
	}

	retrieved, err := r.client.Collection(data.CollectionName.ValueString()).Document(data.Name.ValueString()).Retrieve(ctx)
	if err != nil {
		if isNotFound(err) {
			resp.State.RemoveResource(ctx)
			resp.Diagnostics.AddWarning("Resource Not Found", fmt.Sprintf("Unable to retrieve document, got error: %s", err))
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to retrieve document, got error: %s", err))
		return
	}

	resp.Diagnostics.Append(applyDocument(&data, retrieved, managedKeys)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DocumentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data DocumentResourceModel
	var state DocumentResourceModel

	// Read Terraform plan and prior state data into the models
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	document, err := parseJsonStringToMap(data.Document.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("JSON format error", fmt.Sprintf("Unable to parse document json, got error: %s", err))
		return
	}

	prior := map[string]interface{}{}
	if !state.Document.IsNull() && !state.Document.IsUnknown() {
		prior, err = parseJsonStringToMap(state.Document.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("JSON format error", fmt.Sprintf("Unable to parse document json from state, got error: %s", err))
			return
		}
	}

	collectionName := data.CollectionName.ValueString()
	documentId := data.Name.ValueString()

	// Embedding fields are generated by Typesense; never ask it to remove them.
	collection, err := r.client.Collection(collectionName).Retrieve(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to retrieve collection %q, got error: %s", collectionName, err))
		return
	}

	// PATCH keeps keys Terraform does not manage (for example ones written by
	// an application), so keys removed from the configuration are sent as null,
	// which makes Typesense delete them.
	patch := buildDocumentPatch(prior, document, embeddedFieldNames(collection.Fields))

	_, err = r.client.Collection(collectionName).Document(documentId).Update(ctx, patch, &api.DocumentIndexParameters{})
	if err != nil && !isHTTPStatus(err, http.StatusCreated) {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update document, got error: %s", err))
		return
	}

	retrieved, err := r.client.Collection(collectionName).Document(documentId).Retrieve(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to retrieve updated document, got error: %s", err))
		return
	}

	resp.Diagnostics.Append(applyDocument(&data, retrieved, documentKeys(document))...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// buildDocumentPatch returns the PATCH body that turns prior into desired:
// every desired key, plus null for each prior key no longer desired, except
// keys in skip (fields Typesense generates itself).
func buildDocumentPatch(prior, desired map[string]interface{}, skip map[string]struct{}) map[string]interface{} {
	patch := make(map[string]interface{}, len(desired)+len(prior))
	for k, v := range desired {
		if k != "id" {
			patch[k] = v
		}
	}
	// prior comes from state, which never contains "id".
	for k := range prior {
		if _, kept := desired[k]; kept {
			continue
		}
		if _, generated := skip[k]; generated {
			continue
		}
		patch[k] = nil
	}
	return patch
}

// embeddedFieldNames returns the names of collection fields with an embed config.
func embeddedFieldNames(fields []api.Field) map[string]struct{} {
	names := map[string]struct{}{}
	for _, f := range fields {
		if f.Embed != nil {
			names[f.Name] = struct{}{}
		}
	}
	return names
}

func (r *DocumentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data DocumentResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Warn(ctx, "Delete Document with id="+data.Id.ValueString())

	_, err := r.client.Collection(data.CollectionName.ValueString()).Document(data.Name.ValueString()).Delete(ctx)

	if err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete document, got error: %s", err))
	}
}

// applyDocument stores a retrieved document in data.
// When managedKeys is non-nil, only those top-level keys are kept, so fields
// generated by the server (for example embeddings) do not show up as drift.
func applyDocument(data *DocumentResourceModel, retrieved map[string]interface{}, managedKeys map[string]struct{}) diag.Diagnostics {
	var diags diag.Diagnostics

	retrievedId, ok := retrieved["id"].(string)
	if !ok {
		diags.AddError("Type Error", "Unable to parse retrieved document ID as string")
		return diags
	}
	data.Name = types.StringValue(retrievedId)
	data.Id = types.StringValue(createId(data.CollectionName.ValueString(), retrievedId))

	var err error
	data.Document, err = parseMapToJsonString(filterDocumentKeys(retrieved, managedKeys))
	if err != nil {
		diags.AddError("JSON format error", fmt.Sprintf("Unable to parse json response, got error: %s", err))
	}

	return diags
}

// documentKeys returns the set of top-level keys of a document, excluding "id".
func documentKeys(document map[string]interface{}) map[string]struct{} {
	keys := make(map[string]struct{}, len(document))
	for k := range document {
		if k != "id" {
			keys[k] = struct{}{}
		}
	}
	return keys
}

// filterDocumentKeys drops "id" and, when keys is non-nil, every key not in keys.
func filterDocumentKeys(document map[string]interface{}, keys map[string]struct{}) map[string]interface{} {
	result := make(map[string]interface{}, len(document))
	for k, v := range document {
		if k == "id" {
			continue
		}
		if keys != nil {
			if _, ok := keys[k]; !ok {
				continue
			}
		}
		result[k] = v
	}
	return result
}

func (r *DocumentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// ID format is: collection_name.document_id
	collectionName, documentId, err := splitCollectionRelatedId(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			fmt.Sprintf("Import ID must be in format 'collection_name.document_id' (split on the first dot), got: %s", req.ID),
		)
		return
	}

	// Set both the ID and collection_name
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("collection_name"), collectionName)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), documentId)...)
}
