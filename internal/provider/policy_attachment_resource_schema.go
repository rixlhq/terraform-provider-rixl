package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func PolicyAttachmentResourceSchema(_ context.Context) rschema.Schema {
	return rschema.Schema{
		Description:         "Attaches an IAM access policy to an identity (user, API key, or client auth credential) within a Rixl organization.",
		MarkdownDescription: "Attaches an IAM access policy to an identity (user, API key, or client auth credential) within a Rixl organization.",
		Attributes: map[string]rschema.Attribute{
			"id": rschema.StringAttribute{
				Computed:            true,
				Description:         "Unique identifier of the policy attachment.",
				MarkdownDescription: "Unique identifier of the policy attachment.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"org_id": rschema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the organization containing the policy and identity.",
				MarkdownDescription: "Identifier of the organization containing the policy and identity.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"policy_id": rschema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the IAM access policy to attach.",
				MarkdownDescription: "Identifier of the IAM access policy to attach.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"identity_type": rschema.StringAttribute{
				Required:            true,
				Description:         "Type of identity receiving the policy attachment. Valid values: POLICY_IDENTITY_TYPE_UNSPECIFIED, POLICY_IDENTITY_TYPE_USER, POLICY_IDENTITY_TYPE_API_KEY, POLICY_IDENTITY_TYPE_CLIENTAUTH_CREDENTIAL.",
				MarkdownDescription: "Type of identity receiving the policy attachment. Valid values: `POLICY_IDENTITY_TYPE_UNSPECIFIED`, `POLICY_IDENTITY_TYPE_USER`, `POLICY_IDENTITY_TYPE_API_KEY`, `POLICY_IDENTITY_TYPE_CLIENTAUTH_CREDENTIAL`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(
						"POLICY_IDENTITY_TYPE_UNSPECIFIED",
						"POLICY_IDENTITY_TYPE_USER",
						"POLICY_IDENTITY_TYPE_API_KEY",
						"POLICY_IDENTITY_TYPE_CLIENTAUTH_CREDENTIAL",
					),
				},
			},
			"identity_id": rschema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the user, API key, or client auth credential to attach the policy to.",
				MarkdownDescription: "Identifier of the user, API key, or client auth credential to attach the policy to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"created_at": rschema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the policy attachment was created.",
				MarkdownDescription: "Timestamp when the policy attachment was created.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

type PolicyAttachmentModel struct {
	Id           types.String `tfsdk:"id"`
	OrgId        types.String `tfsdk:"org_id"`
	PolicyId     types.String `tfsdk:"policy_id"`
	IdentityType types.String `tfsdk:"identity_type"`
	IdentityId   types.String `tfsdk:"identity_id"`
	CreatedAt    types.String `tfsdk:"created_at"`
}
