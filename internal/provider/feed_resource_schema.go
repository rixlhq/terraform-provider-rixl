package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func FeedResourceSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Description:         "Manages a content feed within a Rixl project, defining allowed media types and engagement settings.",
		MarkdownDescription: "Manages a content feed within a Rixl project, defining allowed media types and engagement settings.",
		Attributes: map[string]schema.Attribute{
			"allow_images": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Whether image posts are allowed in the feed.",
				MarkdownDescription: "Whether image posts are allowed in the feed.",
			},
			"allow_videos": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Whether video posts are allowed in the feed.",
				MarkdownDescription: "Whether video posts are allowed in the feed.",
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the feed was created.",
				MarkdownDescription: "Timestamp when the feed was created.",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Description of the content feed.",
				MarkdownDescription: "Description of the content feed.",
			},
			"has_comments": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Whether comments are enabled on posts in the feed.",
				MarkdownDescription: "Whether comments are enabled on posts in the feed.",
			},
			"has_likes": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Whether likes are enabled on posts in the feed.",
				MarkdownDescription: "Whether likes are enabled on posts in the feed.",
			},
			"has_shares": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Whether sharing is enabled on posts in the feed.",
				MarkdownDescription: "Whether sharing is enabled on posts in the feed.",
			},
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Unique identifier of the feed.",
				MarkdownDescription: "Unique identifier of the feed.",
			},
			"name": schema.StringAttribute{
				Required:            true,
				Description:         "Display name of the content feed.",
				MarkdownDescription: "Display name of the content feed.",
			},
			"project_id": schema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the project that owns the feed.",
				MarkdownDescription: "Identifier of the project that owns the feed.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"updated_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the feed was last updated.",
				MarkdownDescription: "Timestamp when the feed was last updated.",
			},
		},
	}
}

type FeedModel struct {
	AllowImages types.Bool   `tfsdk:"allow_images"`
	AllowVideos types.Bool   `tfsdk:"allow_videos"`
	CreatedAt   types.String `tfsdk:"created_at"`
	Description types.String `tfsdk:"description"`
	HasComments types.Bool   `tfsdk:"has_comments"`
	HasLikes    types.Bool   `tfsdk:"has_likes"`
	HasShares   types.Bool   `tfsdk:"has_shares"`
	Id          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	ProjectId   types.String `tfsdk:"project_id"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
}
