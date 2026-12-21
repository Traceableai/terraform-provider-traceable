package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func DatasetDataSourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Looks up the IDs of data sets by name. Use the IDs in `data_set_ids` fields, for example in `traceable_data_loss_prevention_user_based` rules.",
		Attributes: map[string]schema.Attribute{
			"data_sets": schema.SetAttribute{
				MarkdownDescription: "Display names of the data sets to look up, as shown in the Traceable UI. Names are matched exactly (case-sensitive); the read fails if any name is not found.",
				Required:            true,
				ElementType:         types.StringType,
			},
			"data_set_ids": schema.SetAttribute{
				MarkdownDescription: "IDs of the matched data sets.",
				ElementType:         types.StringType,
				Computed:            true,
			},
		},
	}
}
