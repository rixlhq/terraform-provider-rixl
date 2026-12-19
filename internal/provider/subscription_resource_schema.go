package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func SubscriptionResourceSchema(_ context.Context) schema.Schema {
	return schema.Schema{
		Description:         "Manages an organization billing subscription tier and Stripe payment plan.",
		MarkdownDescription: "Manages an organization billing subscription tier and Stripe payment plan.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Unique identifier of the subscription.",
				MarkdownDescription: "Unique identifier of the subscription.",
			},
			"org_id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Identifier of the organization the subscription belongs to.",
				MarkdownDescription: "Identifier of the organization the subscription belongs to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"payment_method_id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Description:         "Identifier of the payment method used for the subscription.",
				MarkdownDescription: "Identifier of the payment method used for the subscription.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"stripe_price_id": schema.StringAttribute{
				Required:            true,
				Description:         "Stripe price identifier corresponding to the desired subscription plan.",
				MarkdownDescription: "Stripe price identifier corresponding to the desired subscription plan.",
			},
			"plan_id": schema.StringAttribute{
				Computed:            true,
				Description:         "Identifier of the subscribed Rixl plan.",
				MarkdownDescription: "Identifier of the subscribed Rixl plan.",
			},
			"plan_name": schema.StringAttribute{
				Computed:            true,
				Description:         "Display name of the subscribed plan.",
				MarkdownDescription: "Display name of the subscribed plan.",
			},
			"plan_type": schema.StringAttribute{
				Computed:            true,
				Description:         "Type or tier classification of the subscribed plan.",
				MarkdownDescription: "Type or tier classification of the subscribed plan.",
			},
			"status": schema.StringAttribute{
				Computed:            true,
				Description:         "Current status of the subscription.",
				MarkdownDescription: "Current status of the subscription.",
			},
			"price": schema.StringAttribute{
				Computed:            true,
				Description:         "Subscription price amount.",
				MarkdownDescription: "Subscription price amount.",
			},
			"currency": schema.StringAttribute{
				Computed:            true,
				Description:         "Currency code for the subscription price.",
				MarkdownDescription: "Currency code for the subscription price.",
			},
			"current_period_end": schema.StringAttribute{
				Computed:            true,
				Description:         "End timestamp of the current billing period (RFC 3339 format, e.g. \"2024-12-25T12:00:00Z\").",
				MarkdownDescription: "End timestamp of the current billing period (RFC 3339 format, e.g. `\"2024-12-25T12:00:00Z\"`).",
			},
			"cancel_at_period_end": schema.BoolAttribute{
				Computed:            true,
				Description:         "Whether the subscription is scheduled to cancel at the end of the current billing period.",
				MarkdownDescription: "Whether the subscription is scheduled to cancel at the end of the current billing period.",
			},
			"expiring_soon": schema.BoolAttribute{
				Computed:            true,
				Description:         "Whether the subscription is expiring soon.",
				MarkdownDescription: "Whether the subscription is expiring soon.",
			},
			"trials_ending_soon": schema.BoolAttribute{
				Computed:            true,
				Description:         "Whether the subscription trial period is ending soon.",
				MarkdownDescription: "Whether the subscription trial period is ending soon.",
			},
			"stripe_customer_id": schema.StringAttribute{
				Computed:            true,
				Description:         "Stripe customer identifier associated with the organization.",
				MarkdownDescription: "Stripe customer identifier associated with the organization.",
			},
			"stripe_subscription_id": schema.StringAttribute{
				Computed:            true,
				Description:         "Stripe subscription identifier.",
				MarkdownDescription: "Stripe subscription identifier.",
			},
		},
	}
}

type SubscriptionModel struct {
	CancelAtPeriodEnd    types.Bool   `tfsdk:"cancel_at_period_end"`
	Currency             types.String `tfsdk:"currency"`
	CurrentPeriodEnd     types.String `tfsdk:"current_period_end"`
	ExpiringSoon         types.Bool   `tfsdk:"expiring_soon"`
	Id                   types.String `tfsdk:"id"`
	OrgId                types.String `tfsdk:"org_id"`
	PaymentMethodId      types.String `tfsdk:"payment_method_id"`
	PlanId               types.String `tfsdk:"plan_id"`
	PlanName             types.String `tfsdk:"plan_name"`
	PlanType             types.String `tfsdk:"plan_type"`
	Price                types.String `tfsdk:"price"`
	Status               types.String `tfsdk:"status"`
	StripeCustomerId     types.String `tfsdk:"stripe_customer_id"`
	StripePriceId        types.String `tfsdk:"stripe_price_id"`
	StripeSubscriptionId types.String `tfsdk:"stripe_subscription_id"`
	TrialsEndingSoon     types.Bool   `tfsdk:"trials_ending_soon"`
}
