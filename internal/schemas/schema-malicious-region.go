package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/traceableai/terraform-provider-traceable/internal/modifiers"
	"github.com/traceableai/terraform-provider-traceable/internal/validators"
)

func MaliciousRegionResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Traceable Malicious Region Resource",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Identifier of the Malicious Region Rule",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the Malicious Region Rule. Must be unique; it is also the import ID. Changing it destroys the rule and creates a new one.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"environments": schema.SetAttribute{
				MarkdownDescription: "Environments the rule applies to, as plain strings (environment names, for example `[\"production\", \"staging\"]`).",
				Optional:            true,
				ElementType:         types.StringType,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description of the Malicious Region Rule. Leave it out rather than setting `\"\"`: an empty value is read back as unset, so `\"\"` shows a change on every plan.",
				Optional:            true,
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the Malicious Region Rule is enabled. Set it to `false` to create the rule disabled.",
				Required:            true,
			},

			"event_severity": schema.StringAttribute{
				MarkdownDescription: "Event severity of the rule (LOW, MEDIUM, HIGH, CRITICAL)",
				Optional:            true,
			},

			"duration": schema.StringAttribute{
				MarkdownDescription: "How long the rule stays in effect. After this duration the rule stops taking effect. Upper-case ISO-8601 duration using hours, minutes and seconds only (`PTnHnMnS`, for example `PT60S`, `PT1M` or `PT1H30M`). Days such as `P1D` are not supported.",
				Optional:            true,
				Validators: []validator.String{
					validators.ValidDurationFormat(),
				},
				PlanModifiers: []planmodifier.String{
					modifiers.MatchStateIfDurationEqual(),
				},
			},
			"regions": schema.SetAttribute{
				MarkdownDescription: "Regions the rule matches, as upper-case [ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2) country codes (for example `US`, `IN`). Codes are case-sensitive. `BV`, `HM`, `UM`, `CW`, `SX` and `BQ` are not supported.",
				Required:            true,
				ElementType:         types.StringType,
			},
			"action": schema.StringAttribute{
				MarkdownDescription: "Action to take when the rule is triggered: `ALERT`, `BLOCK` or `BLOCK_ALL_EXCEPT`.",
				Required:            true,
			},
		},
	}
}
