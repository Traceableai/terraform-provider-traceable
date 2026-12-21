package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func ApiNamingResourceSchema() schema.Schema {
	return schema.Schema{
		Description: "Manages an API naming rule.\n\n" +
			"`regexes` and `values` must have the same number of elements. Import is not supported.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:         "Unique identifier for the API naming rule",
				Computed:            true,
				MarkdownDescription: "Identifier of the API Naming Rule",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "The name of the API naming rule. Changing it destroys the rule and creates a new one.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"disabled": schema.BoolAttribute{
				Description: "Set to `true` to disable the rule, `false` to enable it.",
				Required:    true,
			},
			"regexes": schema.SetAttribute{
				Description: "List of regex patterns for the rule. Must have the same number of elements as `values`.",
				Required:    true,
				ElementType: types.StringType,
			},
			"values": schema.SetAttribute{
				Description: "Values for the regex patterns. Must have the same number of elements as `regexes`.",
				Required:    true,
				ElementType: types.StringType,
			},
			"service_names": schema.SetAttribute{
				Description: "List of service names to apply the rule",
				Required:    true,
				ElementType: types.StringType,
			},
			"environment_names": schema.SetAttribute{
				Description: "List of environment names to apply the rule",
				Required:    true,
				ElementType: types.StringType,
			},
		},
	}
}
