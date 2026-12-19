package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func ApiKeyResourceSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Description:         "Manages a Rixl API key for authenticating API requests and CI/CD automation.",
		MarkdownDescription: "Manages a Rixl API key for authenticating API requests and CI/CD automation.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Unique identifier of the API key.",
				MarkdownDescription: "Unique identifier of the API key.",
			},
			"name": schema.StringAttribute{
				Required:            true,
				Description:         "Display name of the API key.",
				MarkdownDescription: "Display name of the API key.",
			},
			"org_id": schema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the organization that owns the API key.",
				MarkdownDescription: "Identifier of the organization that owns the API key.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"project_id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Identifier of the project the API key is scoped to, if any.",
				MarkdownDescription: "Identifier of the project the API key is scoped to, if any.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"project_name": schema.StringAttribute{
				Computed:            true,
				Description:         "Name of the project the API key is scoped to.",
				MarkdownDescription: "Name of the project the API key is scoped to.",
			},
			"secret": schema.StringAttribute{
				Computed:            true,
				Sensitive:           true,
				Description:         "Generated API key secret value. Returned only when the key is created.",
				MarkdownDescription: "Generated API key secret value. Returned only when the key is created.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the API key was created (RFC 3339 format, e.g. \"2024-12-25T12:00:00Z\").",
				MarkdownDescription: "Timestamp when the API key was created (RFC 3339 format, e.g. `\"2024-12-25T12:00:00Z\"`).",
			},
			"expiring_at": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Expiration timestamp of the API key (RFC 3339 format, e.g. \"2024-12-25T12:00:00Z\").",
				MarkdownDescription: "Expiration timestamp of the API key (RFC 3339 format, e.g. `\"2024-12-25T12:00:00Z\"`).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"last_used": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the API key was last used (RFC 3339 format, e.g. \"2024-12-25T12:00:00Z\").",
				MarkdownDescription: "Timestamp when the API key was last used (RFC 3339 format, e.g. `\"2024-12-25T12:00:00Z\"`).",
			},
			"permissions": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				Description:         "Effective permission strings associated with the API key.",
				MarkdownDescription: "Effective permission strings associated with the API key.",
			},
			"policy_ids": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				Description:         "Identifiers of IAM access policies attached to the API key.",
				MarkdownDescription: "Identifiers of IAM access policies attached to the API key.",
			},
		},
	}
}

type ApiKeyModel struct {
	CreatedAt   types.String `tfsdk:"created_at"`
	ExpiringAt  types.String `tfsdk:"expiring_at"`
	Id          types.String `tfsdk:"id"`
	LastUsed    types.String `tfsdk:"last_used"`
	Name        types.String `tfsdk:"name"`
	OrgId       types.String `tfsdk:"org_id"`
	Permissions types.List   `tfsdk:"permissions"`
	PolicyIds   types.List   `tfsdk:"policy_ids"`
	ProjectId   types.String `tfsdk:"project_id"`
	ProjectName types.String `tfsdk:"project_name"`
	Secret      types.String `tfsdk:"secret"`
}
