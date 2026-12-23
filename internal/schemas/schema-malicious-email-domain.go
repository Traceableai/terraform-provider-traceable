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

func MaliciousEmailDomainResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Traceable Malicious Email Domain Resource.\n\n" +
			"At least one condition must be set: `email_domains_list`, `email_regexes_list`, `min_email_fraud_score_level`, " +
			"or `apply_rule_to_data_leaked_email` / `apply_rule_to_disposable_email_domains` set to `true`. " +
			"Setting only the two booleans to `false` is rejected.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Identifier of the Malicious Email Domain Rule",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the Malicious Email Domain Rule. Must be unique across malicious IP type and email domain rules (the platform rejects a name used by either type); it is also the import ID. Changing it destroys the rule and creates a new one.",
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
				MarkdownDescription: "Description of the Malicious Email Domain Rule. Leave it out rather than setting `\"\"`: an empty value is read back as unset, so `\"\"` shows a change on every plan.",
				Optional:            true,
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the Malicious Email Domain Rule is enabled. Must be `true` when the rule is created; set it to `false` afterwards to disable the rule.",
				Required:            true,
			},
			"apply_rule_to_data_leaked_email": schema.BoolAttribute{
				MarkdownDescription: "Apply the rule to data leaked email",
				Optional:            true,
			},
			"apply_rule_to_disposable_email_domains": schema.BoolAttribute{
				MarkdownDescription: "Apply the rule to disposable email domains",
				Optional:            true,
			},
			"email_domains_list": schema.SetAttribute{
				MarkdownDescription: "List of email domains to match.",
				Optional:            true,
				ElementType:         types.StringType,
			},
			"email_regexes_list": schema.SetAttribute{
				MarkdownDescription: "List of regular expressions to match email addresses against.",
				Optional:            true,
				ElementType:         types.StringType,
			},
			"min_email_fraud_score_level": schema.StringAttribute{
				MarkdownDescription: "Minimum email fraud score that triggers the rule: `HIGH` or `CRITICAL`.",
				Optional:            true,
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
			"action": schema.StringAttribute{
				MarkdownDescription: "Action to take when the rule is triggered: `ALERT` or `BLOCK`.",
				Required:            true,
			},
		},
	}
}
