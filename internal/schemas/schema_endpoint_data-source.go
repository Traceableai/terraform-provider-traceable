package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func EndpointDataSourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Looks up the IDs of API endpoints by name. Use the IDs in `endpoint_ids` fields of rules.\n\n**Limitation:** only the first 100 endpoints seen in the last 7 days are searched, and only endpoints discovered from live traffic (discovery state `DISCOVERED` or `UNDER_DISCOVERY`). An endpoint outside that set is reported as not found.",
		Attributes: map[string]schema.Attribute{
			"endpoints": schema.SetAttribute{
				MarkdownDescription: "Names of the endpoints to look up, as shown in the Traceable UI (for example `GET /api/v1/users`). Names are matched exactly (case-sensitive); the read fails if any name is not found.",
				Required:            true,
				ElementType:         types.StringType,
			},
			"endpoint_ids": schema.SetAttribute{
				MarkdownDescription: "IDs of the matched endpoints.",
				ElementType:         types.StringType,
				Computed:            true,
			},
		},
	}
}
