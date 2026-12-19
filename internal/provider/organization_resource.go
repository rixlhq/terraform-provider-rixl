package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/rixlhq/rixl-go/sdk"
	"github.com/rixlhq/rixl-go/sdk/models"
)

var (
	_ resource.Resource                = (*organizationResource)(nil)
	_ resource.ResourceWithImportState = (*organizationResource)(nil)
)

func NewOrganizationResource() resource.Resource {
	return &organizationResource{}
}

type organizationResource struct {
	client *sdk.Client
}

func (r *organizationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization"
}

func (r *organizationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = OrganizationResourceSchema()
}

func (r *organizationResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *organizationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data OrganizationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	orgID := data.OrgId.ValueString()
	var (
		org models.AuthV1Organization
		err error
	)

	if orgID == "" {
		body := models.AuthV1CreateOrganizationRequest{
			Organization: buildOrganizationPayload(&data),
		}
		org, err = r.client.Organizations.CreateOrganization(ctx, body)
		if err != nil {
			resp.Diagnostics.AddError("Failed to create organization", err.Error())
			return
		}
	} else {
		changes := organizationChanges(&data, nil)
		if len(changes) > 0 {
			org, err = r.updateOrganization(ctx, orgID, changes)
			if err != nil {
				resp.Diagnostics.AddError("Failed to update organization", err.Error())
				return
			}
		} else {
			org, err = r.client.Organizations.GetOrganization(ctx, orgID)
			if err != nil {
				resp.Diagnostics.AddError("Failed to read organization", err.Error())
				return
			}
		}
	}

	applyOrganizationToModel(&org, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *organizationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data OrganizationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	orgID := data.OrgId.ValueString()
	org, err := r.client.Organizations.GetOrganization(ctx, orgID)
	if err != nil {
		if isNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read organization", err.Error())
		return
	}

	applyOrganizationToModel(&org, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *organizationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var state, plan OrganizationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	orgID := plan.OrgId.ValueString()
	changes := organizationChanges(&plan, &state)

	var (
		org models.AuthV1Organization
		err error
	)
	if len(changes) > 0 {
		org, err = r.updateOrganization(ctx, orgID, changes)
	} else {
		org, err = r.client.Organizations.GetOrganization(ctx, orgID)
	}
	if err != nil {
		if isNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to update organization", err.Error())
		return
	}

	applyOrganizationToModel(&org, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *organizationResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	// The Rixl API does not support deleting organizations.
	resp.Diagnostics.AddWarning(
		"Organization not deleted",
		"The Rixl API does not support deleting organizations. The resource has been removed from Terraform state, but the organization still exists in the platform.",
	)
	resp.State.RemoveResource(ctx)
}

func (r *organizationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	orgID := req.ID
	if len(parts) == 2 {
		orgID = parts[0]
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("org_id"), orgID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), orgID)...)
}

func buildOrganizationPayload(data *OrganizationResourceModel) *models.AuthV1Organization {
	org := &models.AuthV1Organization{}
	if !data.FullName.IsNull() && !data.FullName.IsUnknown() {
		org.Name = new(data.FullName.ValueString())
	}
	if !data.Username.IsNull() && !data.Username.IsUnknown() {
		org.Slug = new(data.Username.ValueString())
	}
	if !data.ImageId.IsNull() && !data.ImageId.IsUnknown() {
		org.ImageID = new(data.ImageId.ValueString())
	}
	return org
}

// organizationChanges returns a map of organization fields to update. When
// state is nil (adoption during Create), all configured fields are sent.
func organizationChanges(plan, state *OrganizationResourceModel) map[string]any {
	payload := map[string]any{}
	var mask []string

	addString := func(name string, planVal, stateVal types.String) {
		if planVal.IsNull() || planVal.IsUnknown() {
			return
		}
		if state != nil && planVal.Equal(stateVal) {
			return
		}
		payload[name] = planVal.ValueString()
		mask = append(mask, name)
	}
	if state == nil {
		addString("name", plan.FullName, types.StringNull())
		addString("slug", plan.Username, types.StringNull())
		addString("image_id", plan.ImageId, types.StringNull())
	} else {
		addString("name", plan.FullName, state.FullName)
		addString("slug", plan.Username, state.Username)
		addString("image_id", plan.ImageId, state.ImageId)
	}

	if len(mask) == 0 {
		return nil
	}
	payload["update_mask"] = strings.Join(mask, ",")
	return payload
}

func (r *organizationResource) updateOrganization(ctx context.Context, orgID string, changes map[string]any) (models.AuthV1Organization, error) {
	organization := map[string]any{}
	if name, ok := changes["name"]; ok {
		organization["name"] = name
	}
	if slug, ok := changes["slug"]; ok {
		organization["slug"] = slug
	}
	if imageID, ok := changes["image_id"]; ok {
		organization["image_id"] = imageID
	}
	body := map[string]any{
		"organization": organization,
		"update_mask":  changes["update_mask"],
	}
	return r.client.Organizations.UpdateOrganization(ctx, orgID, body)
}

func applyOrganizationToModel(org *models.AuthV1Organization, data *OrganizationResourceModel) {
	if org == nil {
		return
	}
	data.Id = ptrString(org.ID)
	if data.OrgId.IsNull() || data.OrgId.IsUnknown() || data.OrgId.ValueString() == "" {
		data.OrgId = ptrString(org.ID)
	}
	data.FullName = ptrString(org.Name)
	data.Username = ptrString(org.Slug)
	data.ImageId = ptrString(org.ImageID)
	data.Personal = ptrBool(org.Personal)
	data.Internal = ptrBool(org.Internal)
	data.State = ptrString((*string)(org.State))
	data.CreatedAt = ptrTime(org.CreatedAt)
}
