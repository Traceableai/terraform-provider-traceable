package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/traceableai/terraform-provider-traceable/internal/modifiers"
	"github.com/traceableai/terraform-provider-traceable/internal/validators"
)

const customSignatureMatchKeys = "One of URL/HEADER_NAME/HEADER_VALUE/HEADER/PARAMETER_NAME/PARAMETER_VALUE/PARAMETER/QUERY_PARAMETER_NAME/BODY_PARAMETER_NAME/HTTP_METHOD/HOST/USER_AGENT/STATUS_CODE/BODY/BODY_SIZE/COOKIE_NAME/COOKIE_VALUE/COOKIE/QUERY_PARAMS_COUNT/HEADERS_COUNT/COOKIES_COUNT"

const customSignatureMatchOperators = "One of EQUALS/NOT_EQUAL/MATCHES_REGEX/NOT_MATCH_REGEX/CONTAINS/NOT_CONTAIN/GREATER_THAN/LESS_THAN/KEY_NOT_EXISTS"

func keyMatchExprAttribute(description string) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		MarkdownDescription: description,
		Optional:            true,
		Attributes: map[string]schema.Attribute{
			"match_category": schema.StringAttribute{
				MarkdownDescription: "REQUEST or RESPONSE.",
				Optional:            true,
			},
			"match_key": schema.StringAttribute{
				MarkdownDescription: customSignatureMatchKeys + ".",
				Required:            true,
			},
			"match_operator": schema.StringAttribute{
				MarkdownDescription: customSignatureMatchOperators + ".",
				Optional:            true,
			},
			"match_value": schema.StringAttribute{
				MarkdownDescription: "Value used with `match_operator`, e.g. the header name.",
				Optional:            true,
			},
		},
	}
}

func stringMatchCondAttribute(description string) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		MarkdownDescription: description,
		Optional:            true,
		Attributes: map[string]schema.Attribute{
			"operator": schema.StringAttribute{
				MarkdownDescription: customSignatureMatchOperators + ".",
				Required:            true,
			},
			"value": schema.StringAttribute{
				MarkdownDescription: "Value to match.",
				Required:            true,
			},
		},
	}
}

// customSignatureClauseAttributes returns one attribute per clause type. It is
// used both for payload_criteria and for each entry of clause_groups.
func customSignatureClauseAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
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
						MarkdownDescription: "Where to find api attribute (REQUEST/RESPONSE). If omitted, the server default applies.",
						Optional:            true,
					},
					"key_match_operator": schema.StringAttribute{
						MarkdownDescription: "Operator to use for key match with key_value_tag (EQUALS/NOT_EQUAL/MATCHES_REGEX/NOT_MATCH_REGEX/CONTAINS/NOT_CONTAIN/GREATER_THAN/LESS_THAN). Not every operator is valid for every metadata type. Must be set together with `key_value_tag`.",
						Optional:            true,
					},
					"match_key": schema.StringAttribute{
						MarkdownDescription: "Which api attribute to match. " + customSignatureMatchKeys + ".",
						Required:            true,
					},
					"value_match_operator": schema.StringAttribute{
						MarkdownDescription: "Operator to use for value match. " + customSignatureMatchOperators + ". `KEY_NOT_EXISTS` is only valid without `key_value_tag` and takes no `match_value`.",
						Required:            true,
					},
					"match_value": schema.StringAttribute{
						MarkdownDescription: "Value to match. Required unless `value_match_operator` is `KEY_NOT_EXISTS`, in which case it must be omitted.",
						Optional:            true,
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
		"event_conditions": schema.SetNestedAttribute{
			MarkdownDescription: "Match on system-defined events (`EVENT_CONDITION` clauses). Each entry is one clause.",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: map[string]schema.Attribute{
					"system_defined_events": schema.SetNestedAttribute{
						MarkdownDescription: "Events to match. At least one is required.",
						Required:            true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"event_family": schema.StringAttribute{
									MarkdownDescription: "Event family. Only `MODSEC` is supported.",
									Required:            true,
								},
								"type_id_type": schema.StringAttribute{
									MarkdownDescription: "`TYPE` to match by `event_type_id`, `SUB_TYPE` to match by `event_sub_type_id`.",
									Required:            true,
								},
								"event_type_id": schema.StringAttribute{
									MarkdownDescription: "Event type ID. Required when `type_id_type` is `TYPE`.",
									Optional:            true,
								},
								"event_sub_type_id": schema.StringAttribute{
									MarkdownDescription: "Event sub-type ID. Required when `type_id_type` is `SUB_TYPE`.",
									Optional:            true,
								},
							},
						},
					},
				},
			},
		},
		"lhs_rhs_keys": schema.SetNestedAttribute{
			MarkdownDescription: "Compare two request/response values with each other (`LHS_RHS_KEYS_EXPRESSION` clauses). Set either `key_lhs` + `key_rhs` or `attribute_lhs` + `attribute_rhs`.",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: map[string]schema.Attribute{
					"match_operator": schema.StringAttribute{
						MarkdownDescription: "Operator used to compare the two sides. " + customSignatureMatchOperators + ".",
						Required:            true,
					},
					"key_lhs":       keyMatchExprAttribute("Left-hand side api attribute."),
					"key_rhs":       keyMatchExprAttribute("Right-hand side api attribute."),
					"attribute_lhs": stringMatchCondAttribute("Left-hand side attribute condition."),
					"attribute_rhs": stringMatchCondAttribute("Right-hand side attribute condition."),
				},
			},
		},
		"region_conditions": schema.SetNestedAttribute{
			MarkdownDescription: "Match on the client's region (`REGION_EXPRESSION` clauses). Each entry is one clause.",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: map[string]schema.Attribute{
					"exclude": schema.BoolAttribute{
						MarkdownDescription: "Set to `true` to match requests *outside* the listed regions. Defaults to `false`.",
						Optional:            true,
						Computed:            true,
						Default:             booldefault.StaticBool(false),
					},
					"identifiers": schema.SetNestedAttribute{
						MarkdownDescription: "Regions to match. At least one is required.",
						Required:            true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"type": schema.StringAttribute{
									MarkdownDescription: "`COUNTRY`, `STATE` or `CITY`.",
									Required:            true,
								},
								"country_iso_code": schema.StringAttribute{
									MarkdownDescription: "ISO country code. Required for `COUNTRY`; optional for `STATE` and `CITY` to narrow the match.",
									Optional:            true,
								},
								"state_name": schema.StringAttribute{
									MarkdownDescription: "State name. For `STATE`, set this or `state_name_regex`. Optional for `CITY`. Not allowed for `COUNTRY`.",
									Optional:            true,
								},
								"state_name_regex": schema.StringAttribute{
									MarkdownDescription: "Regex for the state name. Same rules as `state_name`.",
									Optional:            true,
								},
								"city_name": schema.StringAttribute{
									MarkdownDescription: "City name. For `CITY`, set this or `city_name_regex`. Only allowed for `CITY`.",
									Optional:            true,
								},
								"city_name_regex": schema.StringAttribute{
									MarkdownDescription: "Regex for the city name. Same rules as `city_name`.",
									Optional:            true,
								},
							},
						},
					},
				},
			},
		},
		"ip_address": schema.SetNestedAttribute{
			MarkdownDescription: "Match on client IP (`IP_ADDRESS_EXPRESSION` clauses). Set `ip_addresses` and/or `cidr_ip_ranges`, or `ip_address_type`.",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: map[string]schema.Attribute{
					"ip_addresses":    stringSetAttribute("Individual IP addresses."),
					"cidr_ip_ranges":  stringSetAttribute("CIDR ranges, e.g. `10.0.0.0/8`."),
					"ip_address_type": schema.StringAttribute{MarkdownDescription: "`ALL_INTERNAL` or `ALL_EXTERNAL`. Not allowed with `ip_addresses`/`cidr_ip_ranges`.", Optional: true},
					"exclude":         excludeAttribute(),
				},
			},
		},
		"ip_type":              valuesClauseAttribute("Match on IP type (`IP_TYPE_EXPRESSION` clauses).", "One or more of `ANONYMOUS_VPN`, `HOSTING_PROVIDER`, `PUBLIC_PROXY`, `TOR_EXIT_NODE`, `BOT`, `SCANNER`."),
		"ip_connection_type":   valuesClauseAttribute("Match on IP connection type (`IP_CONNECTION_TYPE_EXPRESSION` clauses).", "One or more of `RESIDENTIAL`, `MOBILE`, `CORPORATE`, `DATA_CENTER`, `EDUCATION`."),
		"request_scanner_type": valuesClauseAttribute("Match on the detected scanner (`REQUEST_SCANNER_TYPE_EXPRESSION` clauses).", "Scanner type names."),
		"ip_organisation":      regexesClauseAttribute("Match on the IP's organisation (`IP_ORGANISATION_EXPRESSION` clauses)."),
		"ip_asn":               regexesClauseAttribute("Match on the IP's ASN (`IP_ASN_EXPRESSION` clauses)."),
		"user_id":              valuesRegexesClauseAttribute("Match on user ID (`USER_ID_EXPRESSION` clauses)."),
		"email_domain":         valuesRegexesClauseAttribute("Match on email domain (`EMAIL_DOMAIN_EXPRESSION` clauses)."),
		"user_agent":           valuesRegexesClauseAttribute("Match on user agent (`USER_AGENT_EXPRESSION` clauses)."),
		"ip_reputation":        minSeverityClauseAttribute("Match IPs with at least this reputation severity (`IP_REPUTATION_EXPRESSION` clauses).", "`LOW`, `MEDIUM`, `HIGH` or `CRITICAL`."),
		"ip_abuse_velocity":    minSeverityClauseAttribute("Match IPs with at least this abuse velocity (`IP_ABUSE_VELOCITY_EXPRESSION` clauses).", "`LOW`, `MEDIUM` or `HIGH`."),
		"scope": schema.SetNestedAttribute{
			MarkdownDescription: "Limit the rule to URLs, APIs/services or labels (`SCOPE_EXPRESSION` clauses). Set exactly one of `url_regexes`, `entity_type`+`entity_ids`, or `label_type`+`label_ids`.",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: map[string]schema.Attribute{
					"url_regexes": stringSetAttribute("URL regexes."),
					"entity_type": schema.StringAttribute{MarkdownDescription: "`API` or `SERVICE`.", Optional: true},
					"entity_ids":  stringSetAttribute("API or service IDs."),
					"label_type":  schema.StringAttribute{MarkdownDescription: "`API` or `SERVICE`.", Optional: true},
					"label_ids":   stringSetAttribute("Label IDs."),
					"exclude":     excludeAttribute(),
				},
			},
		},
	}
}

func clauseOperatorAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		MarkdownDescription: "`AND` (all clauses must match) or `OR` (any clause matches). Defaults to `AND`.",
		Optional:            true,
		Computed:            true,
		Default:             stringdefault.StaticString("AND"),
	}
}

func payloadCriteriaAttributes() map[string]schema.Attribute {
	attrs := customSignatureClauseAttributes()
	attrs["clause_operator"] = clauseOperatorAttribute()
	group := customSignatureClauseAttributes()
	group["clause_operator"] = clauseOperatorAttribute()
	attrs["clause_groups"] = schema.SetNestedAttribute{
		MarkdownDescription: "Nested groups of clauses (`CLAUSE_GROUP`), each with its own `clause_operator`. Use this to mix AND and OR, e.g. `A AND (B OR C)`. Groups can not be nested further.",
		Optional:            true,
		NestedObject:        schema.NestedAttributeObject{Attributes: group},
	}
	return attrs
}

func stringSetAttribute(description string) schema.SetAttribute {
	return schema.SetAttribute{MarkdownDescription: description, Optional: true, ElementType: types.StringType}
}

func excludeAttribute() schema.BoolAttribute {
	return schema.BoolAttribute{
		MarkdownDescription: "Set to `true` to match when the condition is *not* met. Defaults to `false`.",
		Optional:            true,
		Computed:            true,
		Default:             booldefault.StaticBool(false),
	}
}

func valuesClauseAttribute(description, values string) schema.SetNestedAttribute {
	return schema.SetNestedAttribute{
		MarkdownDescription: description,
		Optional:            true,
		NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"values":  schema.SetAttribute{MarkdownDescription: values, Required: true, ElementType: types.StringType},
			"exclude": excludeAttribute(),
		}},
	}
}

func regexesClauseAttribute(description string) schema.SetNestedAttribute {
	return schema.SetNestedAttribute{
		MarkdownDescription: description,
		Optional:            true,
		NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"regexes": schema.SetAttribute{MarkdownDescription: "Regexes to match.", Required: true, ElementType: types.StringType},
			"exclude": excludeAttribute(),
		}},
	}
}

func valuesRegexesClauseAttribute(description string) schema.SetNestedAttribute {
	return schema.SetNestedAttribute{
		MarkdownDescription: description + " Set `values` and/or `regexes`.",
		Optional:            true,
		NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"values":  stringSetAttribute("Exact values."),
			"regexes": stringSetAttribute("Regexes."),
			"exclude": excludeAttribute(),
		}},
	}
}

func minSeverityClauseAttribute(description, values string) schema.SetNestedAttribute {
	return schema.SetNestedAttribute{
		MarkdownDescription: description,
		Optional:            true,
		NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"min_severity": schema.StringAttribute{MarkdownDescription: values, Required: true},
		}},
	}
}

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
			"labels": schema.SetNestedAttribute{
				MarkdownDescription: "Key/value labels attached to the rule.",
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"key":   schema.StringAttribute{MarkdownDescription: "Label key.", Required: true},
						"value": schema.StringAttribute{MarkdownDescription: "Label value.", Required: true},
					},
				},
			},
			"blocking_expiration_time": schema.StringAttribute{
				MarkdownDescription: "When blocking stops, as computed by the server from `action.duration`. Read-only.",
				Computed:            true,
			},
			"created_by": schema.StringAttribute{
				MarkdownDescription: "User who created the rule. Read-only.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "When the rule was created. Read-only.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"payload_criteria": schema.SingleNestedAttribute{
				MarkdownDescription: "Conditions the request must match. Each attribute below adds one or more clauses; `clause_operator` decides whether all of them (`AND`) or any of them (`OR`) must match.",
				Required:            true,
				Attributes:          payloadCriteriaAttributes(),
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
					"header_injections": schema.SetNestedAttribute{
						MarkdownDescription: "Headers the agent injects into matching requests or responses.",
						Optional:            true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"key":             schema.StringAttribute{MarkdownDescription: "Header name.", Required: true},
								"value":           schema.StringAttribute{MarkdownDescription: "Header value.", Required: true},
								"header_category": schema.StringAttribute{MarkdownDescription: "`REQUEST` or `RESPONSE`.", Required: true},
							},
						},
					},
					"evaluation_points": schema.SetAttribute{
						MarkdownDescription: "Where the rule is evaluated: any of `EDGE`, `INLINE_TRACING_AGENT`, `PLATFORM`. If omitted, the server default is used and stored.",
						Optional:            true,
						Computed:            true,
						ElementType:         types.StringType,
						PlanModifiers: []planmodifier.Set{
							setplanmodifier.UseStateForUnknown(),
						},
					},
				},
			},
		},
	}
}
