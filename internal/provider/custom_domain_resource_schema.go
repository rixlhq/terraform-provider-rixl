package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func CustomDomainResourceSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Description:         "Manages and verifies an organization custom domain in Rixl.",
		MarkdownDescription: "Manages and verifies an organization custom domain in Rixl.",
		Attributes: map[string]schema.Attribute{
			"org_id": schema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the organization that owns the custom domain.",
				MarkdownDescription: "Identifier of the organization that owns the custom domain.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"domain": schema.StringAttribute{
				Required:            true,
				Description:         "Custom domain name to register and verify for the organization.",
				MarkdownDescription: "Custom domain name to register and verify for the organization.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"present": schema.BoolAttribute{
				Computed:            true,
				Description:         "Whether a custom domain verification record is currently present for the organization.",
				MarkdownDescription: "Whether a custom domain verification record is currently present for the organization.",
			},
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Identifier of the custom domain (defaults to the domain name).",
				MarkdownDescription: "Identifier of the custom domain (defaults to the domain name).",
			},
			"status": schema.SingleNestedAttribute{
				Computed:            true,
				Description:         "Current verification status details for the custom domain.",
				MarkdownDescription: "Current verification status details for the custom domain.",
				Attributes: map[string]schema.Attribute{
					"suggest_join": schema.BoolAttribute{
						Computed:            true,
						Description:         "Whether users with matching email domains are suggested or permitted to join the organization.",
						MarkdownDescription: "Whether users with matching email domains are suggested or permitted to join the organization.",
					},
					"pending": schema.SingleNestedAttribute{
						Computed:            true,
						Description:         "Pending domain verification details, present while verification is in progress.",
						MarkdownDescription: "Pending domain verification details, present while verification is in progress.",
						Attributes: map[string]schema.Attribute{
							"verification_token": schema.StringAttribute{
								Computed:            true,
								Sensitive:           true,
								Description:         "Token used to verify ownership of the domain.",
								MarkdownDescription: "Token used to verify ownership of the domain.",
							},
							"expires_at": schema.StringAttribute{
								Computed:            true,
								Description:         "Timestamp when the pending verification token expires.",
								MarkdownDescription: "Timestamp when the pending verification token expires.",
							},
						},
					},
					"verified": schema.SingleNestedAttribute{
						Computed:            true,
						Description:         "Verified domain details, present once domain ownership is verified.",
						MarkdownDescription: "Verified domain details, present once domain ownership is verified.",
						Attributes: map[string]schema.Attribute{
							"verified_at": schema.StringAttribute{
								Computed:            true,
								Description:         "Timestamp when the domain was verified.",
								MarkdownDescription: "Timestamp when the domain was verified.",
							},
						},
					},
				},
			},
		},
	}
}

type CustomDomainResourceModel struct {
	OrgId   types.String `tfsdk:"org_id"`
	Domain  types.String `tfsdk:"domain"`
	Present types.Bool   `tfsdk:"present"`
	Id      types.String `tfsdk:"id"`
	Status  types.Object `tfsdk:"status"`
}
