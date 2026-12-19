package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func OrganizationMemberResourceSchema() schema.Schema {
	return schema.Schema{
		Description:         "Manages member assignment and role in a Rixl organization.",
		MarkdownDescription: "Manages member assignment and role in a Rixl organization.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Identifier of the organization membership.",
				MarkdownDescription: "Identifier of the organization membership.",
			},
			"org_id": schema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the organization the member belongs to.",
				MarkdownDescription: "Identifier of the organization the member belongs to.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"user_id": schema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the user whose membership is managed. The user must already belong to the organization via invitation.",
				MarkdownDescription: "Identifier of the user whose membership is managed. The user must already belong to the organization via invitation.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"role": schema.StringAttribute{
				Required:            true,
				Description:         "Membership role assigned to the user within the organization.",
				MarkdownDescription: "Membership role assigned to the user within the organization.",
			},
			"state": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Current membership state of the user within the organization.",
				MarkdownDescription: "Current membership state of the user within the organization.",
			},
			"email": schema.StringAttribute{
				Computed:            true,
				Description:         "Email address of the member.",
				MarkdownDescription: "Email address of the member.",
			},
			"first_name": schema.StringAttribute{
				Computed:            true,
				Description:         "First name of the member.",
				MarkdownDescription: "First name of the member.",
			},
			"last_name": schema.StringAttribute{
				Computed:            true,
				Description:         "Last name of the member.",
				MarkdownDescription: "Last name of the member.",
			},
			"joined_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the user joined the organization.",
				MarkdownDescription: "Timestamp when the user joined the organization.",
			},
		},
	}
}

type OrganizationMemberResourceModel struct {
	Id        types.String `tfsdk:"id"`
	OrgId     types.String `tfsdk:"org_id"`
	UserId    types.String `tfsdk:"user_id"`
	Role      types.String `tfsdk:"role"`
	State     types.String `tfsdk:"state"`
	Email     types.String `tfsdk:"email"`
	FirstName types.String `tfsdk:"first_name"`
	LastName  types.String `tfsdk:"last_name"`
	JoinedAt  types.String `tfsdk:"joined_at"`
}
