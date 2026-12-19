package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func DashboardResourceSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Description:         "Manages an analytics and observability dashboard in Rixl.",
		MarkdownDescription: "Manages an analytics and observability dashboard in Rixl.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Unique identifier of the dashboard.",
				MarkdownDescription: "Unique identifier of the dashboard.",
			},
			"org_id": schema.StringAttribute{
				Computed:            true,
				Description:         "Identifier of the organization that owns the dashboard.",
				MarkdownDescription: "Identifier of the organization that owns the dashboard.",
			},
			"owner_user_id": schema.StringAttribute{
				Computed:            true,
				Description:         "Identifier of the user who owns the dashboard.",
				MarkdownDescription: "Identifier of the user who owns the dashboard.",
			},
			"name": schema.StringAttribute{
				Required:            true,
				Description:         "Display name of the dashboard.",
				MarkdownDescription: "Display name of the dashboard.",
			},
			"visibility": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Visibility scope of the dashboard. Valid values: private, org.",
				MarkdownDescription: "Visibility scope of the dashboard. Valid values: `private`, `org`.",
				Validators: []validator.String{
					stringvalidator.OneOf("private", "org"),
				},
			},
			"is_default": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Whether this dashboard is marked as the default dashboard.",
				MarkdownDescription: "Whether this dashboard is marked as the default dashboard.",
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"revision": schema.Int64Attribute{
				Computed:            true,
				Description:         "Current revision number of the dashboard.",
				MarkdownDescription: "Current revision number of the dashboard.",
			},
			"updated_by": schema.StringAttribute{
				Computed:            true,
				Description:         "Identifier of the user who last updated the dashboard.",
				MarkdownDescription: "Identifier of the user who last updated the dashboard.",
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the dashboard was created.",
				MarkdownDescription: "Timestamp when the dashboard was created.",
			},
			"updated_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the dashboard was last updated.",
				MarkdownDescription: "Timestamp when the dashboard was last updated.",
			},
		},
	}
}

type DashboardModel struct {
	Id          types.String `tfsdk:"id"`
	OrgId       types.String `tfsdk:"org_id"`
	OwnerUserId types.String `tfsdk:"owner_user_id"`
	Name        types.String `tfsdk:"name"`
	Visibility  types.String `tfsdk:"visibility"`
	IsDefault   types.Bool   `tfsdk:"is_default"`
	Revision    types.Int64  `tfsdk:"revision"`
	UpdatedBy   types.String `tfsdk:"updated_by"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
}
