package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/rixlhq/rixl-go/sdk"
	"github.com/rixlhq/rixl-go/sdk/invitations"
	"github.com/rixlhq/rixl-go/sdk/models"
)

var (
	_ resource.Resource                = (*organizationInvitationResource)(nil)
	_ resource.ResourceWithImportState = (*organizationInvitationResource)(nil)
)

func NewOrganizationInvitationResource() resource.Resource {
	return &organizationInvitationResource{}
}

type organizationInvitationResource struct {
	client *sdk.Client
}

func (r *organizationInvitationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization_invitation"
}

func (r *organizationInvitationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = OrganizationInvitationResourceSchema()
}

func (r *organizationInvitationResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *organizationInvitationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data OrganizationInvitationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	orgID := data.OrgId.ValueString()
	inv, err := r.client.Invitations.CreateInvitation(ctx, orgID, buildInvitationBody(&data))
	if err != nil {
		resp.Diagnostics.AddError("Failed to create organization invitation", err.Error())
		return
	}

	applyInvitationToModel(&inv, &data, orgID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *organizationInvitationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data OrganizationInvitationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	orgID := data.OrgId.ValueString()
	invitationID := data.Id.ValueString()
	inv, err := r.findInvitation(ctx, orgID, invitationID)
	if err != nil {
		if isNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to list organization invitations", err.Error())
		return
	}
	if inv == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	applyInvitationToModel(inv, &data, orgID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *organizationInvitationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var state, plan OrganizationInvitationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Invitations cannot be updated in place; revoke the old one and create a
	// replacement using the planned values.
	oldOrgID := state.OrgId.ValueString()
	oldID := state.Id.ValueString()
	if oldID != "" {
		if _, err := r.client.Invitations.RevokeInvitation(ctx, oldOrgID, oldID); err != nil && !isNotFound(err) {
			resp.Diagnostics.AddError("Failed to revoke old invitation during replacement", err.Error())
			return
		}
	}

	orgID := plan.OrgId.ValueString()
	inv, err := r.client.Invitations.CreateInvitation(ctx, orgID, buildInvitationBody(&plan))
	if err != nil {
		resp.Diagnostics.AddError("Failed to create replacement organization invitation", err.Error())
		return
	}

	applyInvitationToModel(&inv, &plan, orgID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *organizationInvitationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data OrganizationInvitationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.Id.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}
	_, err := r.client.Invitations.RevokeInvitation(ctx, data.OrgId.ValueString(), data.Id.ValueString())
	if err != nil {
		if isNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to revoke organization invitation", err.Error())
		return
	}
}

func (r *organizationInvitationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: org_id/invitation_id. Got: %q", req.ID),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("org_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

func buildInvitationBody(data *OrganizationInvitationResourceModel) map[string]any {
	return map[string]any{
		"email": data.Email.ValueString(),
		"role":  models.AuthV1MembershipRole(data.Role.ValueString()),
	}
}

func (r *organizationInvitationResource) findInvitation(ctx context.Context, orgID, invitationID string) (*models.AuthV1Invitation, error) {
	params := &invitations.ListOrganizationInvitationsParams{
		PageSize: new(int32(100)),
	}
	for {
		listResp, err := r.client.Invitations.ListOrganizationInvitations(ctx, orgID, params)
		if err != nil {
			return nil, err
		}
		for i := range listResp.Invitations {
			inv := listResp.Invitations[i]
			if inv.ID != nil && *inv.ID == invitationID {
				return &inv, nil
			}
		}
		if listResp.NextPageToken == nil || *listResp.NextPageToken == "" {
			return nil, nil
		}
		params.PageToken = listResp.NextPageToken
	}
}

func applyInvitationToModel(inv *models.AuthV1Invitation, data *OrganizationInvitationResourceModel, orgID string) {
	if inv == nil {
		return
	}
	data.Id = ptrString(inv.ID)
	data.OrgId = types.StringValue(orgID)
	data.Email = ptrString(inv.Email)
	data.Role = ptrString((*string)(inv.Role))
	data.State = ptrString((*string)(inv.State))
	if inv.InvitedBy != nil {
		data.InvitedById = ptrString(inv.InvitedBy.ID)
		data.InvitedByDisplayName = ptrString(inv.InvitedBy.DisplayName)
	} else {
		data.InvitedById = types.StringNull()
		data.InvitedByDisplayName = types.StringNull()
	}
	data.CreatedAt = ptrTime(inv.CreatedAt)
	data.LastSentAt = ptrTime(inv.LastSentAt)
	data.ResendAvailableAt = ptrTime(inv.ResendAvailableAt)
	data.ExpiresAt = ptrTime(inv.ExpiresAt)
}
