package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func EndpointLabelsDataSourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Looks up the IDs of endpoint labels by name. Use the IDs in `endpoint_labels` fields of rate limiting, enumeration and DLP rules.",
		Attributes: map[string]schema.Attribute{
			"labels": schema.SetAttribute{
				MarkdownDescription: "Display names of the endpoint labels to look up, as shown in the Traceable UI. Names are matched exactly (case-sensitive); the read fails if any name is not found.",
				Required:            true,
				ElementType:         types.StringType,
			},
			"label_ids": schema.SetAttribute{
				MarkdownDescription: "IDs of the matched endpoint labels.",
				ElementType:         types.StringType,
				Computed:            true,
			},
		},
	}
}
