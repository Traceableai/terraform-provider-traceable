package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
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

	for name, c := range map[string]models.RateLimitingRequestResponseCondition{
		"value with dynamic_match":   withValue,
		"key_operator without value": halfKey,
		"unknown match_operator":     badOp,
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
	if _, diags := types.SetValueFrom(context.Background(), requestResponseObjectType, []models.RateLimitingRequestResponseCondition{got}); diags.HasError() {
		t.Fatalf("model does not match requestResponseObjectType: %v", diags)
	}
}

func TestRequestResponseObjectTypeMatchesSchema(t *testing.T) {
	sources := schemas.RateLimitingResourceSchema().Attributes["sources"].(schema.SingleNestedAttribute)
	rr := sources.Attributes["request_response"].(schema.SetNestedAttribute)
	if got := rr.NestedObject.Type(); !got.Equal(requestResponseObjectType) {
		t.Errorf("requestResponseObjectType out of sync with schema:\n schema %s\n   code %s", got, requestResponseObjectType)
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
