package resources

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/traceableai/terraform-provider-traceable/internal/generated"
	"github.com/traceableai/terraform-provider-traceable/internal/models"
	"github.com/traceableai/terraform-provider-traceable/internal/utils"
)

// rateLimitingRequestResponseObjectType is the element type of sources.request_response.
// It must match the schema in schemas.RuleResourceSchema.
var rateLimitingRequestResponseObjectType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"metadata_type":  types.StringType,
		"value":          types.StringType,
		"key_operator":   types.StringType,
		"key_value":      types.StringType,
		"value_operator": types.StringType,
		"dynamic_match": types.ObjectType{
			AttrTypes: map[string]attr.Type{
				"match_operator": types.StringType,
				"metadata_type":  types.StringType,
				"key_operator":   types.StringType,
				"key_value":      types.StringType,
			},
		},
	},
}

// convertToRateLimitingKeyValueCondition builds the KEY_VALUE condition for one
// request_response entry. Without dynamic_match it is a static condition
// (metadataType + keyCondition + valueCondition, which is what the UI sends);
// with dynamic_match it is an LHS_RHS_KEYS condition comparing two keys.
func convertToRateLimitingKeyValueCondition(rr models.RateLimitingRequestResponseCondition) (*generated.InputRateLimitingRuleKeyValueCondition, error) {
	if !HasValue(rr.MetadataType) {
		return nil, utils.NewInvalidError("sources request_response metadata_type", "must be present and not empty")
	}
	metadataType, err := rateLimitingMetadataType("sources request_response metadata_type", rr.MetadataType)
	if err != nil {
		return nil, err
	}
	keyCondition, err := rateLimitingStringCondition("sources request_response key", rr.KeyOperator, rr.KeyValue)
	if err != nil {
		return nil, err
	}

	if rr.DynamicMatch == nil {
		valueCondition, err := rateLimitingStringCondition("sources request_response value", rr.ValueOperator, rr.Value)
		if err != nil {
			return nil, err
		}
		return &generated.InputRateLimitingRuleKeyValueCondition{
			MetadataType:   &metadataType,
			KeyCondition:   keyCondition,
			ValueCondition: valueCondition,
		}, nil
	}

	if HasValue(rr.ValueOperator) || HasValue(rr.Value) {
		return nil, utils.NewInvalidError("sources request_response value", "value and value_operator must not be set together with dynamic_match")
	}
	dm := rr.DynamicMatch
	if !HasValue(dm.MatchOperator) {
		return nil, utils.NewInvalidError("sources request_response dynamic_match match_operator", "must be present and not empty")
	}
	matchOperator, ok := RateLimitingKeyValueMatchOperatorMap[dm.MatchOperator.ValueString()]
	if !ok {
		return nil, utils.NewInvalidError("sources request_response dynamic_match match_operator", fmt.Sprintf("%s is not a valid operator", dm.MatchOperator.ValueString()))
	}
	if !HasValue(dm.MetadataType) {
		return nil, utils.NewInvalidError("sources request_response dynamic_match metadata_type", "must be present and not empty")
	}
	rhsMetadataType, err := rateLimitingMetadataType("sources request_response dynamic_match metadata_type", dm.MetadataType)
	if err != nil {
		return nil, err
	}
	rhsKeyCondition, err := rateLimitingStringCondition("sources request_response dynamic_match key", dm.KeyOperator, dm.KeyValue)
	if err != nil {
		return nil, err
	}
	// The API rejects ("Invalid input provided") comparing a field with
	// itself, e.g. Request Body with Request Body.
	if metadataType == rhsMetadataType && sameStringCondition(keyCondition, rhsKeyCondition) {
		return nil, utils.NewInvalidError("sources request_response dynamic_match",
			fmt.Sprintf("compares %s with itself; pick a different dynamic_match metadata_type or key", rr.MetadataType.ValueString()))
	}
	keyValueType := generated.RateLimitingRuleKeyValueConditionTypeLhsRhsKeys
	return &generated.InputRateLimitingRuleKeyValueCondition{
		KeyValueType: &keyValueType,
		LhsRhsCondition: &generated.InputRateLimitingRuleLhsRhsKeysCondition{
			LhsMetadataType:     metadataType,
			LhsKeyCondition:     keyCondition,
			LhsRhsMatchOperator: matchOperator,
			RhsMetadataType:     rhsMetadataType,
			RhsKeyCondition:     rhsKeyCondition,
		},
	}, nil
}

func sameStringCondition(a, b *generated.InputRateLimitingRuleStringCondition) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Operator == b.Operator && a.Value == b.Value
}

func rateLimitingMetadataType(field string, v types.String) (generated.RateLimitingRuleKeyValueConditionMetadataType, error) {
	m, ok := RateLimitingRuleKeyValueConditionMetadataTypeMap[v.ValueString()]
	if !ok {
		return "", utils.NewInvalidError(field, fmt.Sprintf("%s is not a valid metadata type", v.ValueString()))
	}
	return m, nil
}

// rateLimitingStringCondition returns nil when neither operator nor value is
// set, and an error when only one of them is.
func rateLimitingStringCondition(field string, operator types.String, value types.String) (*generated.InputRateLimitingRuleStringCondition, error) {
	hasOp, hasVal := HasValue(operator), HasValue(value)
	if !hasOp && !hasVal {
		return nil, nil
	}
	if hasOp != hasVal {
		return nil, utils.NewInvalidError(field, "operator and value must be set together")
	}
	op, ok := RateLimitingKeyValueMatchOperatorMap[operator.ValueString()]
	if !ok {
		return nil, utils.NewInvalidError(field+"_operator", fmt.Sprintf("%s is not a valid operator", operator.ValueString()))
	}
	return &generated.InputRateLimitingRuleStringCondition{
		Operator: op,
		Value:    value.ValueString(),
	}, nil
}

// convertKeyValueConditionToModel is the inverse of
// convertToRateLimitingKeyValueCondition. The API may return a static
// condition either at the top level (what the UI and this provider send) or
// inside staticValueCondition; both are read.
func convertKeyValueConditionToModel(kv *generated.LeafConditionFieldsKeyValueConditionRateLimitingRuleKeyValueCondition) models.RateLimitingRequestResponseCondition {
	rr := models.RateLimitingRequestResponseCondition{
		MetadataType:  types.StringNull(),
		KeyOperator:   types.StringNull(),
		KeyValue:      types.StringNull(),
		ValueOperator: types.StringNull(),
		Value:         types.StringNull(),
	}
	if kv == nil {
		return rr
	}

	if lr := kv.GetLhsRhsCondition(); lr != nil {
		rr.MetadataType = types.StringValue(string(lr.GetLhsMetadataType()))
		if k := lr.GetLhsKeyCondition(); k != nil {
			rr.KeyOperator = types.StringValue(string(k.GetOperator()))
			rr.KeyValue = types.StringValue(k.GetValue())
		}
		dm := &models.RateLimitingDynamicMatch{
			MatchOperator: types.StringValue(string(lr.GetLhsRhsMatchOperator())),
			MetadataType:  types.StringValue(string(lr.GetRhsMetadataType())),
			KeyOperator:   types.StringNull(),
			KeyValue:      types.StringNull(),
		}
		if k := lr.GetRhsKeyCondition(); k != nil {
			dm.KeyOperator = types.StringValue(string(k.GetOperator()))
			dm.KeyValue = types.StringValue(k.GetValue())
		}
		rr.DynamicMatch = dm
		return rr
	}

	if kv.GetMetadataType() == nil && kv.GetStaticValueCondition() != nil {
		sv := kv.GetStaticValueCondition()
		rr.MetadataType = types.StringValue(string(sv.GetMetadataType()))
		if k := sv.GetKeyCondition(); k != nil {
			rr.KeyOperator = types.StringValue(string(k.GetOperator()))
			rr.KeyValue = types.StringValue(k.GetValue())
		}
		if v := sv.GetValueCondition(); v != nil {
			rr.ValueOperator = types.StringValue(string(v.GetOperator()))
			rr.Value = types.StringValue(v.GetValue())
		}
		return rr
	}

	if kv.GetMetadataType() != nil {
		rr.MetadataType = types.StringValue(string(*kv.GetMetadataType()))
	}
	if k := kv.GetKeyCondition(); k != nil {
		rr.KeyOperator = types.StringValue(string(k.GetOperator()))
		rr.KeyValue = types.StringValue(k.GetValue())
	}
	if v := kv.GetValueCondition(); v != nil {
		rr.ValueOperator = types.StringValue(string(v.GetOperator()))
		rr.Value = types.StringValue(v.GetValue())
	}
	return rr
}
