package models

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CustomSignatureModel struct {
	Id                     types.String         `tfsdk:"id"`
	Name                   types.String         `tfsdk:"name"`
	Environments           types.Set            `tfsdk:"environments"`
	Description            types.String         `tfsdk:"description"`
	Disabled               types.Bool           `tfsdk:"disabled"`
	Labels                 types.Set            `tfsdk:"labels"`
	CreatedBy              types.String         `tfsdk:"created_by"`
	CreatedAt              types.String         `tfsdk:"created_at"`
	BlockingExpirationTime types.String         `tfsdk:"blocking_expiration_time"`
	PayloadCriteria        PayloadCriteriaModel `tfsdk:"payload_criteria"`
	Action                 ActionModel          `tfsdk:"action"`
}

type LabelModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

// PayloadCriteriaModel is the rule's top-level clause group.
type PayloadCriteriaModel struct {
	ClauseOperator types.String `tfsdk:"clause_operator"`
	CustomSignatureClausesModel
	ClauseGroups types.Set `tfsdk:"clause_groups"`
}

// ClauseGroupModel is a nested CLAUSE_GROUP. It can not contain further groups.
type ClauseGroupModel struct {
	ClauseOperator types.String `tfsdk:"clause_operator"`
	CustomSignatureClausesModel
}

// CustomSignatureClausesModel holds one attribute per clause type. It is
// shared by the top-level payload_criteria and by each clause group.
type CustomSignatureClausesModel struct {
	RequestResponse    types.Set    `tfsdk:"request_response"`
	CustomSecRule      types.String `tfsdk:"custom_sec_rule"`
	Attributes         types.Set    `tfsdk:"attributes"`
	EventConditions    types.Set    `tfsdk:"event_conditions"`
	LhsRhsKeys         types.Set    `tfsdk:"lhs_rhs_keys"`
	RegionConditions   types.Set    `tfsdk:"region_conditions"`
	IpAddress          types.Set    `tfsdk:"ip_address"`
	IpType             types.Set    `tfsdk:"ip_type"`
	IpReputation       types.Set    `tfsdk:"ip_reputation"`
	IpConnectionType   types.Set    `tfsdk:"ip_connection_type"`
	IpOrganisation     types.Set    `tfsdk:"ip_organisation"`
	IpAsn              types.Set    `tfsdk:"ip_asn"`
	IpAbuseVelocity    types.Set    `tfsdk:"ip_abuse_velocity"`
	UserId             types.Set    `tfsdk:"user_id"`
	EmailDomain        types.Set    `tfsdk:"email_domain"`
	UserAgent          types.Set    `tfsdk:"user_agent"`
	RequestScannerType types.Set    `tfsdk:"request_scanner_type"`
	Scope              types.Set    `tfsdk:"scope"`
}

type RequestResponseModel struct {
	KeyValueTag        types.String `tfsdk:"key_value_tag"`
	MatchCategory      types.String `tfsdk:"match_category"`
	KeyMatchOperator   types.String `tfsdk:"key_match_operator"`
	MatchKey           types.String `tfsdk:"match_key"`
	ValueMatchOperator types.String `tfsdk:"value_match_operator"`
	MatchValue         types.String `tfsdk:"match_value"`
}

type AttributeConditionModel struct {
	KeyConditionOperator   types.String `tfsdk:"key_condition_operator"`
	KeyConditionValue      types.String `tfsdk:"key_condition_value"`
	ValueConditionOperator types.String `tfsdk:"value_condition_operator"`
	ValueConditionValue    types.String `tfsdk:"value_condition_value"`
}

// EventConditionModel is one EVENT_CONDITION clause.
type EventConditionModel struct {
	SystemDefinedEvents types.Set `tfsdk:"system_defined_events"`
}

type SystemDefinedEventModel struct {
	EventFamily    types.String `tfsdk:"event_family"`
	TypeIdType     types.String `tfsdk:"type_id_type"`
	EventTypeId    types.String `tfsdk:"event_type_id"`
	EventSubTypeId types.String `tfsdk:"event_sub_type_id"`
}

// LhsRhsKeysModel is one LHS_RHS_KEYS_EXPRESSION clause. Either the key_* pair
// or the attribute_* pair is set.
type LhsRhsKeysModel struct {
	MatchOperator types.String          `tfsdk:"match_operator"`
	KeyLhs        *KeyMatchExprModel    `tfsdk:"key_lhs"`
	KeyRhs        *KeyMatchExprModel    `tfsdk:"key_rhs"`
	AttributeLhs  *StringMatchCondModel `tfsdk:"attribute_lhs"`
	AttributeRhs  *StringMatchCondModel `tfsdk:"attribute_rhs"`
}

type KeyMatchExprModel struct {
	MatchCategory types.String `tfsdk:"match_category"`
	MatchKey      types.String `tfsdk:"match_key"`
	MatchOperator types.String `tfsdk:"match_operator"`
	MatchValue    types.String `tfsdk:"match_value"`
}

type StringMatchCondModel struct {
	Operator types.String `tfsdk:"operator"`
	Value    types.String `tfsdk:"value"`
}

// RegionConditionModel is one REGION_EXPRESSION clause.
type RegionConditionModel struct {
	Exclude     types.Bool `tfsdk:"exclude"`
	Identifiers types.Set  `tfsdk:"identifiers"`
}

// RegionIdentifierModel flattens the API's country/state/city nesting.
type RegionIdentifierModel struct {
	Type           types.String `tfsdk:"type"`
	CountryIsoCode types.String `tfsdk:"country_iso_code"`
	StateName      types.String `tfsdk:"state_name"`
	StateNameRegex types.String `tfsdk:"state_name_regex"`
	CityName       types.String `tfsdk:"city_name"`
	CityNameRegex  types.String `tfsdk:"city_name_regex"`
}

// IpAddressConditionModel is one IP_ADDRESS_EXPRESSION clause.
type IpAddressConditionModel struct {
	IpAddresses   types.Set    `tfsdk:"ip_addresses"`
	CidrIpRanges  types.Set    `tfsdk:"cidr_ip_ranges"`
	IpAddressType types.String `tfsdk:"ip_address_type"`
	Exclude       types.Bool   `tfsdk:"exclude"`
}

// ValuesConditionModel is used by clauses that match a list of values
// (IP_TYPE, IP_CONNECTION_TYPE, REQUEST_SCANNER_TYPE).
type ValuesConditionModel struct {
	Values  types.Set  `tfsdk:"values"`
	Exclude types.Bool `tfsdk:"exclude"`
}

// RegexesConditionModel is used by clauses that match a list of regexes
// (IP_ORGANISATION, IP_ASN).
type RegexesConditionModel struct {
	Regexes types.Set  `tfsdk:"regexes"`
	Exclude types.Bool `tfsdk:"exclude"`
}

// ValuesRegexesConditionModel is used by clauses that match values and/or
// regexes (USER_ID, EMAIL_DOMAIN, USER_AGENT).
type ValuesRegexesConditionModel struct {
	Values  types.Set  `tfsdk:"values"`
	Regexes types.Set  `tfsdk:"regexes"`
	Exclude types.Bool `tfsdk:"exclude"`
}

// MinSeverityConditionModel is used by IP_REPUTATION and IP_ABUSE_VELOCITY.
type MinSeverityConditionModel struct {
	MinSeverity types.String `tfsdk:"min_severity"`
}

// ScopeConditionModel is one SCOPE_EXPRESSION clause. Exactly one of the url,
// entity or label scopes is set.
type ScopeConditionModel struct {
	Exclude    types.Bool   `tfsdk:"exclude"`
	UrlRegexes types.Set    `tfsdk:"url_regexes"`
	EntityType types.String `tfsdk:"entity_type"`
	EntityIds  types.Set    `tfsdk:"entity_ids"`
	LabelType  types.String `tfsdk:"label_type"`
	LabelIds   types.Set    `tfsdk:"label_ids"`
}

type ActionModel struct {
	ActionType       types.String `tfsdk:"action_type"`
	Duration         types.String `tfsdk:"duration"`
	EventSeverity    types.String `tfsdk:"event_severity"`
	HeaderInjections types.Set    `tfsdk:"header_injections"`
	EvaluationPoints types.Set    `tfsdk:"evaluation_points"`
}

type HeaderInjectionModel struct {
	Key            types.String `tfsdk:"key"`
	Value          types.String `tfsdk:"value"`
	HeaderCategory types.String `tfsdk:"header_category"`
}
