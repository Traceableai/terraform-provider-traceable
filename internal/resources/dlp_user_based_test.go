package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/traceableai/terraform-provider-traceable/internal/generated"
	"github.com/traceableai/terraform-provider-traceable/internal/models"
	"github.com/traceableai/terraform-provider-traceable/internal/schemas"
)

func TestDlpUserBasedSchemaShape(t *testing.T) {
	nested := func(s schema.Schema, name string) map[string]schema.Attribute {
		return s.Attributes[name].(schema.SingleNestedAttribute).Attributes
	}
	dlp := schemas.RuleResourceSchema(schemas.DlpUserBasedLabels)
	if _, ok := nested(dlp, "action")["header_injections"]; ok {
		t.Error("DLP user based schema should not have action.header_injections")
	}
	if _, ok := nested(dlp, "sources")["min_sensitivity"]; !ok {
		t.Error("DLP user based schema should have sources.min_sensitivity")
	}
	if _, ok := nested(schemas.RateLimitingResourceSchema(), "action")["header_injections"]; ok {
		t.Error("rate limiting schema should not have action.header_injections")
	}
	if _, ok := nested(schemas.RuleResourceSchema(schemas.EnumerationLabels), "action")["header_injections"]; !ok {
		t.Error("enumeration schema lost action.header_injections")
	}
	if _, ok := nested(schemas.RateLimitingResourceSchema(), "sources")["min_sensitivity"]; ok {
		t.Error("rate limiting schema should not have sources.min_sensitivity")
	}
	if _, ok := nested(schemas.RuleResourceSchema(schemas.EnumerationLabels), "sources")["min_sensitivity"]; !ok {
		t.Error("enumeration schema should have sources.min_sensitivity")
	}
}

func dlpRule(t *testing.T, minSensitivity *models.MinSensitivity) *models.DlpUserBasedRuleModel {
	return models.DlpUserBasedFromRule(sharedRule(t), minSensitivity)
}

func sharedRule(t *testing.T) *models.RateLimitingRuleModel {
	return &models.RateLimitingRuleModel{
		Id: str("id"), Name: str("n"), Description: types.StringNull(), Enabled: types.BoolValue(true),
		Environments:     types.SetNull(types.StringType),
		ThresholdConfigs: thresholdSet(t, "PER_ENDPOINT", "PER_USER"),
		Action: models.RateLimitingAction{
			RateLimitingCommonAction: models.RateLimitingCommonAction{ActionType: str("ALERT"), EventSeverity: str("LOW"), Duration: types.StringNull()},
			HeaderInjections:         types.SetNull(models.HeaderInjectionObjectType),
		},
		Sources: &models.RateLimitingSources{
			RateLimitingCommonSources: models.RateLimitingCommonSources{
				EndpointLabels: types.SetNull(types.StringType), Endpoints: types.SetNull(types.StringType),
				IpReputation: types.StringNull(), IpAbuseVelocity: types.StringNull(),
				RequestResponse: types.SetNull(requestResponseObjectType),
			},
			DataSet:  types.SetNull(dataSetObjectType),
			DataType: types.SetNull(dataTypeObjectType),
		},
	}
}

func TestDlpUserBasedModelMatchesSchema(t *testing.T) {
	ctx := context.Background()
	sch := schemas.RuleResourceSchema(schemas.DlpUserBasedLabels)
	in := dlpRule(t, &models.MinSensitivity{DataLocation: str("RESPONSE"), Level: str("HIGH")})
	state := tfsdk.State{Schema: sch, Raw: tftypes.NewValue(sch.Type().TerraformType(ctx), nil)}
	if diags := state.Set(ctx, in); diags.HasError() {
		t.Fatalf("DlpUserBasedRuleModel does not match schema: %v", diags)
	}
	var back *models.DlpUserBasedRuleModel
	if diags := state.Get(ctx, &back); diags.HasError() {
		t.Fatalf("reading back: %v", diags)
	}
	if back.Sources == nil || back.Sources.MinSensitivity == nil || back.Sources.MinSensitivity.Level.ValueString() != "HIGH" {
		t.Fatalf("min_sensitivity lost in round trip: %+v", back.Sources)
	}
	if r := back.ToRule(); HasValue(r.Action.HeaderInjections) || r.Action.ActionType.ValueString() != "ALERT" {
		t.Errorf("unexpected action after ToRule: %+v", r.Action)
	}
}

func TestDlpUserBasedRequiresDataSource(t *testing.T) {
	if err := validateSensitivitySources(dlpRule(t, nil)); err == nil {
		t.Error("expected error when no data_set, data_type or min_sensitivity is set")
	}
	if err := validateSensitivitySources(&models.DlpUserBasedRuleModel{}); err == nil {
		t.Error("expected error when sources is missing")
	}
	if err := validateSensitivitySources(dlpRule(t, &models.MinSensitivity{Level: str("LOW"), DataLocation: types.StringNull()})); err != nil {
		t.Errorf("min_sensitivity alone should be enough: %v", err)
	}
	withDataSet := dlpRule(t, nil)
	withDataSet.Sources.DataSet = types.SetValueMust(dataSetObjectType, []attr.Value{
		types.ObjectValueMust(dataSetObjectType.AttrTypes, map[string]attr.Value{
			"data_location": types.StringNull(),
			"data_sets_ids": types.SetValueMust(types.StringType, []attr.Value{str("ds1")}),
		}),
	})
	if err := validateSensitivitySources(withDataSet); err != nil {
		t.Errorf("data_set alone should be enough: %v", err)
	}
}

func TestMinSensitivityCondition(t *testing.T) {
	c, err := minSensitivityCondition(&models.MinSensitivity{DataLocation: str("REQUEST"), Level: str("CRITICAL")})
	if err != nil {
		t.Fatal(err)
	}
	dc := c.LeafCondition.DatatypeCondition
	if c.LeafCondition.ConditionType != generated.RateLimitingRuleLeafConditionTypeDatatype ||
		dc.MinDataSensitivityLevel == nil || *dc.MinDataSensitivityLevel != generated.RateLimitingRuleDataSensitivityLevelCritical ||
		dc.DataLocation == nil || *dc.DataLocation != generated.RateLimitingRuleDataLocationRequest ||
		len(dc.DatasetIds) != 0 || len(dc.DatatypeIds) != 0 {
		t.Errorf("unexpected condition: %+v", dc)
	}
	if c, err := minSensitivityCondition(&models.MinSensitivity{Level: str("HIGH"), DataLocation: types.StringNull()}); err != nil || c.LeafCondition.DatatypeCondition.DataLocation != nil {
		t.Errorf("omitted data_location should mean Request & Response: %v %+v", err, c)
	}
	if _, err := minSensitivityCondition(&models.MinSensitivity{Level: str("SEVERE")}); err == nil {
		t.Error("expected error for invalid level")
	}
	if c, err := minSensitivityCondition(nil); c != nil || err != nil {
		t.Error("nil min_sensitivity should produce no condition")
	}

	// Read back.
	level := generated.RateLimitingRuleDataSensitivityLevelMedium
	loc := generated.RateLimitingRuleDataLocationResponse
	rule := &generated.RateLimitingRuleFields{Conditions: []*generated.RateLimitingRuleFieldsConditionsRateLimitingRuleCondition{
		{LeafCondition: &generated.RateLimitingRuleFieldsConditionsRateLimitingRuleConditionLeafConditionRateLimitingRuleLeafCondition{
			LeafConditionFields: generated.LeafConditionFields{
				ConditionType: generated.RateLimitingRuleLeafConditionTypeDatatype,
				DatatypeCondition: &generated.LeafConditionFieldsDatatypeConditionRateLimitingRuleDatatypeCondition{
					MinDataSensitivityLevel: &level, DataLocation: &loc,
				},
			},
		}},
	}}
	m := minSensitivityFromRule(rule)
	if m == nil || m.Level.ValueString() != "MEDIUM" || m.DataLocation.ValueString() != "RESPONSE" {
		t.Errorf("unexpected min_sensitivity read back: %+v", m)
	}
}

var (
	dataSetObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
		"data_location": types.StringType,
		"data_sets_ids": types.SetType{ElemType: types.StringType},
	}}
	dataTypeObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
		"data_location":  types.StringType,
		"data_types_ids": types.SetType{ElemType: types.StringType},
	}}
)

func TestEnumerationModelMatchesSchema(t *testing.T) {
	ctx := context.Background()
	sch := schemas.RuleResourceSchema(schemas.EnumerationLabels)
	for _, ms := range []*models.MinSensitivity{nil, {DataLocation: types.StringNull(), Level: str("LOW")}} {
		in := models.EnumerationFromRule(sharedRule(t), ms)
		state := tfsdk.State{Schema: sch, Raw: tftypes.NewValue(sch.Type().TerraformType(ctx), nil)}
		if diags := state.Set(ctx, in); diags.HasError() {
			t.Fatalf("EnumerationRuleModel does not match schema: %v", diags)
		}
		var back *models.EnumerationRuleModel
		if diags := state.Get(ctx, &back); diags.HasError() {
			t.Fatalf("reading back: %v", diags)
		}
		if (ms == nil) != (back.Sources.MinSensitivity == nil) {
			t.Errorf("min_sensitivity round trip: in %v, out %v", ms, back.Sources.MinSensitivity)
		}
	}
}

func TestBlockNotAllowedAcrossUsersValueBased(t *testing.T) {
	mk := func(actionType, userAgg string) *models.RateLimitingRuleModel {
		v, diags := types.SetValueFrom(context.Background(), thresholdObjectTypeForTest(t), []models.RateLimitingThresholdConfig{{
			ThresholdConfigType: str("VALUE_BASED"), ApiAggregateType: str("PER_ENDPOINT"), UserAggregateType: str(userAgg),
			ValueType: str("SENSITIVE_PARAMS"), UniqueValuesAllowed: types.Int64Value(5), Duration: str("PT1M"),
			SensitiveParamsEvaluationType: str("ALL"),
			RollingWindowCountAllowed:     types.Int64Null(), RollingWindowDuration: types.StringNull(),
			DynamicMeanCalculationDuration: types.StringNull(), DynamicDuration: types.StringNull(),
			DynamicPercentageExcedingMeanAllowed: types.Int64Null(), DynamicPercentageExceedingMeanAllowed: types.Int64Null(),
		}})
		if diags.HasError() {
			t.Fatal(diags)
		}
		return &models.RateLimitingRuleModel{ThresholdConfigs: v, Action: models.RateLimitingAction{
			RateLimitingCommonAction: models.RateLimitingCommonAction{ActionType: str(actionType), EventSeverity: str("LOW")},
		}}
	}
	if _, err := convertToRateLimitingRuleThresholdActionConfigType(mk("BLOCK", "ACROSS_USERS")); err == nil {
		t.Error("BLOCK with ACROSS_USERS (value based): expected error")
	}
	if _, err := convertToRateLimitingRuleThresholdActionConfigType(mk("BLOCK", "PER_USER")); err != nil {
		t.Errorf("BLOCK with PER_USER (value based): unexpected error %v", err)
	}
	if _, err := convertToRateLimitingRuleThresholdActionConfigType(mk("ALERT", "ACROSS_USERS")); err != nil {
		t.Errorf("ALERT with ACROSS_USERS (value based): unexpected error %v", err)
	}
}

func thresholdObjectTypeForTest(t *testing.T) attr.Type {
	return schemas.RuleResourceSchema(schemas.EnumerationLabels).Attributes["threshold_configs"].(schema.SetNestedAttribute).NestedObject.Type()
}
