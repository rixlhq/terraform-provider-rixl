package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func ProjectResourceSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Description:         "Manages a Rixl project, providing an isolated container for videos, images, and content feeds.",
		MarkdownDescription: "Manages a Rixl project, providing an isolated container for videos, images, and content feeds.",
		Attributes: map[string]schema.Attribute{
			"org_id": schema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the organization that owns the project.",
				MarkdownDescription: "Identifier of the organization that owns the project.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Required:            true,
				Description:         "Display name of the project.",
				MarkdownDescription: "Display name of the project.",
			},
			"regions": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Description:         "List of regions configured for the project.",
				MarkdownDescription: "List of regions configured for the project.",
				PlanModifiers:       []planmodifier.List{listplanmodifier.RequiresReplace()},
			},
			"video_quality": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Default video transcoding quality setting for the project.",
				MarkdownDescription: "Default video transcoding quality setting for the project.",
			},
			"custom_domain": schema.StringAttribute{
				Computed:            true,
				Description:         "Custom domain associated with the project, if configured.",
				MarkdownDescription: "Custom domain associated with the project, if configured.",
			},
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Unique identifier of the project.",
				MarkdownDescription: "Unique identifier of the project.",
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the project was created.",
				MarkdownDescription: "Timestamp when the project was created.",
			},
			"updated_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the project was last updated.",
				MarkdownDescription: "Timestamp when the project was last updated.",
			},
		},
	}
}

type ProjectModel struct {
	CreatedAt    types.String `tfsdk:"created_at"`
	CustomDomain types.String `tfsdk:"custom_domain"`
	Id           types.String `tfsdk:"id"`
	Name         types.String `tfsdk:"name"`
	OrgId        types.String `tfsdk:"org_id"`
	Regions      types.List   `tfsdk:"regions"`
	UpdatedAt    types.String `tfsdk:"updated_at"`
	VideoQuality types.String `tfsdk:"video_quality"`
}
