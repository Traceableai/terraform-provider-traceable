package resources

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/traceableai/terraform-provider-traceable/internal/generated"
	"github.com/traceableai/terraform-provider-traceable/internal/models"
	"github.com/traceableai/terraform-provider-traceable/internal/schemas"
)

// ruleFromJSON decodes an API response shaped like the GetRateLimitingDetails result.
func ruleFromJSON(t *testing.T, s string) *generated.RateLimitingRuleFields {
	t.Helper()
	var r generated.RateLimitingRuleFields
	if err := json.Unmarshal([]byte(s), &r); err != nil {
		t.Fatal(err)
	}
	return &r
}

func TestMissingSourcesIsRejected(t *testing.T) {
	_, err := convertToRateLimitingRuleCondition(context.Background(), &models.RateLimitingRuleModel{}, nil)
	if !errors.Is(err, errNoSources) {
		t.Fatalf("nil sources: want errNoSources, got %v", err)
	}
	conds, err := convertToRateLimitingRuleCondition(context.Background(), &models.RateLimitingRuleModel{Sources: &models.RateLimitingSources{}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := requireConditions(conds); !errors.Is(err, errNoSources) {
		t.Fatalf("empty sources: want errNoSources, got %v", err)
	}
}

func TestSourcesRequiredInSchema(t *testing.T) {
	for name, s := range map[string]schema.Schema{
		"rate_limiting":  schemas.RateLimitingResourceSchema(),
		"enumeration":    schemas.RuleResourceSchema(schemas.EnumerationLabels),
		"dlp_user_based": schemas.RuleResourceSchema(schemas.DlpUserBasedLabels),
	} {
		if !s.Attributes["sources"].IsRequired() {
			t.Errorf("%s: sources must be required", name)
		}
	}
}

func TestBlockWithoutDurationReadsBack(t *testing.T) {
	rule := ruleFromJSON(t, `{"id":"r","name":"n","thresholdActionConfigs":[{"actions":[
		{"actionType":"BLOCK","block":{"eventSeverity":"HIGH","duration":null,"useThresholdDuration":false}}]}]}`)
	m, err := convertRateLimitingRuleFieldsToModel(context.Background(), rule)
	if err != nil {
		t.Fatal(err)
	}
	if m.Action.ActionType.ValueString() != "BLOCK" || !m.Action.Duration.IsNull() {
		t.Errorf("block indefinitely should read back with a null duration: %+v", m.Action)
	}

	rule = ruleFromJSON(t, `{"id":"r","name":"n","thresholdActionConfigs":[{"actions":[
		{"actionType":"BLOCK","block":{"eventSeverity":"HIGH","duration":"PT1H"}}]}]}`)
	if m, err = convertRateLimitingRuleFieldsToModel(context.Background(), rule); err != nil {
		t.Fatal(err)
	}
	if m.Action.Duration.ValueString() != "PT1H" {
		t.Errorf("block duration not read back: %+v", m.Action)
	}
}

func dynamicThreshold(t *testing.T, api, user types.String) *models.RateLimitingRuleModel {
	t.Helper()
	v, diags := types.SetValueFrom(context.Background(), thresholdObjectTypeForTest(t), []models.RateLimitingThresholdConfig{{
		ThresholdConfigType: str("DYNAMIC"), ApiAggregateType: api, UserAggregateType: user,
		DynamicDuration: str("PT5M"), DynamicMeanCalculationDuration: str("PT1H"),
		DynamicPercentageExceedingMeanAllowed: types.Int64Value(50), DynamicPercentageExcedingMeanAllowed: types.Int64Null(),
		RollingWindowCountAllowed: types.Int64Null(), RollingWindowDuration: types.StringNull(),
		ValueType: types.StringNull(), UniqueValuesAllowed: types.Int64Null(), Duration: types.StringNull(), SensitiveParamsEvaluationType: types.StringNull(),
	}})
	if diags.HasError() {
		t.Fatal(diags)
	}
	return &models.RateLimitingRuleModel{ThresholdConfigs: v, Action: models.RateLimitingAction{ActionType: str("ALERT"), EventSeverity: str("LOW")}}
}

func TestDynamicRejectsAggregateTypes(t *testing.T) {
	if _, err := convertToRateLimitingRuleThresholdActionConfigType(dynamicThreshold(t, str("ACROSS_ENDPOINTS"), str("ACROSS_USERS"))); err == nil {
		t.Error("DYNAMIC with ACROSS aggregate types: expected error (the platform stores PER_* regardless)")
	}
	if _, err := convertToRateLimitingRuleThresholdActionConfigType(dynamicThreshold(t, str("PER_ENDPOINT"), types.StringNull())); err == nil {
		t.Error("DYNAMIC with an aggregate type: expected error")
	}
	if _, err := convertToRateLimitingRuleThresholdActionConfigType(dynamicThreshold(t, types.StringNull(), types.StringNull())); err != nil {
		t.Errorf("DYNAMIC without aggregate types: unexpected error %v", err)
	}
}

func TestScannerReadsBack(t *testing.T) {
	rule := ruleFromJSON(t, `{"id":"r","name":"n","conditions":[{"leafCondition":{"conditionType":"REQUEST_SCANNER_TYPE",
		"requestScannerTypeCondition":{"scannerTypes":["Qualys","Tenable"],"exclude":true}}}]}`)
	m, err := convertRateLimitingRuleFieldsToModel(context.Background(), rule)
	if err != nil {
		t.Fatal(err)
	}
	if m.Sources == nil || m.Sources.Scanner == nil {
		t.Fatal("scanner source not read back")
	}
	if len(m.Sources.Scanner.ScannerTypesList.Elements()) != 2 || !m.Sources.Scanner.Exclude.ValueBool() {
		t.Errorf("unexpected scanner read back: %+v", m.Sources.Scanner)
	}
}

func TestIpLocationTypesThePlatformDropsAreRejected(t *testing.T) {
	for _, loc := range []string{"RESIDENTIAL", "ANONYMOUS"} {
		set, _ := types.SetValueFrom(context.Background(), types.StringType, []string{loc})
		data := &models.RateLimitingRuleModel{Sources: &models.RateLimitingSources{}}
		data.Sources.IpLocationType = &models.RateLimitingIpLocationTypeSource{IpLocationTypes: set, Exclude: types.BoolValue(false)}
		if _, err := convertToRateLimitingRuleCondition(context.Background(), data, nil); err == nil {
			t.Errorf("%s: expected error (the platform silently drops it)", loc)
		}
	}
}

func TestOptionalStringValue(t *testing.T) {
	empty, set := "", "x"
	if !optionalStringValue(nil).IsNull() || !optionalStringValue(&empty).IsNull() {
		t.Error("nil and empty strings must read as null")
	}
	if optionalStringValue(&set).ValueString() != "x" {
		t.Error("non-empty string must be kept")
	}
}
