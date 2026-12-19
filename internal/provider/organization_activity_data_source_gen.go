package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func OrganizationActivityDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"org_id": schema.StringAttribute{Required: true},
			"page_size": schema.Int64Attribute{
				Optional: true,
			},
			"page_token": schema.StringAttribute{
				Optional: true,
			},
			"action_prefix": schema.StringAttribute{
				Optional: true,
			},
			"actor_type": schema.StringAttribute{
				Optional: true,
			},
			"actor_id": schema.StringAttribute{
				Optional: true,
			},
			"resource_type": schema.StringAttribute{
				Optional: true,
			},
			"resource_id": schema.StringAttribute{
				Optional: true,
			},
			"occurred_from": schema.StringAttribute{
				Optional: true,
			},
			"occurred_to": schema.StringAttribute{
				Optional: true,
			},
			"next_page_token": schema.StringAttribute{
				Computed: true,
			},
			"records": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":            schema.StringAttribute{Computed: true},
						"occurred_at":   schema.StringAttribute{Computed: true},
						"action":        schema.StringAttribute{Computed: true},
						"outcome":       schema.StringAttribute{Computed: true},
						"error_code":    schema.StringAttribute{Computed: true},
						"actor_type":    schema.StringAttribute{Computed: true},
						"actor_id":      schema.StringAttribute{Computed: true},
						"actor_label":   schema.StringAttribute{Computed: true},
						"resource_type": schema.StringAttribute{Computed: true},
						"resource_id":   schema.StringAttribute{Computed: true},
						"project_id":    schema.StringAttribute{Computed: true},
						"request_id":    schema.StringAttribute{Computed: true},
						"client_ip":     schema.StringAttribute{Computed: true},
						"user_agent":    schema.StringAttribute{Computed: true},
					},
				},
			},
		},
	}
}

type OrganizationActivityDataSourceModel struct {
	OrgId         types.String `tfsdk:"org_id"`
	PageSize      types.Int64  `tfsdk:"page_size"`
	PageToken     types.String `tfsdk:"page_token"`
	ActionPrefix  types.String `tfsdk:"action_prefix"`
	ActorType     types.String `tfsdk:"actor_type"`
	ActorId       types.String `tfsdk:"actor_id"`
	ResourceType  types.String `tfsdk:"resource_type"`
	ResourceId    types.String `tfsdk:"resource_id"`
	OccurredFrom  types.String `tfsdk:"occurred_from"`
	OccurredTo    types.String `tfsdk:"occurred_to"`
	NextPageToken types.String `tfsdk:"next_page_token"`
	Records       types.List   `tfsdk:"records"`
}
