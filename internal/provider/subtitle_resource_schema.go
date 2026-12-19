package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func SubtitleResourceSchema() schema.Schema {
	return schema.Schema{
		Description:         "Uploads and manages subtitles (VTT or SRT) for a Rixl video.",
		MarkdownDescription: "Uploads and manages subtitles (VTT or SRT) for a Rixl video.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Unique identifier of the subtitle track.",
				MarkdownDescription: "Unique identifier of the subtitle track.",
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
				Description:         "Identifier of the video the subtitle track belongs to.",
				MarkdownDescription: "Identifier of the video the subtitle track belongs to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"language_code": schema.StringAttribute{
				Required:            true,
				Description:         "Language code for the subtitle track (e.g. en, es).",
				MarkdownDescription: "Language code for the subtitle track (e.g. `en`, `es`).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"label": schema.StringAttribute{
				Required:            true,
				Description:         "Human-readable label shown for the subtitle track in players.",
				MarkdownDescription: "Human-readable label shown for the subtitle track in players.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"file_path": schema.StringAttribute{
				Required:            true,
				Description:         "Local filesystem path to the subtitle file to upload.",
				MarkdownDescription: "Local filesystem path to the subtitle file to upload.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"format": schema.StringAttribute{
				Computed:            true,
				Description:         "Subtitle file format (e.g. VTT or SRT).",
				MarkdownDescription: "Subtitle file format (e.g. VTT or SRT).",
			},
			"vtt_path": schema.StringAttribute{
				Computed:            true,
				Description:         "Path or URL to the generated WebVTT subtitle file.",
				MarkdownDescription: "Path or URL to the generated WebVTT subtitle file.",
			},
		},
	}
}

type SubtitleResourceModel struct {
	Id           types.String `tfsdk:"id"`
	ProjectId    types.String `tfsdk:"project_id"`
	VideoId      types.String `tfsdk:"video_id"`
	LanguageCode types.String `tfsdk:"language_code"`
	Label        types.String `tfsdk:"label"`
	FilePath     types.String `tfsdk:"file_path"`
	Format       types.String `tfsdk:"format"`
	VttPath      types.String `tfsdk:"vtt_path"`
}
