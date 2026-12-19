package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func UsageStatusDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"org_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
			},
			"plan_name": schema.StringAttribute{
				Computed: true,
			},
			"metrics": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"metric":  schema.StringAttribute{Computed: true},
						"used":    schema.StringAttribute{Computed: true},
						"limit":   schema.StringAttribute{Computed: true},
						"percent": schema.Float64Attribute{Computed: true},
						"state":   schema.StringAttribute{Computed: true},
						"as_of":   schema.StringAttribute{Computed: true},
						"source":  schema.StringAttribute{Computed: true},
					},
				},
			},
			"notices": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":         schema.StringAttribute{Computed: true},
						"kind":       schema.StringAttribute{Computed: true},
						"metric":     schema.StringAttribute{Computed: true},
						"created_at": schema.StringAttribute{Computed: true},
						"actions": schema.ListAttribute{
							ElementType: types.StringType,
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

type UsageStatusDataSourceModel struct {
	OrgId    types.String `tfsdk:"org_id"`
	PlanName types.String `tfsdk:"plan_name"`
	Metrics  types.List   `tfsdk:"metrics"`
	Notices  types.List   `tfsdk:"notices"`
}
