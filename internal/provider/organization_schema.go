package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func OrganizationResourceSchema() schema.Schema {
	return schema.Schema{
		Description:         "Manages a Rixl organization tenant, the multi-tenant workspace that groups projects, members, invitations, billing, custom domains, API keys, and IAM access policies. Deleting this resource removes it from Terraform state only; the Rixl API does not support deleting organizations.",
		MarkdownDescription: "Manages a Rixl organization tenant, the multi-tenant workspace that groups projects, members, invitations, billing, custom domains, API keys, and IAM access policies. Deleting this resource removes it from Terraform state only; the Rixl API does not support deleting organizations.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Unique identifier of the organization.",
				MarkdownDescription: "Unique identifier of the organization.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"org_id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Identifier of an existing organization to adopt and manage. When omitted, a new organization is created.",
				MarkdownDescription: "Identifier of an existing organization to adopt and manage. When omitted, a new organization is created.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace(), stringplanmodifier.UseStateForUnknown()},
			},
			"full_name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Display name of the organization (mapped to the API name field).",
				MarkdownDescription: "Display name of the organization (mapped to the API `name` field).",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"username": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "URL-friendly handle or slug of the organization (mapped to the API slug field).",
				MarkdownDescription: "URL-friendly handle or slug of the organization (mapped to the API `slug` field).",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"image_id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Identifier of the image used as the organization avatar or logo.",
				MarkdownDescription: "Identifier of the image used as the organization avatar or logo.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"personal": schema.BoolAttribute{
				Computed:            true,
				Description:         "Whether the organization is a personal workspace.",
				MarkdownDescription: "Whether the organization is a personal workspace.",
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"internal": schema.BoolAttribute{
				Computed:            true,
				Description:         "Whether the organization is flagged as internal.",
				MarkdownDescription: "Whether the organization is flagged as internal.",
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"state": schema.StringAttribute{
				Computed:            true,
				Description:         "Current lifecycle state of the organization.",
				MarkdownDescription: "Current lifecycle state of the organization.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the organization was created.",
				MarkdownDescription: "Timestamp when the organization was created.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

type OrganizationResourceModel struct {
	Id        types.String `tfsdk:"id"`
	OrgId     types.String `tfsdk:"org_id"`
	FullName  types.String `tfsdk:"full_name"`
	Username  types.String `tfsdk:"username"`
	ImageId   types.String `tfsdk:"image_id"`
	Personal  types.Bool   `tfsdk:"personal"`
	Internal  types.Bool   `tfsdk:"internal"`
	State     types.String `tfsdk:"state"`
	CreatedAt types.String `tfsdk:"created_at"`
}
