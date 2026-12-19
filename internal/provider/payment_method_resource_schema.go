package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func PaymentMethodResourceSchema(_ context.Context) rschema.Schema {
	return rschema.Schema{
		Version:             1,
		Description:         "Attaches and manages a payment method for an organization.",
		MarkdownDescription: "Attaches and manages a payment method for an organization.",
		Attributes: map[string]rschema.Attribute{
			"id": rschema.StringAttribute{
				Computed:            true,
				Description:         "Unique identifier of the payment method.",
				MarkdownDescription: "Unique identifier of the payment method.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"org_id": rschema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Identifier of the organization the payment method belongs to.",
				MarkdownDescription: "Identifier of the organization the payment method belongs to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"payment_method_id": rschema.StringAttribute{
				Required:            true,
				Description:         "External payment method identifier (e.g. Stripe PaymentMethod ID) to attach.",
				MarkdownDescription: "External payment method identifier (e.g. Stripe PaymentMethod ID) to attach.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"set_as_default": rschema.BoolAttribute{
				Optional:            true,
				Description:         "Whether to mark this payment method as the organization's default.",
				MarkdownDescription: "Whether to mark this payment method as the organization's default.",
			},
			"type": rschema.StringAttribute{
				Computed:            true,
				Description:         "Type of payment method (e.g. card).",
				MarkdownDescription: "Type of payment method (e.g. card).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"provider_name": rschema.StringAttribute{
				Computed: true,
				Description: "Payment provider (e.g. stripe). Named provider_name because " +
					"\"provider\" is reserved by Terraform for provider selection.",
				MarkdownDescription: "Payment provider (e.g. stripe). Named `provider_name` because `provider` is reserved by Terraform for provider selection.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"details": rschema.StringAttribute{
				Computed:            true,
				Description:         "Formatted summary details of the payment method.",
				MarkdownDescription: "Formatted summary details of the payment method.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"is_default": rschema.BoolAttribute{
				Computed:            true,
				Description:         "Whether this payment method is currently the organization's default.",
				MarkdownDescription: "Whether this payment method is currently the organization's default.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"brand": rschema.StringAttribute{
				Computed:            true,
				Description:         "Card brand of the payment method, if applicable.",
				MarkdownDescription: "Card brand of the payment method, if applicable.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"last4": rschema.StringAttribute{
				Computed:            true,
				Description:         "Last four digits of the card, if applicable.",
				MarkdownDescription: "Last four digits of the card, if applicable.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"exp_month": rschema.StringAttribute{
				Computed:            true,
				Description:         "Card expiration month, if applicable.",
				MarkdownDescription: "Card expiration month, if applicable.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"exp_year": rschema.StringAttribute{
				Computed:            true,
				Description:         "Card expiration year, if applicable.",
				MarkdownDescription: "Card expiration year, if applicable.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"created_at": rschema.StringAttribute{
				Computed:            true,
				Description:         "Timestamp when the payment method was created.",
				MarkdownDescription: "Timestamp when the payment method was created.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

type PaymentMethodModel struct {
	Id              types.String `tfsdk:"id"`
	OrgId           types.String `tfsdk:"org_id"`
	PaymentMethodId types.String `tfsdk:"payment_method_id"`
	SetAsDefault    types.Bool   `tfsdk:"set_as_default"`
	Type            types.String `tfsdk:"type"`
	ProviderName    types.String `tfsdk:"provider_name"`
	Details         types.String `tfsdk:"details"`
	IsDefault       types.Bool   `tfsdk:"is_default"`
	Brand           types.String `tfsdk:"brand"`
	Last4           types.String `tfsdk:"last4"`
	ExpMonth        types.String `tfsdk:"exp_month"`
	ExpYear         types.String `tfsdk:"exp_year"`
	CreatedAt       types.String `tfsdk:"created_at"`
}
