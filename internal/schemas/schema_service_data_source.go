package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func ServiceDataSourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Looks up the IDs of services by name. Use the IDs in `service_ids` fields of rules.\n\n**Limitation:** only the first 100 services seen in the last 7 days are searched. A service outside that set is reported as not found.",
		Attributes: map[string]schema.Attribute{
			"services": schema.SetAttribute{
				MarkdownDescription: "Names of the services to look up, as shown in the Traceable UI. Names are matched exactly (case-sensitive); the read fails if any name is not found.",
				Required:            true,
				ElementType:         types.StringType,
			},
			"service_ids": schema.SetAttribute{
				MarkdownDescription: "IDs of the matched services.",
				ElementType:         types.StringType,
				Computed:            true,
			},
		},
	}
}
