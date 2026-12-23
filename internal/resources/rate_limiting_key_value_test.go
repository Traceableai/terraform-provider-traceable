package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/traceableai/terraform-provider-traceable/internal/generated"
	"github.com/traceableai/terraform-provider-traceable/internal/models"
	"github.com/traceableai/terraform-provider-traceable/internal/schemas"
)

func str(s string) types.String { return types.StringValue(s) }

// Same values as a rule built in the UI with the Dynamic toggle on:
// Attribute "sdfsd" (Matches exactly) Does not match exactly Request Cookie "sfdsc" (Matches exactly).
func dynamicCondition() models.RateLimitingRequestResponseCondition {
	return models.RateLimitingRequestResponseCondition{
		MetadataType: str("TAG"), KeyOperator: str("EQUALS"), KeyValue: str("sdfsd"),
		ValueOperator: types.StringNull(), Value: types.StringNull(),
		DynamicMatch: &models.RateLimitingDynamicMatch{
			MatchOperator: str("NOT_EQUAL"), MetadataType: str("REQUEST_COOKIE"),
			KeyOperator: str("EQUALS"), KeyValue: str("sfdsc"),
		},
	}
}

func TestKeyValueConditionDynamic(t *testing.T) {
	kv, err := convertToRateLimitingKeyValueCondition(dynamicCondition())
	if err != nil {
		t.Fatal(err)
	}
	if kv.KeyValueType == nil || *kv.KeyValueType != generated.RateLimitingRuleKeyValueConditionTypeLhsRhsKeys {
		t.Fatalf("keyValueType not LHS_RHS_KEYS: %+v", kv)
	}
	if kv.MetadataType != nil || kv.KeyCondition != nil || kv.ValueCondition != nil {
		t.Errorf("static fields must be empty for a dynamic condition: %+v", kv)
	}
	lr := kv.LhsRhsCondition
	if lr.LhsMetadataType != "TAG" || lr.LhsKeyCondition.Value != "sdfsd" || lr.LhsKeyCondition.Operator != "EQUALS" ||
		lr.LhsRhsMatchOperator != "NOT_EQUAL" ||
		lr.RhsMetadataType != "REQUEST_COOKIE" || lr.RhsKeyCondition.Value != "sfdsc" || lr.RhsKeyCondition.Operator != "EQUALS" {
		t.Errorf("unexpected lhsRhsCondition: %+v", lr)
	}
}

func TestKeyValueConditionStatic(t *testing.T) {
	kv, err := convertToRateLimitingKeyValueCondition(models.RateLimitingRequestResponseCondition{
		MetadataType: str("RESPONSE_BODY_PARAMETER"), KeyOperator: str("MATCHES_REGEX"), KeyValue: str("ade"),
		ValueOperator: str("NOT_MATCH_REGEX"), Value: str("afef"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if kv.KeyValueType != nil || kv.LhsRhsCondition != nil {
		t.Errorf("static condition must not set keyValueType or lhsRhsCondition: %+v", kv)
	}
	if *kv.MetadataType != "RESPONSE_BODY_PARAMETER" || kv.KeyCondition.Value != "ade" || kv.ValueCondition.Operator != "NOT_MATCH_REGEX" {
		t.Errorf("unexpected static condition: %+v", kv)
	}
}

func TestKeyValueConditionInvalid(t *testing.T) {
	withValue := dynamicCondition()
	withValue.ValueOperator, withValue.Value = str("EQUALS"), str("x")

	halfKey := dynamicCondition()
	halfKey.DynamicMatch.KeyValue = types.StringNull()

	badOp := dynamicCondition()
	badOp.DynamicMatch.MatchOperator = str("MATCHES_EXACTLY")

	bodyVsBody := models.RateLimitingRequestResponseCondition{
		MetadataType: str("REQUEST_BODY"), KeyOperator: types.StringNull(), KeyValue: types.StringNull(),
		ValueOperator: types.StringNull(), Value: types.StringNull(),
		DynamicMatch: &models.RateLimitingDynamicMatch{
			MatchOperator: str("EQUALS"), MetadataType: str("REQUEST_BODY"),
			KeyOperator: types.StringNull(), KeyValue: types.StringNull(),
		},
	}
	sameKey := dynamicCondition()
	sameKey.DynamicMatch.MetadataType, sameKey.DynamicMatch.KeyValue = str("TAG"), str("sdfsd")

	for name, c := range map[string]models.RateLimitingRequestResponseCondition{
		"value with dynamic_match":   withValue,
		"key_operator without value": halfKey,
		"unknown match_operator":     badOp,
		"request body vs itself":     bodyVsBody,
		"same type and key":          sameKey,
	} {
		if _, err := convertToRateLimitingKeyValueCondition(c); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

// Reading back what the API returns must give the same model, so plan shows no diff.
func TestKeyValueConditionRoundTrip(t *testing.T) {
	type out = generated.LeafConditionFieldsKeyValueConditionRateLimitingRuleKeyValueCondition
	type lr = generated.LeafConditionFieldsKeyValueConditionRateLimitingRuleKeyValueConditionLhsRhsConditionRateLimitingRuleLhsRhsKeysCondition
	kt := generated.RateLimitingRuleKeyValueConditionTypeLhsRhsKeys
	api := &out{
		KeyValueType: &kt,
		LhsRhsCondition: &lr{
			LhsMetadataType:     "TAG",
			LhsKeyCondition:     &generated.LeafConditionFieldsKeyValueConditionRateLimitingRuleKeyValueConditionLhsRhsConditionRateLimitingRuleLhsRhsKeysConditionLhsKeyConditionRateLimitingRuleStringCondition{Operator: "EQUALS", Value: "sdfsd"},
			LhsRhsMatchOperator: "NOT_EQUAL",
			RhsMetadataType:     "REQUEST_COOKIE",
			RhsKeyCondition:     &generated.LeafConditionFieldsKeyValueConditionRateLimitingRuleKeyValueConditionLhsRhsConditionRateLimitingRuleLhsRhsKeysConditionRhsKeyConditionRateLimitingRuleStringCondition{Operator: "EQUALS", Value: "sfdsc"},
		},
	}
	got := convertKeyValueConditionToModel(api)
	want := dynamicCondition()
	if !got.MetadataType.Equal(want.MetadataType) || !got.KeyValue.Equal(want.KeyValue) || !got.Value.IsNull() || got.DynamicMatch == nil ||
		*got.DynamicMatch != *want.DynamicMatch {
		t.Errorf("round trip mismatch:\n got %+v %+v\nwant %+v %+v", got, got.DynamicMatch, want, want.DynamicMatch)
	}

	// The model must fit the set element type used by Read.
	if _, diags := types.SetValueFrom(context.Background(), rateLimitingRequestResponseObjectType, []models.RateLimitingRequestResponseCondition{got}); diags.HasError() {
		t.Fatalf("model does not match rateLimitingRequestResponseObjectType: %v", diags)
	}
}

func TestRequestResponseObjectTypeMatchesSchema(t *testing.T) {
	sources := schemas.RateLimitingResourceSchema().Attributes["sources"].(schema.SingleNestedAttribute)
	rr := sources.Attributes["request_response"].(schema.SetNestedAttribute)
	if got := rr.NestedObject.Type(); !got.Equal(rateLimitingRequestResponseObjectType) {
		t.Errorf("rateLimitingRequestResponseObjectType out of sync with schema:\n schema %s\n   code %s", got, rateLimitingRequestResponseObjectType)
	}
}

func TestAggregateTypeSpellings(t *testing.T) {
	for _, k := range []string{"ACROSS_ENDPOINTS", "ACROSS_ENDPOINT"} {
		if RateLimitingApiAggregateMap[k] != generated.RateLimitingRuleApiAggregateTypeAcrossEndpoints {
			t.Errorf("%s not mapped to ACROSS_ENDPOINTS", k)
		}
	}
	for _, k := range []string{"ACROSS_USERS", "ACROSS_USER"} {
		if RateLimitingUserAggregateMap[k] != generated.RateLimitingRuleUserAggregateTypeAcrossUsers {
			t.Errorf("%s not mapped to ACROSS_USERS", k)
		}
	}
}

func thresholdSet(t *testing.T, api, user string) types.Set {
	t.Helper()

	elemType := schemas.RateLimitingResourceSchema().Attributes["threshold_configs"].(schema.SetNestedAttribute).NestedObject.Type()
	cfg := models.RateLimitingThresholdConfig{
		ApiAggregateType: str(api), UserAggregateType: str(user), ThresholdConfigType: str("ROLLING_WINDOW"),
		RollingWindowCountAllowed: types.Int64Value(10), RollingWindowDuration: str("PT60S"),
		DynamicMeanCalculationDuration: types.StringNull(), DynamicDuration: types.StringNull(),
		DynamicPercentageExcedingMeanAllowed: types.Int64Null(), DynamicPercentageExceedingMeanAllowed: types.Int64Null(),
		ValueType: types.StringNull(), UniqueValuesAllowed: types.Int64Null(), Duration: types.StringNull(), SensitiveParamsEvaluationType: types.StringNull(),
	}
	s, diags := types.SetValueFrom(context.Background(), elemType, []models.RateLimitingThresholdConfig{cfg})
	if diags.HasError() {
		t.Fatal(diags)
	}

	return s
}

func TestKeepLegacyAggregateSpelling(t *testing.T) {
	ctx := context.Background()
	prior := &models.RateLimitingRuleModel{ThresholdConfigs: thresholdSet(t, "ACROSS_ENDPOINT", "ACROSS_USER")}
	updated := &models.RateLimitingRuleModel{ThresholdConfigs: thresholdSet(t, "ACROSS_ENDPOINTS", "ACROSS_USERS")}
	if err := keepLegacyThresholdSpelling(ctx, prior, updated); err != nil {
		t.Fatal(err)
	}
	if !updated.ThresholdConfigs.Equal(prior.ThresholdConfigs) {
		t.Errorf("read should keep the legacy aggregate spelling when state uses it:\n got %s\nwant %s", updated.ThresholdConfigs, prior.ThresholdConfigs)
	}

	prior = &models.RateLimitingRuleModel{ThresholdConfigs: thresholdSet(t, "ACROSS_ENDPOINTS", "PER_USER")}
	updated = &models.RateLimitingRuleModel{ThresholdConfigs: thresholdSet(t, "ACROSS_ENDPOINTS", "PER_USER")}
	if err := keepLegacyThresholdSpelling(ctx, prior, updated); err != nil {
		t.Fatal(err)
	}
	if !updated.ThresholdConfigs.Equal(prior.ThresholdConfigs) {
		t.Errorf("new spelling must be left alone: got %s", updated.ThresholdConfigs)
	}
}

func TestBlockNotAllowedAcrossUsers(t *testing.T) {
	mk := func(actionType, userAgg string) *models.RateLimitingRuleModel {
		return &models.RateLimitingRuleModel{
			ThresholdConfigs: thresholdSet(t, "PER_ENDPOINT", userAgg),
			Action: models.RateLimitingAction{
				ActionType:    types.StringValue(actionType),
				EventSeverity: types.StringValue("LOW"),
			},
		}
	}
	for _, agg := range []string{"ACROSS_USERS", "ACROSS_USER"} {
		if _, err := convertToRateLimitingRuleThresholdActionConfigType(mk("BLOCK", agg)); err == nil {
			t.Errorf("BLOCK with %s: expected error", agg)
		}
	}
	if _, err := convertToRateLimitingRuleThresholdActionConfigType(mk("BLOCK", "PER_USER")); err != nil {
		t.Errorf("BLOCK with PER_USER: unexpected error %v", err)
	}
	if _, err := convertToRateLimitingRuleThresholdActionConfigType(mk("ALERT", "ACROSS_USERS")); err != nil {
		t.Errorf("ALERT with ACROSS_USERS: unexpected error %v", err)
	}
}

func TestRateLimitingSchemaHasNoDataSources(t *testing.T) {
	src := func(s schema.Schema) map[string]schema.Attribute {
		return s.Attributes["sources"].(schema.SingleNestedAttribute).Attributes
	}
	rl := src(schemas.RateLimitingResourceSchema())
	for _, k := range []string{"data_set", "data_type"} {
		if _, ok := rl[k]; ok {
			t.Errorf("rate limiting schema should not have sources.%s", k)
		}
	}
	for name, s := range map[string]schema.Schema{
		"enumeration": schemas.RuleResourceSchema(schemas.EnumerationLabels),
		"dlp":         schemas.RuleResourceSchema(schemas.DlpUserBasedLabels),
	} {
		for _, k := range []string{"data_set", "data_type"} {
			if _, ok := src(s)[k]; !ok {
				t.Errorf("%s schema lost sources.%s", name, k)
			}
		}
	}
}

func TestRateLimitingOnlyModelMatchesSchema(t *testing.T) {
	ctx := context.Background()
	sch := schemas.RateLimitingResourceSchema()
	rule := &models.RateLimitingRuleModel{
		Id: str("id"), Name: str("n"), Description: types.StringNull(), Enabled: types.BoolValue(true),
		Environments:     types.SetNull(types.StringType),
		ThresholdConfigs: thresholdSet(t, "PER_ENDPOINT", "PER_USER"),
		Action:           models.RateLimitingAction{ActionType: str("ALERT"), EventSeverity: str("LOW"), Duration: types.StringNull()},
		Sources: &models.RateLimitingSources{RateLimitingCommonSources: models.RateLimitingCommonSources{
			EndpointLabels: types.SetNull(types.StringType), Endpoints: types.SetNull(types.StringType),
			IpReputation: types.StringNull(), IpAbuseVelocity: types.StringNull(),
			RequestResponse: types.SetNull(rateLimitingRequestResponseObjectType),
		}},
	}
	state := tfsdk.State{Schema: sch, Raw: tftypes.NewValue(sch.Type().TerraformType(ctx), nil)}
	if diags := state.Set(ctx, models.RateLimitingOnlyFromRule(rule)); diags.HasError() {
		t.Fatalf("RateLimitingOnlyRuleModel does not match schema: %v", diags)
	}
	var back *models.RateLimitingOnlyRuleModel
	if diags := state.Get(ctx, &back); diags.HasError() {
		t.Fatalf("reading back: %v", diags)
	}
	if got := back.ToRule(); got.Sources == nil || HasValue(got.Sources.DataSet) || got.Name.ValueString() != "n" {
		t.Errorf("unexpected round trip result: %+v", got)
	}
}

// A rule created without a description comes back with "", which must read
// as null so a config without description shows no diff.
func TestEmptyDescriptionReadsAsNull(t *testing.T) {
	empty, set := "", "d"
	for in, want := range map[*string]types.String{nil: types.StringNull(), &empty: types.StringNull(), &set: str("d")} {
		m, err := convertRateLimitingRuleFieldsToModel(context.Background(), &generated.RateLimitingRuleFields{Id: "id", Name: "n", Description: in})
		if err != nil {
			t.Fatal(err)
		}
		if !m.Description.Equal(want) {
			t.Errorf("description %v: got %v, want %v", in, m.Description, want)
		}
	}
}
