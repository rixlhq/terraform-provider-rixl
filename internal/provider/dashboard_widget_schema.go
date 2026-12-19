package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func DashboardWidgetResourceSchema() schema.Schema {
	filterAttrs := map[string]schema.Attribute{
		"field": schema.StringAttribute{
			Optional:            true,
			Description:         "Field name to filter on.",
			MarkdownDescription: "Field name to filter on.",
		},
		"operator": schema.StringAttribute{
			Optional:            true,
			Description:         "Filter comparison operator.",
			MarkdownDescription: "Filter comparison operator.",
		},
		"values": schema.ListAttribute{
			ElementType:         types.StringType,
			Optional:            true,
			Description:         "List of values matched by the filter.",
			MarkdownDescription: "List of values matched by the filter.",
		},
	}

	return schema.Schema{
		Description:         "Manages an analytics or monitoring widget inside a Rixl dashboard.",
		MarkdownDescription: "Manages an analytics or monitoring widget inside a Rixl dashboard.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Unique identifier of the dashboard widget.",
				MarkdownDescription: "Unique identifier of the dashboard widget.",
			},
			"dashboard_id": schema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the dashboard containing the widget.",
				MarkdownDescription: "Identifier of the dashboard containing the widget.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"title": schema.StringAttribute{
				Required:            true,
				Description:         "Display title of the widget.",
				MarkdownDescription: "Display title of the widget.",
			},
			"chart_type": schema.StringAttribute{
				Required:            true,
				Description:         "Visualization chart type rendered by the widget.",
				MarkdownDescription: "Visualization chart type rendered by the widget.",
			},
			"dataset": schema.StringAttribute{
				Required:            true,
				Description:         "Analytics dataset queried by the widget.",
				MarkdownDescription: "Analytics dataset queried by the widget.",
			},
			"metric": schema.StringAttribute{
				Required:            true,
				Description:         "Metric computed and displayed by the widget.",
				MarkdownDescription: "Metric computed and displayed by the widget.",
			},
			"group_by": schema.ListAttribute{
				ElementType:         types.StringType,
				Optional:            true,
				Description:         "Fields used to group the widget query results.",
				MarkdownDescription: "Fields used to group the widget query results.",
			},
			"filters": schema.ListNestedAttribute{
				Optional:            true,
				Description:         "List of filters applied to the widget query.",
				MarkdownDescription: "List of filters applied to the widget query.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: filterAttrs,
				},
			},
			"interval": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Time bucket interval for time-series aggregation.",
				MarkdownDescription: "Time bucket interval for time-series aggregation.",
			},
			"limit": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Description:         "Maximum number of data points or series returned.",
				MarkdownDescription: "Maximum number of data points or series returned.",
			},
			"pos_x": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Description:         "Horizontal grid position of the widget on the dashboard.",
				MarkdownDescription: "Horizontal grid position of the widget on the dashboard.",
			},
			"pos_y": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Description:         "Vertical grid position of the widget on the dashboard.",
				MarkdownDescription: "Vertical grid position of the widget on the dashboard.",
			},
			"width": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Description:         "Width of the widget in dashboard grid units.",
				MarkdownDescription: "Width of the widget in dashboard grid units.",
			},
			"height": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Description:         "Height of the widget in dashboard grid units.",
				MarkdownDescription: "Height of the widget in dashboard grid units.",
			},
			"sort_order": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Description:         "Display ordering index of the widget within the dashboard.",
				MarkdownDescription: "Display ordering index of the widget within the dashboard.",
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the widget was created.",
				MarkdownDescription: "Timestamp when the widget was created.",
			},
			"updated_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the widget was last updated.",
				MarkdownDescription: "Timestamp when the widget was last updated.",
			},
			"spec_version": schema.Int64Attribute{
				Computed:            true,
				Description:         "Schema specification version of the widget configuration.",
				MarkdownDescription: "Schema specification version of the widget configuration.",
			},
			"dashboard_revision": schema.Int64Attribute{
				Computed:            true,
				Description:         "Parent dashboard revision number after the most recent widget change.",
				MarkdownDescription: "Parent dashboard revision number after the most recent widget change.",
			},
		},
	}
}

type DashboardWidgetResourceModel struct {
	Id                types.String `tfsdk:"id"`
	DashboardId       types.String `tfsdk:"dashboard_id"`
	Title             types.String `tfsdk:"title"`
	ChartType         types.String `tfsdk:"chart_type"`
	Dataset           types.String `tfsdk:"dataset"`
	Metric            types.String `tfsdk:"metric"`
	GroupBy           types.List   `tfsdk:"group_by"`
	Filters           types.List   `tfsdk:"filters"`
	Interval          types.String `tfsdk:"interval"`
	Limit             types.Int64  `tfsdk:"limit"`
	PosX              types.Int64  `tfsdk:"pos_x"`
	PosY              types.Int64  `tfsdk:"pos_y"`
	Width             types.Int64  `tfsdk:"width"`
	Height            types.Int64  `tfsdk:"height"`
	SortOrder         types.Int64  `tfsdk:"sort_order"`
	CreatedAt         types.String `tfsdk:"created_at"`
	UpdatedAt         types.String `tfsdk:"updated_at"`
	SpecVersion       types.Int64  `tfsdk:"spec_version"`
	DashboardRevision types.Int64  `tfsdk:"dashboard_revision"`
}
