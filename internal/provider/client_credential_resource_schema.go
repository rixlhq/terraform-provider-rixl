package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func ClientCredentialResourceSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Description:         "Manages OAuth 2.0 client credentials (client ID and client secret) for machine-to-machine authentication.",
		MarkdownDescription: "Manages OAuth 2.0 client credentials (client ID and client secret) for machine-to-machine authentication.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Unique identifier of the client credential.",
				MarkdownDescription: "Unique identifier of the client credential.",
			},
			"name": schema.StringAttribute{
				Required:            true,
				Description:         "Display name of the client credential.",
				MarkdownDescription: "Display name of the client credential.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"org_id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Identifier of the organization that owns the client credential.",
				MarkdownDescription: "Identifier of the organization that owns the client credential.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"alg": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Signing algorithm used for the client credential.",
				MarkdownDescription: "Signing algorithm used for the client credential.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"client_id": schema.StringAttribute{
				Computed:            true,
				Description:         "OAuth 2.0 client identifier assigned to the credential.",
				MarkdownDescription: "OAuth 2.0 client identifier assigned to the credential.",
			},
			"client_secret": schema.StringAttribute{
				Computed:            true,
				Sensitive:           true,
				Description:         "OAuth 2.0 client secret value. Returned only when the credential is created.",
				MarkdownDescription: "OAuth 2.0 client secret value. Returned only when the credential is created.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the client credential was created (RFC 3339 format, e.g. \"2024-12-25T12:00:00Z\").",
				MarkdownDescription: "Timestamp when the client credential was created (RFC 3339 format, e.g. `\"2024-12-25T12:00:00Z\"`).",
			},
			"kid": schema.StringAttribute{
				Computed:            true,
				Description:         "Key identifier (kid) associated with the client credential.",
				MarkdownDescription: "Key identifier (`kid`) associated with the client credential.",
			},
			"last_used_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the client credential was last used (RFC 3339 format, e.g. \"2024-12-25T12:00:00Z\").",
				MarkdownDescription: "Timestamp when the client credential was last used (RFC 3339 format, e.g. `\"2024-12-25T12:00:00Z\"`).",
			},
			"status": schema.StringAttribute{
				Computed:            true,
				Description:         "Current status of the client credential.",
				MarkdownDescription: "Current status of the client credential.",
			},
		},
	}
}

type ClientCredentialModel struct {
	Alg          types.String `tfsdk:"alg"`
	ClientId     types.String `tfsdk:"client_id"`
	ClientSecret types.String `tfsdk:"client_secret"`
	CreatedAt    types.String `tfsdk:"created_at"`
	Id           types.String `tfsdk:"id"`
	Kid          types.String `tfsdk:"kid"`
	LastUsedAt   types.String `tfsdk:"last_used_at"`
	Name         types.String `tfsdk:"name"`
	OrgId        types.String `tfsdk:"org_id"`
	Status       types.String `tfsdk:"status"`
}
