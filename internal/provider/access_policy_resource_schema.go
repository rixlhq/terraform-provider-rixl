package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func AccessPolicyResourceSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Description:         "Manages a role-based IAM access policy with granular platform permissions in a Rixl organization.",
		MarkdownDescription: "Manages a role-based IAM access policy with granular platform permissions in a Rixl organization.",
		Attributes: map[string]schema.Attribute{
			"org_id": schema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the organization that owns the access policy.",
				MarkdownDescription: "Identifier of the organization that owns the access policy.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Required:            true,
				Description:         "Name of the access policy.",
				MarkdownDescription: "Name of the access policy.",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Human-readable description of what the access policy grants.",
				MarkdownDescription: "Human-readable description of what the access policy grants.",
			},
			"permissions": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Description:         "List of permission strings granted by the access policy.",
				MarkdownDescription: "List of permission strings granted by the access policy.",
			},
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Unique identifier of the access policy.",
				MarkdownDescription: "Unique identifier of the access policy.",
			},
			"created_by": schema.StringAttribute{
				Computed:            true,
				Description:         "Identifier of the principal that created the access policy.",
				MarkdownDescription: "Identifier of the principal that created the access policy.",
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the access policy was created.",
				MarkdownDescription: "Timestamp when the access policy was created.",
			},
			"updated_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the access policy was last updated.",
				MarkdownDescription: "Timestamp when the access policy was last updated.",
			},
		},
	}
}

type AccessPolicyModel struct {
	Id          types.String `tfsdk:"id"`
	OrgId       types.String `tfsdk:"org_id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Permissions types.List   `tfsdk:"permissions"`
	CreatedBy   types.String `tfsdk:"created_by"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
}
