package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func DataTypeDataSourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Looks up the IDs of data types by name. Use the IDs in `data_type_ids` fields of DLP rules.",
		Attributes: map[string]schema.Attribute{
			"data_types": schema.SetAttribute{
				MarkdownDescription: "Display names of the data types to look up, as shown in the Traceable UI. Names are matched exactly (case-sensitive); the read fails if any name is not found.",
				Required:            true,
				ElementType:         types.StringType,
			},
			"data_type_ids": schema.SetAttribute{
				MarkdownDescription: "IDs of the matched data types.",
				ElementType:         types.StringType,
				Computed:            true,
			},
		},
	}
}
