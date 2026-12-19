package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func VideoResourceSchema(_ context.Context) schema.Schema {
	attrs := videoResourceAttributes()
	attrs["file_path"] = schema.StringAttribute{
		Required:            true,
		Description:         "Local filesystem path to the video file to upload.",
		MarkdownDescription: "Local filesystem path to the video file to upload.",
		PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
	}
	attrs["poster_file_path"] = schema.StringAttribute{
		Optional:            true,
		Description:         "Local filesystem path to a custom poster image file to upload for the video.",
		MarkdownDescription: "Local filesystem path to a custom poster image file to upload for the video.",
		PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
	}
	attrs["name"] = schema.StringAttribute{
		Optional:            true,
		Computed:            true,
		Description:         "Display name of the video asset.",
		MarkdownDescription: "Display name of the video asset.",
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.RequiresReplace(),
		},
	}
	attrs["project_id"] = schema.StringAttribute{
		Required:            true,
		Description:         "Identifier of the project that owns the video.",
		MarkdownDescription: "Identifier of the project that owns the video.",
		PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
	}
	return schema.Schema{
		Description:         "Uploads and manages video assets in Rixl, initiating automated multi-bitrate HLS transcoding and thumbnail extraction.",
		MarkdownDescription: "Uploads and manages video assets in Rixl, initiating automated multi-bitrate HLS transcoding and thumbnail extraction.",
		Attributes:          attrs,
	}
}

func videoResourceAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"bitrate": schema.Int64Attribute{
			Computed:            true,
			Description:         "Video bitrate in bits per second.",
			MarkdownDescription: "Video bitrate in bits per second.",
		},
		"codec": schema.StringAttribute{
			Computed:            true,
			Description:         "Video codec of the uploaded asset.",
			MarkdownDescription: "Video codec of the uploaded asset.",
		},
		"duration": schema.StringAttribute{
			Computed:            true,
			Description:         "Duration of the video.",
			MarkdownDescription: "Duration of the video.",
		},
		"file": schema.SingleNestedAttribute{
			Computed:            true,
			Description:         "Underlying file metadata for the video asset.",
			MarkdownDescription: "Underlying file metadata for the video asset.",
			Attributes:          fileResourceAttributes(),
		},
		"framerate": schema.StringAttribute{
			Computed:            true,
			Description:         "Frame rate of the video.",
			MarkdownDescription: "Frame rate of the video.",
		},
		"hdr": schema.BoolAttribute{
			Computed:            true,
			Description:         "Whether the video uses high dynamic range (HDR).",
			MarkdownDescription: "Whether the video uses high dynamic range (HDR).",
		},
		"height": schema.Int64Attribute{
			Computed:            true,
			Description:         "Video height in pixels.",
			MarkdownDescription: "Video height in pixels.",
		},
		"id": schema.StringAttribute{
			Computed:            true,
			Description:         "Unique identifier of the video.",
			MarkdownDescription: "Unique identifier of the video.",
		},
		"poster": schema.SingleNestedAttribute{
			Computed:            true,
			Description:         "Poster thumbnail image associated with the video.",
			MarkdownDescription: "Poster thumbnail image associated with the video.",
			Attributes:          imageResourceAttributes(),
		},
		"visibility": schema.StringAttribute{
			Optional:            true,
			Computed:            true,
			Description:         "Visibility setting for the video asset.",
			MarkdownDescription: "Visibility setting for the video asset.",
		},
		"width": schema.Int64Attribute{
			Computed:            true,
			Description:         "Video width in pixels.",
			MarkdownDescription: "Video width in pixels.",
		},
	}
}

type VideoResourceModel struct {
	VideoDataSourceModel

	ProjectId      types.String `tfsdk:"project_id"`
	Name           types.String `tfsdk:"name"`
	FilePath       types.String `tfsdk:"file_path"`
	PosterFilePath types.String `tfsdk:"poster_file_path"`
}
