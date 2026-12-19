package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func BlogSubscriptionResourceSchema() schema.Schema {
	return schema.Schema{
		Description:         "Manages a user's subscription preference to Rixl blog and product updates.",
		MarkdownDescription: "Manages a user's subscription preference to Rixl blog and product updates.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Identifier of the blog subscription preference.",
				MarkdownDescription: "Identifier of the blog subscription preference.",
			},
			"user_id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Identifier of the user whose blog subscription preference is managed.",
				MarkdownDescription: "Identifier of the user whose blog subscription preference is managed.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"subscribed": schema.BoolAttribute{
				Required:            true,
				Description:         "Whether the user is subscribed to Rixl blog and product updates.",
				MarkdownDescription: "Whether the user is subscribed to Rixl blog and product updates.",
			},
			"subscribed_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the user subscribed to blog updates.",
				MarkdownDescription: "Timestamp when the user subscribed to blog updates.",
			},
		},
	}
}

type BlogSubscriptionResourceModel struct {
	Id           types.String `tfsdk:"id"`
	UserId       types.String `tfsdk:"user_id"`
	Subscribed   types.Bool   `tfsdk:"subscribed"`
	SubscribedAt types.String `tfsdk:"subscribed_at"`
}
