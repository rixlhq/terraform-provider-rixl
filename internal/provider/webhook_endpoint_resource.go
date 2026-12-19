package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/rixlhq/rixl-go/sdk"
	"github.com/rixlhq/rixl-go/sdk/models"
)

var (
	_ resource.Resource                = (*webhookEndpointResource)(nil)
	_ resource.ResourceWithImportState = (*webhookEndpointResource)(nil)
)

func NewWebhookEndpointResource() resource.Resource {
	return &webhookEndpointResource{}
}

type webhookEndpointResource struct {
	client *sdk.Client
}

func (r *webhookEndpointResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_webhook_endpoint"
}

func (r *webhookEndpointResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = WebhookEndpointResourceSchema()
}

func (r *webhookEndpointResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*sdk.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data type", fmt.Sprintf("expected *sdk.Client, got %T", req.ProviderData))
		return
	}
	r.client = client
}

func (r *webhookEndpointResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data WebhookEndpointResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	eventTypes, diags := webhookEventTypes(ctx, data.EventTypes)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := map[string]any{
		"url":         data.Url.ValueString(),
		"event_types": eventTypes,
	}
	projectID := data.ProjectId.ValueString()
	created, err := r.client.Webhooks.CreateEndpoint(ctx, projectID, body)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create webhook endpoint", err.Error())
		return
	}
	if created.Endpoint == nil {
		resp.Diagnostics.AddError("Webhook endpoint response missing endpoint", "")
		return
	}
	resp.Diagnostics.Append(applyWebhookEndpointToModel(ctx, created.Endpoint, &data, projectID)...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Secret = ptrString(created.Secret)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *webhookEndpointResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data WebhookEndpointResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	projectID := data.ProjectId.ValueString()
	got, err := r.client.Webhooks.GetEndpoint(ctx, projectID, data.Id.ValueString())
	if err != nil {
		if isNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read webhook endpoint", err.Error())
		return
	}
	if got.Endpoint == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(applyWebhookEndpointToModel(ctx, got.Endpoint, &data, projectID)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *webhookEndpointResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var state, plan WebhookEndpointResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]any{}
	if !plan.Url.Equal(state.Url) {
		body["url"] = plan.Url.ValueString()
	}
	if !plan.EventTypes.Equal(state.EventTypes) {
		eventTypes, diags := webhookEventTypes(ctx, plan.EventTypes)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		body["event_types"] = eventTypes
	}
	if !plan.Enabled.Equal(state.Enabled) && !plan.Enabled.IsNull() && !plan.Enabled.IsUnknown() {
		body["enabled"] = plan.Enabled.ValueBool()
	}

	projectID := plan.ProjectId.ValueString()
	endpointID := state.Id.ValueString()
	if len(body) > 0 {
		updated, err := r.client.Webhooks.UpdateEndpoint(ctx, projectID, endpointID, body)
		if err != nil {
			if isNotFound(err) {
				resp.State.RemoveResource(ctx)
				return
			}
			resp.Diagnostics.AddError("Failed to update webhook endpoint", err.Error())
			return
		}
		if updated.Endpoint != nil {
			resp.Diagnostics.Append(applyWebhookEndpointToModel(ctx, updated.Endpoint, &plan, projectID)...)
			if resp.Diagnostics.HasError() {
				return
			}
			plan.Secret = state.Secret
			resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
			return
		}
	}

	got, err := r.client.Webhooks.GetEndpoint(ctx, projectID, endpointID)
	if err != nil {
		if isNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read webhook endpoint after update", err.Error())
		return
	}
	if got.Endpoint == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(applyWebhookEndpointToModel(ctx, got.Endpoint, &plan, projectID)...)
	plan.Secret = state.Secret
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *webhookEndpointResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data WebhookEndpointResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, err := r.client.Webhooks.DeleteEndpoint(ctx, data.ProjectId.ValueString(), data.Id.ValueString())
	if err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Failed to delete webhook endpoint", err.Error())
	}
}

func (r *webhookEndpointResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: project_id/endpoint_id. Got: %q", req.ID),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("project_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

func webhookEventTypes(ctx context.Context, list types.List) ([]string, diag.Diagnostics) {
	var events []string
	diags := list.ElementsAs(ctx, &events, false)
	return events, diags
}

func applyWebhookEndpointToModel(ctx context.Context, ep *models.WebhooksV1WebhookEndpoint, data *WebhookEndpointResourceModel, projectID string) diag.Diagnostics {
	var diags diag.Diagnostics
	if ep == nil {
		return diags
	}
	data.Id = ptrString(ep.ID)
	data.ProjectId = types.StringValue(projectID)
	data.Url = ptrString(ep.URL)
	events, d := types.ListValueFrom(ctx, types.StringType, ep.EventTypes)
	diags.Append(d...)
	data.EventTypes = events
	data.Enabled = ptrBool(ep.Enabled)
	data.DisabledReason = ptrString(ep.DisabledReason)
	data.CreatedAt = ptrTime(ep.CreatedAt)
	data.UpdatedAt = ptrTime(ep.UpdatedAt)
	return diags
}
