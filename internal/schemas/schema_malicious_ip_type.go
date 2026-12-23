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

func MaliciousIPTypeResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Traceable Malicious IP Type Resource",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Identifier of the Malicious IP Type Rule",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the Malicious IP Type Rule. Must be unique across malicious IP type and email domain rules (the platform rejects a name used by either type); it is also the import ID. Changing it destroys the rule and creates a new one.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"environments": schema.SetAttribute{
				MarkdownDescription: "Environments the rule applies to, as plain strings (environment names, for example `[\"production\", \"staging\"]`). Must not be empty.",
				Required:            true,
				ElementType:         types.StringType,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description of the Malicious IP Type Rule. Leave it out rather than setting `\"\"`: an empty value is read back as unset, so `\"\"` shows a change on every plan.",
				Optional:            true,
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the Malicious IP Type Rule is enabled. Must be `true` when the rule is created; set it to `false` afterwards to disable the rule.",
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
			"ip_type": schema.SetAttribute{
				MarkdownDescription: "Types of IP address the rule matches: `ANONYMOUS_VPN`, `BOT`, `PUBLIC_PROXY`, `TOR_EXIT_NODE`, `HOSTING_PROVIDER`.",
				Required:            true,
				ElementType:         types.StringType,
			},
			"action": schema.StringAttribute{
				MarkdownDescription: "Action to take when the rule is triggered: `ALERT` or `BLOCK`.",
				Required:            true,
			},
		},
	}
}
