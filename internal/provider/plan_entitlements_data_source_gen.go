package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func PlanEntitlementsDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"custom_domain":   schema.BoolAttribute{Computed: true},
			"verified_domain": schema.BoolAttribute{Computed: true},
			"support_cases":   schema.BoolAttribute{Computed: true},
			"support_chat":    schema.BoolAttribute{Computed: true},
			"limits": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"max_projects":           schema.Int64Attribute{Computed: true},
					"max_videos":             schema.Int64Attribute{Computed: true},
					"max_images":             schema.Int64Attribute{Computed: true},
					"max_team_members":       schema.Int64Attribute{Computed: true},
					"storage_bytes":          schema.StringAttribute{Computed: true},
					"bandwidth_bytes":        schema.StringAttribute{Computed: true},
					"api_requests_per_month": schema.Int64Attribute{Computed: true},
				},
			},
		},
	}
}

type PlanEntitlementsDataSourceModel struct {
	CustomDomain   types.Bool   `tfsdk:"custom_domain"`
	VerifiedDomain types.Bool   `tfsdk:"verified_domain"`
	SupportCases   types.Bool   `tfsdk:"support_cases"`
	SupportChat    types.Bool   `tfsdk:"support_chat"`
	Limits         types.Object `tfsdk:"limits"`
}
