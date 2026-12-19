package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func WebhookEndpointResourceSchema() schema.Schema {
	return schema.Schema{
		Description:         "Manages a project webhook endpoint that receives signed Rixl events.",
		MarkdownDescription: "Manages a project webhook endpoint that receives signed Rixl events.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Unique identifier of the webhook endpoint.",
				MarkdownDescription: "Unique identifier of the webhook endpoint.",
			},
			"project_id": schema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the project that owns the webhook endpoint.",
				MarkdownDescription: "Identifier of the project that owns the webhook endpoint.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"url": schema.StringAttribute{
				Required:            true,
				Description:         "Destination URL to which webhook events are delivered.",
				MarkdownDescription: "Destination URL to which webhook events are delivered.",
			},
			"event_types": schema.ListAttribute{
				ElementType:         types.StringType,
				Required:            true,
				Description:         "List of event types subscribed to by the webhook endpoint.",
				MarkdownDescription: "List of event types subscribed to by the webhook endpoint.",
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Whether the webhook endpoint is enabled to receive events.",
				MarkdownDescription: "Whether the webhook endpoint is enabled to receive events.",
			},
			"disabled_reason": schema.StringAttribute{
				Computed:            true,
				Description:         "Reason the webhook endpoint was disabled, if applicable.",
				MarkdownDescription: "Reason the webhook endpoint was disabled, if applicable.",
			},
			"secret": schema.StringAttribute{
				Computed:            true,
				Sensitive:           true,
				Description:         "Signing secret used to verify webhook event payloads. Returned only when the endpoint is created.",
				MarkdownDescription: "Signing secret used to verify webhook event payloads. Returned only when the endpoint is created.",
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the webhook endpoint was created.",
				MarkdownDescription: "Timestamp when the webhook endpoint was created.",
			},
			"updated_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the webhook endpoint was last updated.",
				MarkdownDescription: "Timestamp when the webhook endpoint was last updated.",
			},
		},
	}
}

type WebhookEndpointResourceModel struct {
	Id             types.String `tfsdk:"id"`
	ProjectId      types.String `tfsdk:"project_id"`
	Url            types.String `tfsdk:"url"`
	EventTypes     types.List   `tfsdk:"event_types"`
	Enabled        types.Bool   `tfsdk:"enabled"`
	DisabledReason types.String `tfsdk:"disabled_reason"`
	Secret         types.String `tfsdk:"secret"`
	CreatedAt      types.String `tfsdk:"created_at"`
	UpdatedAt      types.String `tfsdk:"updated_at"`
}
