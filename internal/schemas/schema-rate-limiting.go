package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/traceableai/terraform-provider-traceable/internal/modifiers"
	"github.com/traceableai/terraform-provider-traceable/internal/validators"
)

// RuleSchemaLabels holds the per-resource wording for resources that share
// the rate limiting schema (rate limiting, enumeration, DLP user based).
type RuleSchemaLabels struct {
	ResourceDescription string // e.g. "Traceable Enumeration Resource"
	RuleName            string // e.g. "Enumeration Rule"
	ThresholdTypes      string // description of threshold_config_type for this resource
	NoDataSources       bool   // drop the DLP-only sources.data_set / sources.data_type
	NoHeaderInjections  bool   // drop action.header_injections (not offered by the rate limiting / DLP UIs)
	MinSensitivity      bool   // add sources.min_sensitivity (enumeration, DLP user based)
	DataSourceRequired  bool   // Data Sets / Data Types is required (DLP user based)
}

var (
	RateLimitingLabels = RuleSchemaLabels{
		ResourceDescription: "Traceable Rate Limiting Resource",
		RuleName:            "Rate Limiting Rule",
		NoDataSources:       true,
		NoHeaderInjections:  true,
		ThresholdTypes:      "Threshold config type: `ROLLING_WINDOW` (uses the `rolling_window_*` fields) or `DYNAMIC` (uses the `dynamic_*` fields). `VALUE_BASED` is not supported for rate limiting.",
	}
	EnumerationLabels = RuleSchemaLabels{
		ResourceDescription: "Traceable Enumeration Resource",
		RuleName:            "Enumeration Rule",
		MinSensitivity:      true,
		ThresholdTypes:      "Threshold config type. Enumeration supports only `VALUE_BASED` (uses `value_type`, `unique_values_allowed`, `sensitive_params_evaluation_type` and `duration`); the `rolling_window_*` and `dynamic_*` fields do not apply.",
	}
	DlpUserBasedLabels = RuleSchemaLabels{
		ResourceDescription: "Traceable DLP User Based",
		RuleName:            "DLP User Based Rule",
		NoHeaderInjections:  true,
		MinSensitivity:      true,
		DataSourceRequired:  true,
		ThresholdTypes:      "Threshold config type: `ROLLING_WINDOW`, `VALUE_BASED` or `DYNAMIC`.",
	}
)

const (
	requestResponseMetadataTypes = "Allowed values: `URL`, `HOST`, `HTTP_METHOD`, `USER_AGENT`, `QUERY_PARAMETER`, `STATUS_CODE`, `REQUEST_BODY`, `RESPONSE_BODY`, `REQUEST_HEADER`, `RESPONSE_HEADER`, `REQUEST_COOKIE`, `RESPONSE_COOKIE`, `REQUEST_BODY_PARAMETER`, `RESPONSE_BODY_PARAMETER`, `TAG`, `REQUEST_BODY_SIZE`, `RESPONSE_BODY_SIZE`, `QUERY_PARAMS_COUNT`, `REQUEST_HEADERS_COUNT`, `RESPONSE_HEADERS_COUNT`, `REQUEST_COOKIES_COUNT`, `RESPONSE_COOKIES_COUNT`."
	requestResponseOperatorsUI   = "`EQUALS` (Matches exactly), `NOT_EQUAL` (Does not match exactly), `MATCHES_REGEX` (Matches pattern), `NOT_MATCH_REGEX` (Does not match pattern), `CONTAINS`, `NOT_CONTAIN`."
)

func RateLimitingResourceSchema() schema.Schema {
	return RuleResourceSchema(RateLimitingLabels)
}

func RuleResourceSchema(l RuleSchemaLabels) schema.Schema {
	s := ruleResourceSchema(l)
	if l.NoDataSources {
		sources := s.Attributes["sources"].(schema.SingleNestedAttribute)
		delete(sources.Attributes, "data_set")
		delete(sources.Attributes, "data_type")
	}
	if l.NoHeaderInjections {
		action := s.Attributes["action"].(schema.SingleNestedAttribute)
		delete(action.Attributes, "header_injections")
	}
	if l.MinSensitivity {
		sources := s.Attributes["sources"].(schema.SingleNestedAttribute)
		sources.Attributes["min_sensitivity"] = minSensitivityAttribute
		sources.MarkdownDescription = "Rule conditions. UI **Source**, **Payload** and **Target Scope**. The UI's **Data Sets / Data Types** section is `data_set`, `data_type` or `min_sensitivity`; it is optional."
		if l.DataSourceRequired {
			sources.MarkdownDescription = "Rule conditions. UI **Source**, **Payload** and **Target Scope**. The UI's required **Data Sets / Data Types** section needs at least one of `data_set`, `data_type` or `min_sensitivity`."
		}
		s.Attributes["sources"] = sources
	}
	return s
}

// minSensitivityAttribute is UI Data Sets / Data Types > Minimum Sensitivity.
var minSensitivityAttribute = schema.SingleNestedAttribute{
	MarkdownDescription: "UI **Data Sets / Data Types** > **Minimum Sensitivity**: match any data type at or above this sensitivity level.",
	Optional:            true,
	Attributes: map[string]schema.Attribute{
		"data_location": schema.StringAttribute{
			MarkdownDescription: "UI **Data Location**: `REQUEST` (Request) or `RESPONSE` (Response). Omit for Request & Response.",
			Optional:            true,
		},
		"level": schema.StringAttribute{
			MarkdownDescription: "Minimum sensitivity level: `LOW`, `MEDIUM`, `HIGH` or `CRITICAL`.",
			Required:            true,
		},
	},
}

func ruleResourceSchema(l RuleSchemaLabels) schema.Schema {
	return schema.Schema{
		MarkdownDescription: l.ResourceDescription,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Identifier of the " + l.RuleName,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the " + l.RuleName + ". Must be unique; it is also the import ID. Changing it destroys the rule and creates a new one.",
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
				MarkdownDescription: "Description of the " + l.RuleName,
				Optional:            true,
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable the " + l.RuleName,
				Required:            true,
			},
			"threshold_configs": schema.SetNestedAttribute{
				MarkdownDescription: "Threshold configs for the rule. At least one threshold config must be set.",
				Required:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"api_aggregate_type": schema.StringAttribute{
							MarkdownDescription: "UI **Compute Condition**, endpoint side: `PER_ENDPOINT` (Per Selected Endpoints) or `ACROSS_ENDPOINTS` (Across all selected endpoints). The old spelling `ACROSS_ENDPOINT` is still accepted but deprecated.",
							Optional:            true,
						},
						"user_aggregate_type": schema.StringAttribute{
							MarkdownDescription: "UI **Compute Condition**, user side: `PER_USER` (Per User) or `ACROSS_USERS` (By total requests across all users). `ACROSS_USERS` cannot be combined with `action_type = \"BLOCK\"` (the UI disables Block for it). The old spelling `ACROSS_USER` is still accepted but deprecated.",
							Optional:            true,
						},
						"rolling_window_count_allowed": schema.Int64Attribute{
							MarkdownDescription: "Rolling window count allowed",
							Optional:            true,
						},
						"rolling_window_duration": schema.StringAttribute{
							MarkdownDescription: "Rolling window duration. Upper-case ISO-8601 duration using hours, minutes and seconds only (`PTnHnMnS`, for example `PT60S` or `PT1M`); days are not supported.",
							Optional:            true,
							Validators: []validator.String{
								validators.ValidDurationFormat(),
							},
							PlanModifiers: []planmodifier.String{
								modifiers.MatchStateIfDurationEqual(),
							},
						},
						"threshold_config_type": schema.StringAttribute{
							MarkdownDescription: l.ThresholdTypes,
							Required:            true,
						},
						"dynamic_mean_calculation_duration": schema.StringAttribute{
							MarkdownDescription: "Dynamic mean calculation duration. Upper-case ISO-8601 duration using hours, minutes and seconds only (`PTnHnMnS`, for example `PT60S` or `PT1M`); days are not supported.",
							Optional:            true,
							Validators: []validator.String{
								validators.ValidDurationFormat(),
							},
							PlanModifiers: []planmodifier.String{
								modifiers.MatchStateIfDurationEqual(),
							},
						},
						"dynamic_duration": schema.StringAttribute{
							MarkdownDescription: "Dynamic duration. Upper-case ISO-8601 duration using hours, minutes and seconds only (`PTnHnMnS`, for example `PT60S` or `PT1M`); days are not supported.",
							Optional:            true,
							Validators: []validator.String{
								validators.ValidDurationFormat(),
							},
							PlanModifiers: []planmodifier.String{
								modifiers.MatchStateIfDurationEqual(),
							},
						},
						"dynamic_percentage_exceeding_mean_allowed": schema.Int64Attribute{
							MarkdownDescription: "Percentage above the mean that is allowed before the rule triggers. Required when `threshold_config_type` is `DYNAMIC`.",
							Optional:            true,
						},
						"dynamic_percentage_exceding_mean_allowed": schema.Int64Attribute{
							MarkdownDescription: "**Deprecated:** misspelled; use `dynamic_percentage_exceeding_mean_allowed`. Setting both is an error.",
							DeprecationMessage:  "Use dynamic_percentage_exceeding_mean_allowed instead. The misspelled dynamic_percentage_exceding_mean_allowed will be removed in a future major version.",
							Optional:            true,
						},
						"value_type": schema.StringAttribute{
							MarkdownDescription: "Value type (REQUEST_BODY/SENSITIVE_PARAMS/PATH_PARAMS)",
							Optional:            true,
						},
						"unique_values_allowed": schema.Int64Attribute{
							MarkdownDescription: "Unique values allowed",
							Optional:            true,
						},
						"sensitive_params_evaluation_type": schema.StringAttribute{
							MarkdownDescription: "Sensitive params evaluation type (ALL/SELECTED_DATA_TYPES)",
							Optional:            true,
						},
						"duration": schema.StringAttribute{
							MarkdownDescription: "Duration for the rule. Upper-case ISO-8601 duration using hours, minutes and seconds only (`PTnHnMnS`, for example `PT60S` or `PT1M`); days are not supported.",
							Optional:            true,
							Validators: []validator.String{
								validators.ValidDurationFormat(),
							},
							PlanModifiers: []planmodifier.String{
								modifiers.MatchStateIfDurationEqual(),
							},
						},
					},
				},
			},
			"action": schema.SingleNestedAttribute{
				Required: true,
				Attributes: map[string]schema.Attribute{
					"action_type": schema.StringAttribute{
						MarkdownDescription: "One of `ALERT`, `BLOCK`, `MARK_FOR_TESTING` (with underscores). " +
							"`ALERT`: `event_severity` required, `duration` not allowed. `BLOCK`: `event_severity` required, `duration` optional. " +
							"`MARK_FOR_TESTING`: `event_severity` required. " +
							"`ALLOW` (`duration` required, `event_severity` not allowed) is not supported by every rule type.",
						Required:            true,
					},
					"duration": schema.StringAttribute{
						MarkdownDescription: "Duration for the action. Upper-case ISO-8601 duration using hours, minutes and seconds only (`PTnHnMnS`, for example `PT60S` or `PT1M`); days are not supported.",
						Optional:            true,
						Validators: []validator.String{
							validators.ValidDurationFormat(),
						},
						PlanModifiers: []planmodifier.String{
							modifiers.MatchStateIfDurationEqual(),
						},
					},
					"event_severity": schema.StringAttribute{
						MarkdownDescription: "One of `LOW`, `MEDIUM`, `HIGH`, `CRITICAL`.",
						Optional:            true,
					},
					"header_injections": schema.SetNestedAttribute{
						MarkdownDescription: "Header fields to be injected",
						Optional:            true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"key": schema.StringAttribute{
									MarkdownDescription: "The header field name to inject (e.g., 'X-Custom-Header')",
									Optional:            true, // Make key optional
								},
								"value": schema.StringAttribute{
									MarkdownDescription: "The value to set for the header field",
									Optional:            true,
								},
							},
						},
					},
				},
			},
			"sources": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{

					"scanner": schema.SingleNestedAttribute{
						MarkdownDescription: "Scanner types as a source.",
						Optional:            true,
						Attributes: map[string]schema.Attribute{
							"scanner_types_list": schema.SetAttribute{
								MarkdownDescription: "List of scanner types: `Traceable AST`, `Qualys`, `Rapid7 InsightAppSec`, `Invicti`, `Tenable`.",
								Required:            true,
								ElementType:         types.StringType,
							},
							"exclude": schema.BoolAttribute{
								MarkdownDescription: "Set to `true` to exclude the given scanner types.",
								Required:            true,
							},
						},
					},
					"ip_asn": schema.SingleNestedAttribute{
						Optional: true,
						Attributes: map[string]schema.Attribute{
							"ip_asn_regexes": schema.SetAttribute{
								MarkdownDescription: "List of IP ASN regexes.",
								Required:            true,
								ElementType:         types.StringType,
							},
							"exclude": schema.BoolAttribute{
								MarkdownDescription: "Set it to true to exclude given IP ASN",
								Required:            true,
							},
						},
					},
					"ip_connection_type": schema.SingleNestedAttribute{
						MarkdownDescription: "IP connection types as a source.",
						Optional:            true,
						Attributes: map[string]schema.Attribute{
							"ip_connection_type_list": schema.SetAttribute{
								MarkdownDescription: "List of IP connection types: `RESIDENTIAL`, `MOBILE`, `CORPORATE`, `DATA_CENTER`, `EDUCATION`.",
								Required:            true,
								ElementType:         types.StringType,
							},
							"exclude": schema.BoolAttribute{
								MarkdownDescription: "Set it to true to exclude given IP connection",
								Required:            true,
							},
						},
					},
					"user_id": schema.SingleNestedAttribute{
						MarkdownDescription: "User id as source",
						Optional:            true,
						Attributes: map[string]schema.Attribute{
							"user_id_regexes": schema.SetAttribute{
								MarkdownDescription: "List of user ID regexes.",
								Optional:            true,
								ElementType:         types.StringType,
							},
							"user_ids": schema.SetAttribute{
								MarkdownDescription: "List of user ids",
								Optional:            true,
								ElementType:         types.StringType,
							},
							"exclude": schema.BoolAttribute{
								MarkdownDescription: "Set it to true to exclude given user id",
								Required:            true,
							},
						},
					},
					"endpoint_labels": schema.SetAttribute{
						MarkdownDescription: "Endpoint label IDs to apply the rule to. Use the `traceable_endpoint_labels` data source to look up IDs. Cannot be combined with `endpoints`.",
						Optional:            true,
						ElementType:         types.StringType,
					},
					"endpoints": schema.SetAttribute{
						MarkdownDescription: "List of endpoint IDs. Use the `traceable_endpoints` data source to look up IDs. Cannot be combined with `endpoint_labels`.",
						Optional:            true,
						ElementType:         types.StringType,
					},

					"ip_reputation": schema.StringAttribute{
						MarkdownDescription: "Ip reputation source (LOW/MEDIUM/HIGH/CRITICAL)",
						Optional:            true,
					},
					"ip_location_type": schema.SingleNestedAttribute{
						MarkdownDescription: "Ip location type as source",
						Optional:            true,
						Attributes: map[string]schema.Attribute{
							"ip_location_types": schema.SetAttribute{
								MarkdownDescription: "List of IP location types: `BOT`, `ANONYMOUS_VPN`, `HOSTING_PROVIDER`, `TOR_EXIT_NODE`, `PUBLIC_PROXY`, `SCANNER`.",
								Required:            true,
								ElementType:         types.StringType,
							},
							"exclude": schema.BoolAttribute{
								MarkdownDescription: "Set it to true to exclude given ip location types",
								Required:            true,
							},
						},
					},
					"ip_abuse_velocity": schema.StringAttribute{
						MarkdownDescription: "Ip abuse velocity as source (LOW/MEDIUM/HIGH)",
						Optional:            true,
					},
					"ip_address": schema.SingleNestedAttribute{
						MarkdownDescription: "IP addresses as a source. Set either `ip_address_list` (with `exclude`) or `ip_address_type` (without `exclude`), not both.",
						Optional:            true,
						Attributes: map[string]schema.Attribute{
							"ip_address_list": schema.SetAttribute{
								MarkdownDescription: "List of IP addresses. Requires `exclude`.",
								Optional:            true,
								ElementType:         types.StringType,
							},
							"exclude": schema.BoolAttribute{
								MarkdownDescription: "Set to `true` to exclude the given IP addresses. Required with `ip_address_list`. Must be omitted (not set to `false`) when `ip_address_type` is used.",
								Optional:            true,
							},
							"ip_address_type": schema.StringAttribute{
								MarkdownDescription: "`ALL_EXTERNAL` or `ALL_INTERNAL`. Cannot be combined with `ip_address_list` or `exclude`.",
								Optional:            true,
							},
						},
					},
					"email_domain": schema.SingleNestedAttribute{
						MarkdownDescription: "Email domains as a source.",
						Optional:            true,
						Attributes: map[string]schema.Attribute{
							"email_domain_regexes": schema.SetAttribute{
								MarkdownDescription: "List of email domain regexes.",
								Required:            true,
								ElementType:         types.StringType,
							},
							"exclude": schema.BoolAttribute{
								MarkdownDescription: "Set it to true to exclude given email domains regexes",
								Required:            true,
							},
						},
					},
					"user_agents": schema.SingleNestedAttribute{
						MarkdownDescription: "User agents as a source.",
						Optional:            true,
						Attributes: map[string]schema.Attribute{
							"user_agents_list": schema.SetAttribute{
								MarkdownDescription: "List of user agents.",
								Required:            true,
								ElementType:         types.StringType,
							},
							"exclude": schema.BoolAttribute{
								MarkdownDescription: "Set it to true to exclude given user agents",
								Required:            true,
							},
						},
					},
					"regions": schema.SingleNestedAttribute{
						MarkdownDescription: "Regions as a source.",
						Optional:            true,
						Attributes: map[string]schema.Attribute{
							"regions_ids": schema.SetAttribute{
								MarkdownDescription: "List of upper-case ISO 3166-1 alpha-2 country codes, for example `AX`, `DZ`.",
								Required:            true,
								ElementType:         types.StringType,
							},
							"exclude": schema.BoolAttribute{
								MarkdownDescription: "Set it to true to exclude given regions",
								Required:            true,
							},
						},
					},
					"ip_organisation": schema.SingleNestedAttribute{
						MarkdownDescription: "IP organisations as a source.",
						Optional:            true,
						Attributes: map[string]schema.Attribute{
							"ip_organisation_regexes": schema.SetAttribute{
								MarkdownDescription: "List of IP organisation regexes.",
								Required:            true,
								ElementType:         types.StringType,
							},
							"exclude": schema.BoolAttribute{
								MarkdownDescription: "Set it to true to exclude given ip organisation",
								Required:            true,
							},
						},
					},
					"request_response": schema.SetNestedAttribute{
						MarkdownDescription: "Request/response/attribute conditions (the **Payload** section in the UI). " +
							"Each entry is one *Request/Response/Attribute* box. Without `dynamic_match` it is a static condition: the key and value are compared with fixed strings. " +
							"With `dynamic_match` (the UI **Dynamic** toggle) the value at `metadata_type`/`key_value` is compared with the value at `dynamic_match.metadata_type`/`dynamic_match.key_value`.",
						Optional: true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"metadata_type": schema.StringAttribute{
									MarkdownDescription: "UI **Category** + **Field**, for example Request + Cookie = `REQUEST_COOKIE`, Response + Body Parameter = `RESPONSE_BODY_PARAMETER`, Attribute = `TAG`. " + requestResponseMetadataTypes + " When `dynamic_match` is set this is the first (left-hand) key.",
									Required:            true,
								},
								"key_operator": schema.StringAttribute{
									MarkdownDescription: "UI **Key operator**. " + requestResponseOperatorsUI + " `GREATER_THAN` and `LESS_THAN` are not valid key operators. Set together with `key_value`, and only for metadata types that have a name, such as headers, cookies, parameters and tags.",
									Optional:            true,
								},
								"key_value": schema.StringAttribute{
									MarkdownDescription: "Key (for example the header, cookie, parameter or attribute name) to match. Set together with `key_operator`.",
									Optional:            true,
								},
								"value_operator": schema.StringAttribute{
									MarkdownDescription: "UI **Value operator**. " + requestResponseOperatorsUI + " `GREATER_THAN` and `LESS_THAN` are also allowed. Static conditions only: must not be set with `dynamic_match`.",
									Optional:            true,
								},
								"value": schema.StringAttribute{
									MarkdownDescription: "Value to match. Static conditions only: must not be set with `dynamic_match`.",
									Optional:            true,
								},
								"dynamic_match": schema.SingleNestedAttribute{
									MarkdownDescription: "Turns the condition into a **Dynamic** one (the UI toggle): instead of a fixed value, the value of the parent key is compared with the value of a second key. Leave unset for a static condition.",
									Optional:            true,
									Attributes: map[string]schema.Attribute{
										"match_operator": schema.StringAttribute{
											MarkdownDescription: "The operator between the two keys (the dropdown between the two boxes in the UI). " + requestResponseOperatorsUI,
											Required:            true,
										},
										"metadata_type": schema.StringAttribute{
											MarkdownDescription: "UI **Category** + **Field** of the second (right-hand) key. Same values as the parent `metadata_type`.",
											Required:            true,
										},
										"key_operator": schema.StringAttribute{
											MarkdownDescription: "UI **Key operator** of the second key. Set together with `key_value`.",
											Optional:            true,
										},
										"key_value": schema.StringAttribute{
											MarkdownDescription: "Name of the second key. Set together with `key_operator`.",
											Optional:            true,
										},
									},
								},
							},
						},
					},
					"data_set": schema.SetNestedAttribute{
						MarkdownDescription: "UI **Data Sets / Data Types** > **Datasets**. Required (at least one of `data_set`, `data_type`, `min_sensitivity`) for DLP user-based rules; optional for enumeration.",
						Optional:            true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"data_location": schema.StringAttribute{
									MarkdownDescription: "UI **Data Location**: `REQUEST` (Request) or `RESPONSE` (Response). Omit for Request & Response.",
									Optional:            true,
								},
								"data_sets_ids": schema.SetAttribute{
									MarkdownDescription: "IDs of the data sets to match. Use the `traceable_datasets` data source to look up IDs.",
									Optional:            true,
									ElementType:         types.StringType,
								},
							},
						},
					},
					"data_type": schema.SetNestedAttribute{
						MarkdownDescription: "UI **Data Sets / Data Types** > **Datatypes**. Required (at least one of `data_set`, `data_type`, `min_sensitivity`) for DLP user-based rules; optional for enumeration.",
						Optional:            true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"data_location": schema.StringAttribute{
									MarkdownDescription: "UI **Data Location**: `REQUEST` (Request) or `RESPONSE` (Response). Omit for Request & Response.",
									Optional:            true,
								},
								"data_types_ids": schema.SetAttribute{
									MarkdownDescription: "IDs of the data types to match. Use the `traceable_data_types` data source to look up IDs.",
									Optional:            true,
									ElementType:         types.StringType,
								},
							},
						},
					},
				},
			},
		},
	}
}
