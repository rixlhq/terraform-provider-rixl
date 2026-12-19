package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func ProjectCustomDomainResourceSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Description:         "Associates a verified custom domain with a Rixl project.",
		MarkdownDescription: "Associates a verified custom domain with a Rixl project.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Unique identifier of the project custom domain association.",
				MarkdownDescription: "Unique identifier of the project custom domain association.",
			},
			"org_id": schema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the organization that owns the project.",
				MarkdownDescription: "Identifier of the organization that owns the project.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"project_id": schema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the project to associate the custom domain with.",
				MarkdownDescription: "Identifier of the project to associate the custom domain with.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"custom_domain": schema.StringAttribute{
				Required:            true,
				Description:         "Custom domain hostname associated with the project.",
				MarkdownDescription: "Custom domain hostname associated with the project.",
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the project custom domain association was created (RFC 3339 format, e.g. \"2024-12-25T12:00:00Z\").",
				MarkdownDescription: "Timestamp when the project custom domain association was created (RFC 3339 format, e.g. `\"2024-12-25T12:00:00Z\"`).",
			},
			"updated_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the project custom domain association was last updated (RFC 3339 format, e.g. \"2024-12-25T12:00:00Z\").",
				MarkdownDescription: "Timestamp when the project custom domain association was last updated (RFC 3339 format, e.g. `\"2024-12-25T12:00:00Z\"`).",
			},
		},
	}
}

type ProjectCustomDomainModel struct {
	Id           types.String `tfsdk:"id"`
	OrgId        types.String `tfsdk:"org_id"`
	ProjectId    types.String `tfsdk:"project_id"`
	CustomDomain types.String `tfsdk:"custom_domain"`
	CreatedAt    types.String `tfsdk:"created_at"`
	UpdatedAt    types.String `tfsdk:"updated_at"`
}
