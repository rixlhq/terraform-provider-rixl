package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func DomainAutoJoinResourceSchema() schema.Schema {
	return schema.Schema{
		Description:         "Configures whether users with matching corporate email domains can automatically join a Rixl organization.",
		MarkdownDescription: "Configures whether users with matching corporate email domains can automatically join a Rixl organization.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Identifier of the domain auto-join setting (defaults to the organization ID).",
				MarkdownDescription: "Identifier of the domain auto-join setting (defaults to the organization ID).",
			},
			"org_id": schema.StringAttribute{
				Required:            true,
				Description:         "Identifier of the organization to configure domain auto-join for.",
				MarkdownDescription: "Identifier of the organization to configure domain auto-join for.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"enabled": schema.BoolAttribute{
				Required:            true,
				Description:         "Whether users with matching corporate email domains can automatically join the organization.",
				MarkdownDescription: "Whether users with matching corporate email domains can automatically join the organization.",
			},
			"present": schema.BoolAttribute{
				Computed:            true,
				Description:         "Whether a domain auto-join setting is currently configured on the organization.",
				MarkdownDescription: "Whether a domain auto-join setting is currently configured on the organization.",
			},
		},
	}
}

type DomainAutoJoinResourceModel struct {
	Id      types.String `tfsdk:"id"`
	OrgId   types.String `tfsdk:"org_id"`
	Enabled types.Bool   `tfsdk:"enabled"`
	Present types.Bool   `tfsdk:"present"`
}
