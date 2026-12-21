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

func CustomSignatureResourceSchema() schema.Schema {
	return schema.Schema{
		Description: "Manages a custom signature rule.\n\n" +
			"Allowed `action` fields depend on `action.action_type`:\n\n" +
			"| action_type | duration | event_severity | payload_criteria.attributes |\n" +
			"|---|---|---|---|\n" +
			"| `TESTING_DETECTION` | not allowed | not allowed | allowed |\n" +
			"| `NORMAL_DETECTION` | not allowed | required | allowed |\n" +
			"| `DETECTION_AND_BLOCKING` | optional | required | not allowed |\n" +
			"| `ALLOW` | optional | not allowed | not allowed |\n\n" +
			"These rules are checked at apply time, not during plan.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:         "Unique identifier for the custom signature",
				Computed:            true,
				MarkdownDescription: "Identifier of the Custom Signature Rule",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the custom signature. Must be unique; it is also the import ID. Changing it destroys the rule and creates a new one.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"environments": schema.SetAttribute{
				MarkdownDescription: "Environments the rule is applicable to",
				Optional:            true,
				ElementType:         types.StringType,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description of the custom signature",
				Optional:            true,
			},
			"disabled": schema.BoolAttribute{
				MarkdownDescription: "Set to `true` to disable the rule, `false` to enable it.",
				Required:            true,
			},
			"payload_criteria": schema.SingleNestedAttribute{
				Required: true,
				Attributes: map[string]schema.Attribute{
					"request_response": schema.SetNestedAttribute{
						MarkdownDescription: "Request/response conditions as payload match criteria",
						Optional:            true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"key_value_tag": schema.StringAttribute{
									MarkdownDescription: "Which multi-valued API attribute to match (HEADER/PARAMETER/COOKIE). `key_value_tag` and `key_match_operator` must be set together, or both omitted.",
									Optional:            true,
								},
								"match_category": schema.StringAttribute{
									MarkdownDescription: "Where to find api attribute (REQUEST/RESPONSE)",
									Required:            true,
								},
								"key_match_operator": schema.StringAttribute{
									MarkdownDescription: "Operator to use for key match with key_value_tag (EQUALS/NOT_EQUAL/MATCHES_REGEX/NOT_MATCH_REGEX/CONTAINS/NOT_CONTAIN/GREATER_THAN/LESS_THAN). Not every operator is valid for every metadata type. Must be set together with `key_value_tag`.",
									Optional:            true,
								},
								"match_key": schema.StringAttribute{
									MarkdownDescription: "Which single valued api attribute to include (URL/HEADER_NAME/HEADER_VALUE/PARAMETER_NAME/PARAMETER_VALUE/HTTP_METHOD/HOST/USER_AGENT/STATUS_CODE/BODY/BODY_SIZE/COOKIE_NAME/COOKIE_VALUE/QUERY_PARAMS_COUNT/HEADERS_COUNT/COOKIES_COUNT)",
									Required:            true,
								},
								"value_match_operator": schema.StringAttribute{
									MarkdownDescription: "Operator to use for value match. Accepts same operators as key_match_operator",
									Required:            true,
								},
								"match_value": schema.StringAttribute{
									MarkdownDescription: "Value to match",
									Required:            true,
								},
							},
						},
					},
					"custom_sec_rule": schema.StringAttribute{
						MarkdownDescription: "Custom security rule string",
						Optional:            true,
						PlanModifiers: []planmodifier.String{
							modifiers.SuppressDiffIfCustomSecRuleEqual(),
						},
					},
					"attributes": schema.SetNestedAttribute{
						MarkdownDescription: "Attributes conditions as payload match criteria",
						Optional:            true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"key_condition_operator": schema.StringAttribute{
									MarkdownDescription: "Operator for the key condition. Accepts the same operators as the other fields.",
									Required:            true,
								},
								"key_condition_value": schema.StringAttribute{
									MarkdownDescription: "Value for key operator match criteria",
									Required:            true,
								},
								"value_condition_operator": schema.StringAttribute{
									MarkdownDescription: "Operator for the value condition. Required whenever `value_condition_value` is set; omitting it is rejected with \"Invalid valueOperator\".",
									Optional:            true,
								},
								"value_condition_value": schema.StringAttribute{
									MarkdownDescription: "Value for the value condition. Requires `value_condition_operator`.",
									Optional:            true,
								},
							},
						},
					},
				},
			},
			"action": schema.SingleNestedAttribute{
				Required: true,
				Attributes: map[string]schema.Attribute{
					"action_type": schema.StringAttribute{
						MarkdownDescription: "One of `TESTING_DETECTION`, `NORMAL_DETECTION`, `DETECTION_AND_BLOCKING`, `ALLOW`. See the table above for which other `action` fields each allows.",
						Required:            true,
					},
					"duration": schema.StringAttribute{
						MarkdownDescription: "How long the action applies, as an ISO-8601 duration such as `PT1M` or `PT5M`. Only allowed with `DETECTION_AND_BLOCKING` and `ALLOW`.",
						Optional:            true,
						Validators: []validator.String{
							validators.ValidDurationFormat(),
						},
						PlanModifiers: []planmodifier.String{
							modifiers.MatchStateIfDurationEqual(),
						},
					},
					"event_severity": schema.StringAttribute{
						MarkdownDescription: "One of `LOW`, `MEDIUM`, `HIGH`, `CRITICAL`. Required with `NORMAL_DETECTION` and `DETECTION_AND_BLOCKING`; not allowed with `TESTING_DETECTION` and `ALLOW`.",
						Optional:            true,
					},
				},
			},
		},
	}
}
