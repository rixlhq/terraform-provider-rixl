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
				Computed:            true,
				Description:         "Unique identifier of the invitation.",
				MarkdownDescription: "Unique identifier of the invitation.",
			},
			"org_id": schema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the organization the invitation belongs to.",
				MarkdownDescription: "Identifier of the organization the invitation belongs to.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"email": schema.StringAttribute{
				Required:            true,
				Description:         "Email address of the invited user.",
				MarkdownDescription: "Email address of the invited user.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"role": schema.StringAttribute{
				Required:            true,
				Description:         "Membership role granted when the invitation is accepted.",
				MarkdownDescription: "Membership role granted when the invitation is accepted.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"state": schema.StringAttribute{
				Computed:            true,
				Description:         "Current status of the invitation.",
				MarkdownDescription: "Current status of the invitation.",
			},
			"invited_by_id": schema.StringAttribute{
				Computed:            true,
				Description:         "Identifier of the user who sent the invitation.",
				MarkdownDescription: "Identifier of the user who sent the invitation.",
			},
			"invited_by_display_name": schema.StringAttribute{
				Computed:            true,
				Description:         "Display name of the user who sent the invitation.",
				MarkdownDescription: "Display name of the user who sent the invitation.",
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the invitation was created.",
				MarkdownDescription: "Timestamp when the invitation was created.",
			},
			"last_sent_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the invitation email was most recently sent.",
				MarkdownDescription: "Timestamp when the invitation email was most recently sent.",
			},
			"resend_available_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the invitation email becomes eligible to be resent.",
				MarkdownDescription: "Timestamp when the invitation email becomes eligible to be resent.",
			},
			"expires_at": schema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the invitation expires.",
				MarkdownDescription: "Timestamp when the invitation expires.",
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
