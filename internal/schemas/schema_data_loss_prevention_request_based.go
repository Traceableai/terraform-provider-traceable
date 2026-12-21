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

func DataLossPreventionRequestBasedResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Traceable Data Loss Prevention Request Based Resource.\n\n" +
			"`sources.dataset_datatype_filter` is required; set exactly one of its `dataset_datatype_id.data_sets_ids` or `data_types_ids`. " +
			"All other `sources` blocks are optional.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Identifier of the DLP request based rule",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the DLP request based rule. Must be unique; it is also the import ID. Changing it destroys the rule and creates a new one.",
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
				MarkdownDescription: "Description of the DLP request based rule",
				Optional:            true,
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable or Disable the DLP request based rule",
				Required:            true,
			},
			"action": schema.SingleNestedAttribute{
				Required: true,
				Attributes: map[string]schema.Attribute{
					"action_type": schema.StringAttribute{
						MarkdownDescription: "One of `ALERT`, `BLOCK`, `ALLOW`.",
						Required:            true,
					},
					"duration": schema.StringAttribute{
						MarkdownDescription: "How long the action applies, as an upper-case ISO-8601 duration (`PTnHnMnS`, for example `PT1M`). Only allowed with `ALLOW` and `BLOCK`.",
						Optional:            true,
						Validators: []validator.String{
							validators.ValidDurationFormat(),
						},
						PlanModifiers: []planmodifier.String{
							modifiers.MatchStateIfDurationEqual(),
						},
					},
					"event_severity": schema.StringAttribute{
						MarkdownDescription: "One of `LOW`, `MEDIUM`, `HIGH`, `CRITICAL`. Only allowed with `BLOCK` and `ALERT`.",
						Optional:            true,
					},
				},
			},
			"sources": schema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]schema.Attribute{	
					"service_scope": schema.SingleNestedAttribute{
						MarkdownDescription: "Services the rule applies to.",
						Optional:            true,
						Attributes: map[string]schema.Attribute{
							"service_ids": schema.SetAttribute{
								MarkdownDescription: "List of service IDs. Use the `traceable_services` data source to look up IDs.",
								Required:            true,
								ElementType:         types.StringType,
							},
						},
					},
					"url_regex_scope": schema.SingleNestedAttribute{
						MarkdownDescription: "URLs the rule applies to.",
						Required:            true,
						Attributes: map[string]schema.Attribute{
							"url_regexes": schema.SetAttribute{
								MarkdownDescription: "List of URL regexes.",
								Required:            true,
								ElementType:         types.StringType,
							},
						},
					},
					"regions": schema.SingleNestedAttribute{
						MarkdownDescription: "Regions as a source.",
						Optional:            true,
						Attributes: map[string]schema.Attribute{
							"region_ids": schema.SetAttribute{
								MarkdownDescription: "List of upper-case ISO 3166-1 alpha-2 country codes, for example `AX`, `DZ`.",
								Required:            true,
								ElementType:         types.StringType,
							},
						},
					},
					"ip_location_type": schema.SingleNestedAttribute{
						MarkdownDescription: "IP location types as a source.",
						Optional:            true,
						Attributes: map[string]schema.Attribute{
							"ip_location_types": schema.SetAttribute{
								MarkdownDescription: "List of IP location types: `BOT`, `ANONYMOUS_VPN`, `HOSTING_PROVIDER`, `TOR_EXIT_NODE`, `PUBLIC_PROXY`, `SCANNER`.",
								Required:            true,
								ElementType:         types.StringType,
							},
						},
					},
					"ip_address": schema.SingleNestedAttribute{
						MarkdownDescription: "IP addresses as a source.",
						Optional:            true,
						Attributes: map[string]schema.Attribute{
							"ip_address_list": schema.SetAttribute{
								MarkdownDescription: "List of IP addresses.",
								Optional:            true,
								ElementType:         types.StringType,
							},
						},
					},
					"request_payload": schema.SetNestedAttribute{
						MarkdownDescription: "Request attributes as a source.",
						Optional:            true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"metadata_type": schema.StringAttribute{
									MarkdownDescription: "Metadata type to match: `QUERY_PARAMETER`, `REQUEST_HEADER`, `REQUEST_COOKIE`, `REQUEST_BODY_PARAMETER`, `REQUEST_BODY`, `HTTP_METHOD`, `USER_AGENT`, `HOST`, `REQUEST_BODY_SIZE`, `QUERY_PARAMS_COUNT`, `REQUEST_COOKIES_COUNT`, `REQUEST_HEADERS_COUNT`.",
									Required:            true,
								},
								"key_operator": schema.StringAttribute{
									MarkdownDescription: "Operator for the key match: `EQUALS`, `NOT_EQUAL`, `MATCHES_REGEX`, `NOT_MATCH_REGEX`. Set together with `key_value`.",
									Optional:            true,
								},
								"key_value": schema.StringAttribute{
									MarkdownDescription: "Key (for example the header or parameter name) to match. Set together with `key_operator`.",
									Optional:            true,
								},
								"value_operator": schema.StringAttribute{
									MarkdownDescription: "Operator for the value match: `EQUALS`, `NOT_EQUAL`, `MATCHES_REGEX`, `NOT_MATCH_REGEX`, `CONTAINS`, `NOT_CONTAIN`, `GREATER_THAN`, `LESS_THAN`. Not every operator is valid for every `metadata_type`.",
									Required:            true,
								},
								"value": schema.StringAttribute{
									MarkdownDescription: "Value to match.",
									Required:            true,
								},
							},
						},
					},
					"dataset_datatype_filter": schema.SingleNestedAttribute{
						MarkdownDescription: "Data sets or data types to detect. Required (unless the deprecated `dateset_datatype_filter` is used).",
						Optional:            true,
						Attributes:          datasetDatatypeFilterAttributes("dataset_datatype_id"),
					},
					"dateset_datatype_filter": schema.SingleNestedAttribute{
						MarkdownDescription: "**Deprecated:** misspelled; use `dataset_datatype_filter` (with `dataset_datatype_id` inside it). Setting both is an error.",
						DeprecationMessage:  "Use dataset_datatype_filter (and dataset_datatype_id inside it) instead. The misspelled dateset_datatype_filter will be removed in a future major version.",
						Optional:            true,
						Attributes:          datasetDatatypeFilterAttributes("dateset_datatype_id"),
					},
				},
			},
		},
	}
}

// datasetDatatypeFilterAttributes builds the data set / data type filter block.
// idKey is the name of the nested ID block, which differs between the current
// and the deprecated spelling.
func datasetDatatypeFilterAttributes(idKey string) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		idKey: schema.SingleNestedAttribute{
			MarkdownDescription: "IDs of the data sets and/or data types to detect. Set exactly one of `data_sets_ids` or `data_types_ids`.",
			Required:            true,
			Attributes: map[string]schema.Attribute{
				"data_sets_ids": schema.SetAttribute{
					MarkdownDescription: "IDs of data sets to match. Use the `traceable_datasets` data source to look up IDs.",
					Optional:            true,
					ElementType:         types.StringType,
				},
				"data_types_ids": schema.SetAttribute{
					MarkdownDescription: "IDs of data types to match. Use the `traceable_data_types` data source to look up IDs.",
					Optional:            true,
					ElementType:         types.StringType,
				},
			},
		},
		"data_type_matching": schema.SingleNestedAttribute{
			MarkdownDescription: "Where in the request to look for the data type, and how to match it.",
			Optional:            true,
			Attributes: map[string]schema.Attribute{
				"metadata_type": schema.StringAttribute{
					MarkdownDescription: "Where to look: `QUERY_PARAMETER`, `REQUEST_HEADER`, `REQUEST_COOKIE`, `REQUEST_BODY_PARAMETER` or `REQUEST_BODY`.",
					Required:            true,
				},
				"operator": schema.StringAttribute{
					MarkdownDescription: "`EQUALS` or `MATCHES_REGEX`. Required with `value` for every `metadata_type` except `REQUEST_BODY`, where both must be omitted.",
					Optional:            true,
				},
				"value": schema.StringAttribute{
					MarkdownDescription: "Value to match",
					Optional:            true,
				},
			},
		},
	}
}
