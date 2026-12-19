package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func BillingAddressResourceSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Description:         "Manages the organization billing and invoicing address in Rixl.",
		MarkdownDescription: "Manages the organization billing and invoicing address in Rixl.",
		Attributes: map[string]schema.Attribute{
			"city": schema.StringAttribute{
				Required:            true,
				Description:         "City for the billing address.",
				MarkdownDescription: "City for the billing address.",
			},
			"country": schema.StringAttribute{
				Required:            true,
				Description:         "Country for the billing address.",
				MarkdownDescription: "Country for the billing address.",
			},
			"email": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Billing contact email address.",
				MarkdownDescription: "Billing contact email address.",
			},
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Identifier of the billing address.",
				MarkdownDescription: "Identifier of the billing address.",
			},
			"line1": schema.StringAttribute{
				Required:            true,
				Description:         "Primary street address line.",
				MarkdownDescription: "Primary street address line.",
			},
			"line2": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Secondary street address line (suite, apartment, or unit).",
				MarkdownDescription: "Secondary street address line (suite, apartment, or unit).",
			},
			"name": schema.StringAttribute{
				Required:            true,
				Description:         "Recipient or legal entity name on the billing address.",
				MarkdownDescription: "Recipient or legal entity name on the billing address.",
			},
			"org_id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Identifier of the organization the billing address belongs to.",
				MarkdownDescription: "Identifier of the organization the billing address belongs to.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"phone": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Billing contact phone number.",
				MarkdownDescription: "Billing contact phone number.",
			},
			"postal_code": schema.StringAttribute{
				Required:            true,
				Description:         "Postal or ZIP code for the billing address.",
				MarkdownDescription: "Postal or ZIP code for the billing address.",
			},
			"state": schema.StringAttribute{
				Required:            true,
				Description:         "State, province, or region for the billing address.",
				MarkdownDescription: "State, province, or region for the billing address.",
			},
		},
	}
}

type BillingAddressResourceModel struct {
	Id         types.String `tfsdk:"id"`
	OrgId      types.String `tfsdk:"org_id"`
	Name       types.String `tfsdk:"name"`
	Line1      types.String `tfsdk:"line1"`
	Line2      types.String `tfsdk:"line2"`
	City       types.String `tfsdk:"city"`
	State      types.String `tfsdk:"state"`
	PostalCode types.String `tfsdk:"postal_code"`
	Country    types.String `tfsdk:"country"`
	Phone      types.String `tfsdk:"phone"`
	Email      types.String `tfsdk:"email"`
}
