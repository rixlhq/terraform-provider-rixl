package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func OrganizationInvitationResourceSchema() schema.Schema {
	return schema.Schema{
		Description:         "Manages email invitations to join a Rixl organization.",
		MarkdownDescription: "Manages email invitations to join a Rixl organization.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
			},
			"org_id": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"email": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"role": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"state": schema.StringAttribute{
				Computed: true,
			},
			"invited_by_id": schema.StringAttribute{
				Computed: true,
			},
			"invited_by_display_name": schema.StringAttribute{
				Computed: true,
			},
			"created_at": schema.StringAttribute{
				Computed: true,
			},
			"last_sent_at": schema.StringAttribute{
				Computed: true,
			},
			"resend_available_at": schema.StringAttribute{
				Computed: true,
			},
			"expires_at": schema.StringAttribute{
				Computed: true,
			},
		},
	}
}

type OrganizationInvitationResourceModel struct {
	Id                   types.String `tfsdk:"id"`
	OrgId                types.String `tfsdk:"org_id"`
	Email                types.String `tfsdk:"email"`
	Role                 types.String `tfsdk:"role"`
	State                types.String `tfsdk:"state"`
	InvitedById          types.String `tfsdk:"invited_by_id"`
	InvitedByDisplayName types.String `tfsdk:"invited_by_display_name"`
	CreatedAt            types.String `tfsdk:"created_at"`
	LastSentAt           types.String `tfsdk:"last_sent_at"`
	ResendAvailableAt    types.String `tfsdk:"resend_available_at"`
	ExpiresAt            types.String `tfsdk:"expires_at"`
}
