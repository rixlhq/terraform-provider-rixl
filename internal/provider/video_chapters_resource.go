package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/rixlhq/rixl-go/sdk"
	"github.com/rixlhq/rixl-go/sdk/chapters"
	"github.com/rixlhq/rixl-go/sdk/models"
)

// rixl_video_chapters is a collection resource: one Terraform resource manages
// the full chapter set of a single video.
//
// Collection (not per-item) was chosen because the Chapters API exposes no
// per-chapter create endpoint (there is no POST) and chapters are value
// objects keyed by start_time_sec with no server-assigned IDs, so per-item
// resources would have no stable identity and no create path. The only write
// entrypoint, UpdateVideoChapters, operates on the collection path and returns
// the full videos.v1.VideoChapters set, which maps naturally onto
// collection-state refresh.
//
// SDK API (verified against rixl-go v0.10.0 sdk/chapters/chapters.gen.go):
// UpdateVideoChapters is a PUT request on the collection path
// (/media/v1/projects/{project_id}/videos/{video_id}/chapters) accepting the
// complete ordered chapters list in the request body. UpdateVideoChapters2 is
// the DELETE request on the same collection path accepting chapters.title and
// chapters.start_time_sec as query parameters (float64, preserving fractional
// positions such as 12.5). DeleteVideoChapter takes an integer path segment and
// cannot represent fractional positions.
//
// Delete semantics:
//   - Resource Create and Update replace the full chapter list atomically with PUT.
//   - Resource Delete is delete-all: Delete iterates over the chapters in state
//     and removes each one via UpdateVideoChapters2 DELETE .../chapters?chapters.start_time_sec=...
//   - An empty chapters list is valid and converges to zero remote chapters
//     while keeping the (empty) resource in state.
//   - 404s encountered while deleting are treated as already-converged, not
//     errors; a 404 on Read/Update removes the resource from state.

var _ resource.Resource = (*videoChaptersResource)(nil)

// NewVideoChaptersResource returns the rixl_video_chapters collection resource.
func NewVideoChaptersResource() resource.Resource {
	return &videoChaptersResource{}
}

type videoChaptersResource struct {
	client *sdk.Client
}

func (r *videoChaptersResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_video_chapters"
}

func (r *videoChaptersResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = VideoChaptersResourceSchema()
}

func (r *videoChaptersResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*sdk.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data type", fmt.Sprintf("expected *sdk.Client, got %T", req.ProviderData))
		return
	}
	r.client = client
}

func (r *videoChaptersResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data VideoChaptersResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	projectID := data.ProjectId.ValueString()
	videoID := data.VideoId.ValueString()

	planned, d := expandVideoChapters(ctx, data.Chapters)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	got, err := r.applyVideoChapters(ctx, projectID, videoID, planned)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create video chapters", err.Error())
		return
	}
	resp.Diagnostics.Append(mapResponseToModel(ctx, got, &data, VideoChaptersResourceSchema().Attributes)...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.Id = types.StringValue(videoChaptersID(projectID, videoID))
	if data.ProjectId.IsNull() || data.ProjectId.IsUnknown() {
		data.ProjectId = types.StringValue(projectID)
	}
	if data.VideoId.IsNull() || data.VideoId.IsUnknown() {
		data.VideoId = types.StringValue(videoID)
	}
	resp.Diagnostics.Append(normalizeVideoChapters(ctx, &data)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *videoChaptersResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data VideoChaptersResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	projectID := data.ProjectId.ValueString()
	videoID := data.VideoId.ValueString()
	stateID := data.Id.ValueString()

	got, err := r.client.Chapters.GetVideoChapters(ctx, projectID, videoID)
	if err != nil {
		if isVideoChaptersNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read video chapters", err.Error())
		return
	}

	resp.Diagnostics.Append(mapResponseToModel(ctx, got, &data, VideoChaptersResourceSchema().Attributes)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.ProjectId.IsNull() || data.ProjectId.IsUnknown() {
		data.ProjectId = types.StringValue(projectID)
	}
	if data.VideoId.IsNull() || data.VideoId.IsUnknown() {
		data.VideoId = types.StringValue(videoID)
	}
	if data.Id.IsNull() || data.Id.IsUnknown() {
		data.Id = types.StringValue(stateID)
	}
	resp.Diagnostics.Append(normalizeVideoChapters(ctx, &data)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *videoChaptersResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var state, plan VideoChaptersResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dataAny, diags := mergeStateAndPlan(ctx, &state, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data := dataAny.(*VideoChaptersResourceModel)

	projectID := data.ProjectId.ValueString()
	videoID := data.VideoId.ValueString()

	planned, d := expandVideoChapters(ctx, plan.Chapters)
	resp.Diagnostics.Append(d...)
	current, d := expandVideoChapters(ctx, state.Chapters)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	_ = current // full-list PUT replaces the chapter collection atomically

	got, err := r.applyVideoChapters(ctx, projectID, videoID, planned)
	if err != nil {
		if isVideoChaptersNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to update video chapters", err.Error())
		return
	}
	resp.Diagnostics.Append(mapResponseToModel(ctx, got, data, VideoChaptersResourceSchema().Attributes)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.ProjectId.IsNull() || data.ProjectId.IsUnknown() {
		data.ProjectId = state.ProjectId
	}
	if data.VideoId.IsNull() || data.VideoId.IsUnknown() {
		data.VideoId = state.VideoId
	}
	if data.Id.IsNull() || data.Id.IsUnknown() {
		data.Id = state.Id
	}
	resp.Diagnostics.Append(normalizeVideoChapters(ctx, data)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *videoChaptersResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data VideoChaptersResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	current, d := expandVideoChapters(ctx, data.Chapters)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	for _, c := range current {
		if c.StartTimeSec == nil {
			continue
		}
		if err := r.deleteVideoChapter(ctx, data.ProjectId.ValueString(), data.VideoId.ValueString(), *c.StartTimeSec); err != nil {
			if isVideoChaptersNotFound(err) {
				continue
			}
			resp.Diagnostics.AddError("Failed to delete video chapters", err.Error())
			return
		}
	}
}

// applyVideoChapters replaces the full chapter list using the collection PUT
// endpoint. The new API accepts the entire ordered list in one request, which
// makes creates and updates atomic.
func (r *videoChaptersResource) applyVideoChapters(ctx context.Context, projectID, videoID string, list []models.VideosV1Chapter) (models.VideosV1VideoChapters, error) {
	body := map[string]any{
		"chapters": list,
	}
	return r.client.Chapters.UpdateVideoChapters(ctx, projectID, videoID, body)
}

func (r *videoChaptersResource) deleteVideoChapter(ctx context.Context, projectID, videoID string, startTimeSec float64) error {
	// UpdateVideoChapters2 is the DELETE request on the collection path
	// (/media/v1/projects/{project_id}/videos/{video_id}/chapters) that accepts
	// chapters.start_time_sec as float64, preserving fractional positions (such as 12.5).
	params := &chapters.UpdateVideoChapters2Params{
		ChaptersStartTimeSec: &startTimeSec,
	}
	_, err := r.client.Chapters.UpdateVideoChapters2(ctx, projectID, videoID, params)
	return err
}

func isVideoChaptersNotFound(err error) bool {
	var httpErr *chapters.ClientHttpError[models.Error]
	return errors.As(err, &httpErr) && httpErr.StatusCode == http.StatusNotFound
}
