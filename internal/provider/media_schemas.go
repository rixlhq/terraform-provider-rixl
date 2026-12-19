package provider

import (
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

func fileResourceAttributes() map[string]rschema.Attribute {
	return map[string]rschema.Attribute{
		"created_at": rschema.StringAttribute{
			Computed:            true,
			Description:         "Timestamp when the media file record was created.",
			MarkdownDescription: "Timestamp when the media file record was created.",
		},
		"format": rschema.StringAttribute{
			Computed:            true,
			Description:         "Detected file format or container type.",
			MarkdownDescription: "Detected file format or container type.",
		},
		"id": rschema.StringAttribute{
			Computed:            true,
			Description:         "Unique identifier of the underlying file.",
			MarkdownDescription: "Unique identifier of the underlying file.",
		},
		"name": rschema.StringAttribute{
			Computed:            true,
			Description:         "Display name of the file.",
			MarkdownDescription: "Display name of the file.",
		},
		"project_id": rschema.StringAttribute{
			Computed:            true,
			Description:         "ID of the Rixl project that owns this file.",
			MarkdownDescription: "ID of the Rixl project that owns this file.",
		},
		"size": rschema.Int64Attribute{
			Computed:            true,
			Description:         "File size in bytes.",
			MarkdownDescription: "File size in bytes.",
		},
		"status": rschema.StringAttribute{
			Computed:            true,
			Description:         "Processing status of the file.",
			MarkdownDescription: "Processing status of the file.",
		},
		"updated_at": rschema.StringAttribute{
			Computed:            true,
			Description:         "Timestamp when the media file record was last updated.",
			MarkdownDescription: "Timestamp when the media file record was last updated.",
		},
		"url": rschema.StringAttribute{
			Computed:            true,
			Description:         "Delivery URL for accessing the file.",
			MarkdownDescription: "Delivery URL for accessing the file.",
		},
	}
}

func imageResourceAttributes() map[string]rschema.Attribute {
	return map[string]rschema.Attribute{
		"attached_to_video": rschema.BoolAttribute{
			Computed:            true,
			Description:         "Whether the image is attached to a video (for example, as a poster).",
			MarkdownDescription: "Whether the image is attached to a video (for example, as a poster).",
		},
		"file": rschema.SingleNestedAttribute{
			Computed:            true,
			Description:         "Underlying stored file metadata for the image.",
			MarkdownDescription: "Underlying stored file metadata for the image.",
			Attributes:          fileResourceAttributes(),
		},
		"height": rschema.Int64Attribute{
			Computed:            true,
			Description:         "Image height in pixels.",
			MarkdownDescription: "Image height in pixels.",
		},
		"id": rschema.StringAttribute{
			Computed:            true,
			Description:         "Unique identifier of the image.",
			MarkdownDescription: "Unique identifier of the image.",
		},
		"thumbhash": rschema.StringAttribute{
			Computed:            true,
			Description:         "Compact ThumbHash placeholder string for progressive rendering.",
			MarkdownDescription: "Compact ThumbHash placeholder string for progressive rendering.",
		},
		"visibility": rschema.StringAttribute{
			Computed:            true,
			Description:         "Visibility setting of the image.",
			MarkdownDescription: "Visibility setting of the image.",
		},
		"width": rschema.Int64Attribute{
			Computed:            true,
			Description:         "Image width in pixels.",
			MarkdownDescription: "Image width in pixels.",
		},
	}
}

func fileDataSourceAttributes() map[string]dschema.Attribute {
	return map[string]dschema.Attribute{
		"created_at": dschema.StringAttribute{
			Computed:            true,
			Description:         "Timestamp when the media file record was created.",
			MarkdownDescription: "Timestamp when the media file record was created.",
		},
		"format": dschema.StringAttribute{
			Computed:            true,
			Description:         "Detected file format or container type.",
			MarkdownDescription: "Detected file format or container type.",
		},
		"id": dschema.StringAttribute{
			Computed:            true,
			Description:         "Unique identifier of the underlying file.",
			MarkdownDescription: "Unique identifier of the underlying file.",
		},
		"name": dschema.StringAttribute{
			Computed:            true,
			Description:         "Display name of the file.",
			MarkdownDescription: "Display name of the file.",
		},
		"project_id": dschema.StringAttribute{
			Computed:            true,
			Description:         "ID of the Rixl project that owns this file.",
			MarkdownDescription: "ID of the Rixl project that owns this file.",
		},
		"size": dschema.Int64Attribute{
			Computed:            true,
			Description:         "File size in bytes.",
			MarkdownDescription: "File size in bytes.",
		},
		"status": dschema.StringAttribute{
			Computed:            true,
			Description:         "Processing status of the file.",
			MarkdownDescription: "Processing status of the file.",
		},
		"updated_at": dschema.StringAttribute{
			Computed:            true,
			Description:         "Timestamp when the media file record was last updated.",
			MarkdownDescription: "Timestamp when the media file record was last updated.",
		},
		"url": dschema.StringAttribute{
			Computed:            true,
			Description:         "Delivery URL for accessing the file.",
			MarkdownDescription: "Delivery URL for accessing the file.",
		},
	}
}

func imageDataSourceAttributes() map[string]dschema.Attribute {
	return map[string]dschema.Attribute{
		"attached_to_video": dschema.BoolAttribute{
			Computed:            true,
			Description:         "Whether the image is attached to a video (for example, as a poster).",
			MarkdownDescription: "Whether the image is attached to a video (for example, as a poster).",
		},
		"file": dschema.SingleNestedAttribute{
			Computed:            true,
			Description:         "Underlying stored file metadata for the image.",
			MarkdownDescription: "Underlying stored file metadata for the image.",
			Attributes:          fileDataSourceAttributes(),
		},
		"height": dschema.Int64Attribute{
			Computed:            true,
			Description:         "Image height in pixels.",
			MarkdownDescription: "Image height in pixels.",
		},
		"id": dschema.StringAttribute{
			Computed:            true,
			Description:         "Unique identifier of the image.",
			MarkdownDescription: "Unique identifier of the image.",
		},
		"thumbhash": dschema.StringAttribute{
			Computed:            true,
			Description:         "Compact ThumbHash placeholder string for progressive rendering.",
			MarkdownDescription: "Compact ThumbHash placeholder string for progressive rendering.",
		},
		"visibility": dschema.StringAttribute{
			Computed:            true,
			Description:         "Visibility setting of the image.",
			MarkdownDescription: "Visibility setting of the image.",
		},
		"width": dschema.Int64Attribute{
			Computed:            true,
			Description:         "Image width in pixels.",
			MarkdownDescription: "Image width in pixels.",
		},
	}
}
