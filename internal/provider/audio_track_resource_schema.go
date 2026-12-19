package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func AudioTrackResourceSchema() schema.Schema {
	return schema.Schema{
		Description:         "Uploads and manages an alternate audio track for a Rixl video (e.g. commentary or localized language dubbing).",
		MarkdownDescription: "Uploads and manages an alternate audio track for a Rixl video (e.g. commentary or localized language dubbing).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Unique identifier of the audio track.",
				MarkdownDescription: "Unique identifier of the audio track.",
			},
			"project_id": schema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the project that owns the video.",
				MarkdownDescription: "Identifier of the project that owns the video.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"video_id": schema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the video the audio track belongs to.",
				MarkdownDescription: "Identifier of the video the audio track belongs to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"language_code": schema.StringAttribute{
				Required:            true,
				Description:         "Language code for the audio track (e.g. en, es).",
				MarkdownDescription: "Language code for the audio track (e.g. `en`, `es`).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"label": schema.StringAttribute{
				Required:            true,
				Description:         "Human-readable label shown for the audio track in players.",
				MarkdownDescription: "Human-readable label shown for the audio track in players.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"file_path": schema.StringAttribute{
				Required:            true,
				Description:         "Local filesystem path to the audio file to upload.",
				MarkdownDescription: "Local filesystem path to the audio file to upload.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"codec": schema.StringAttribute{
				Computed:            true,
				Description:         "Audio codec of the uploaded track.",
				MarkdownDescription: "Audio codec of the uploaded track.",
			},
		},
	}
}

type AudioTrackResourceModel struct {
	Id           types.String `tfsdk:"id"`
	ProjectId    types.String `tfsdk:"project_id"`
	VideoId      types.String `tfsdk:"video_id"`
	LanguageCode types.String `tfsdk:"language_code"`
	Label        types.String `tfsdk:"label"`
	FilePath     types.String `tfsdk:"file_path"`
	Codec        types.String `tfsdk:"codec"`
}
