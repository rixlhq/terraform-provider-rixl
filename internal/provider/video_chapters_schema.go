package provider

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/rixlhq/rixl-go/sdk/models"
)

func videoChaptersID(projectID, videoID string) string {
	return projectID + "/" + videoID
}

func videoChapterAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"title":          types.StringType,
		"start_time_sec": types.Float64Type,
	}
}

func expandVideoChapters(ctx context.Context, list types.List) ([]models.VideosV1Chapter, diag.Diagnostics) {
	var diags diag.Diagnostics
	if list.IsNull() || list.IsUnknown() {
		return nil, diags
	}
	var items []VideoChapterItemModel
	diags.Append(list.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil, diags
	}
	out := make([]models.VideosV1Chapter, 0, len(items))
	for _, item := range items {
		var start *float64
		if !item.StartTimeSec.IsNull() && !item.StartTimeSec.IsUnknown() {
			start = new(item.StartTimeSec.ValueFloat64())
		}
		out = append(out, models.VideosV1Chapter{
			Title:        tfStringPtr(item.Title),
			StartTimeSec: start,
		})
	}
	return out, diags
}

func flattenVideoChapters(ctx context.Context, in []models.VideosV1Chapter) (types.List, diag.Diagnostics) {
	items := make([]VideoChapterItemModel, 0, len(in))
	for _, c := range in {
		var start types.Float64
		if c.StartTimeSec == nil {
			start = types.Float64Null()
		} else {
			start = types.Float64Value(*c.StartTimeSec)
		}
		items = append(items, VideoChapterItemModel{
			Title:        ptrString(c.Title),
			StartTimeSec: start,
		})
	}
	slices.SortFunc(items, func(a, b VideoChapterItemModel) int {
		return cmp.Compare(a.StartTimeSec.ValueFloat64(), b.StartTimeSec.ValueFloat64())
	})
	flat, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: videoChapterAttrTypes()}, items)
	return flat, diags
}

func normalizeVideoChapters(ctx context.Context, data *VideoChaptersResourceModel) diag.Diagnostics {
	expanded, diags := expandVideoChapters(ctx, data.Chapters)
	if diags.HasError() {
		return diags
	}
	flat, d := flattenVideoChapters(ctx, expanded)
	diags.Append(d...)
	if diags.HasError() {
		return diags
	}
	data.Chapters = flat
	return diags
}

var _ validator.List = videoChaptersListValidator{}

type videoChaptersListValidator struct{}

func (v videoChaptersListValidator) Description(ctx context.Context) string {
	return "Validates that video chapters have unique start_time_sec values in ascending order."
}

func (v videoChaptersListValidator) MarkdownDescription(ctx context.Context) string {
	return "Validates that video chapters have unique `start_time_sec` values in ascending order."
}

func (v videoChaptersListValidator) ValidateList(ctx context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	var items []VideoChapterItemModel
	diags := req.ConfigValue.ElementsAs(ctx, &items, false)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	seenStarts := make(map[float64]int)
	var prevStart *float64
	for i, item := range items {
		if item.StartTimeSec.IsNull() || item.StartTimeSec.IsUnknown() {
			continue
		}
		val := item.StartTimeSec.ValueFloat64()
		if firstIdx, exists := seenStarts[val]; exists {
			resp.Diagnostics.AddAttributeError(
				req.Path.AtListIndex(i).AtName("start_time_sec"),
				"Duplicate chapter start_time_sec",
				fmt.Sprintf("Chapter at index %d has duplicate start_time_sec %v (already defined at index %d). Chapter start times must be unique.", i, val, firstIdx),
			)
		} else {
			seenStarts[val] = i
		}

		if prevStart != nil && val < *prevStart {
			resp.Diagnostics.AddAttributeError(
				req.Path.AtListIndex(i).AtName("start_time_sec"),
				"Unsorted chapter start_time_sec",
				fmt.Sprintf("Chapter at index %d has start_time_sec %v, which is less than preceding chapter start_time_sec %v. Chapters must be in ascending order by start_time_sec.", i, val, *prevStart),
			)
		}
		prevStart = &val
	}
}

// VideoChaptersResourceSchema defines the rixl_video_chapters collection
// schema. The API returns no timestamps for chapters, so the schema carries
// none as computed attributes.
func VideoChaptersResourceSchema() schema.Schema {
	return schema.Schema{
		Description:         "Manages navigation chapters for a Rixl video, enabling interactive timeline seek points.",
		MarkdownDescription: "Manages navigation chapters for a Rixl video, enabling interactive timeline seek points.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Composite identifier of the video chapters collection (project_id/video_id).",
				MarkdownDescription: "Composite identifier of the video chapters collection (`project_id/video_id`).",
			},
			"project_id": schema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the project that owns the video.",
				MarkdownDescription: "Identifier of the project that owns the video.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"video_id": schema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the video to attach chapters to.",
				MarkdownDescription: "Identifier of the video to attach chapters to.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"chapters": schema.ListNestedAttribute{
				Description:         "List of chapters for the video, sorted ascending by start_time_sec with unique start times.",
				MarkdownDescription: "List of chapters for the video, sorted ascending by `start_time_sec` with unique start times.",
				Required:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"title": schema.StringAttribute{
							Required:            true,
							Description:         "Display title of the chapter.",
							MarkdownDescription: "Display title of the chapter.",
						},
						"start_time_sec": schema.Float64Attribute{
							Required:            true,
							Description:         "Chapter start offset from the beginning of the video, in seconds.",
							MarkdownDescription: "Chapter start offset from the beginning of the video, in seconds.",
						},
					},
				},
				Validators: []validator.List{
					videoChaptersListValidator{},
				},
			},
		},
	}
}

// VideoChaptersResourceModel is the Terraform state for rixl_video_chapters.
type VideoChaptersResourceModel struct {
	Id        types.String `tfsdk:"id"`
	ProjectId types.String `tfsdk:"project_id"`
	VideoId   types.String `tfsdk:"video_id"`
	Chapters  types.List   `tfsdk:"chapters"`
}

// VideoChapterItemModel is a single entry of the chapters list.
type VideoChapterItemModel struct {
	Title        types.String  `tfsdk:"title"`
	StartTimeSec types.Float64 `tfsdk:"start_time_sec"`
}
