package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func ImageResourceSchema(_ context.Context) schema.Schema {
	attrs := imageResourceAttributes()
	setResourceAttrDescription(attrs, "attached_to_video", "Whether the image is attached to a video (for example as a poster).")
	setResourceAttrDescription(attrs, "file", "Underlying file metadata for the image asset.")
	setResourceAttrDescription(attrs, "height", "Image height in pixels.")
	setResourceAttrDescription(attrs, "id", "Unique identifier of the image.")
	setResourceAttrDescription(attrs, "thumbhash", "Compact ThumbHash placeholder string generated for the image.")
	setResourceAttrDescription(attrs, "visibility", "Visibility setting for the image asset.")
	setResourceAttrDescription(attrs, "width", "Image width in pixels.")
	attrs["file_path"] = schema.StringAttribute{
		Required:            true,
		Description:         "Local filesystem path to the image file to upload.",
		MarkdownDescription: "Local filesystem path to the image file to upload.",
		PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
	}
	attrs["name"] = schema.StringAttribute{
		Optional:            true,
		Computed:            true,
		Description:         "Display name of the image asset.",
		MarkdownDescription: "Display name of the image asset.",
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.RequiresReplace(),
		},
	}
	attrs["project_id"] = schema.StringAttribute{
		Required:            true,
		Description:         "Identifier of the project that owns the image.",
		MarkdownDescription: "Identifier of the project that owns the image.",
		PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
	}
	return schema.Schema{
		Description:         "Uploads and manages image assets in Rixl with automatic dimensions calculation and thumbhash generation.",
		MarkdownDescription: "Uploads and manages image assets in Rixl with automatic dimensions calculation and thumbhash generation.",
		Attributes:          attrs,
	}
}

func setResourceAttrDescription(attrs map[string]schema.Attribute, name, desc string) {
	switch a := attrs[name].(type) {
	case schema.BoolAttribute:
		a.Description = desc
		a.MarkdownDescription = desc
		attrs[name] = a
	case schema.Int64Attribute:
		a.Description = desc
		a.MarkdownDescription = desc
		attrs[name] = a
	case schema.StringAttribute:
		a.Description = desc
		a.MarkdownDescription = desc
		attrs[name] = a
	case schema.SingleNestedAttribute:
		a.Description = desc
		a.MarkdownDescription = desc
		attrs[name] = a
	}
}

type ImageResourceModel struct {
	ImageDataSourceModel

	ProjectId types.String `tfsdk:"project_id"`
	Name      types.String `tfsdk:"name"`
	FilePath  types.String `tfsdk:"file_path"`
}
