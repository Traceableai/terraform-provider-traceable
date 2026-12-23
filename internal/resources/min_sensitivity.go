package resources

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/traceableai/terraform-provider-traceable/internal/generated"
	"github.com/traceableai/terraform-provider-traceable/internal/models"
	"github.com/traceableai/terraform-provider-traceable/internal/utils"
)

// Minimum Sensitivity (UI Data Sets / Data Types > Minimum Sensitivity) is
// shared by enumeration and DLP user based rules.

var sensitivityLevels = map[string]generated.RateLimitingRuleDataSensitivityLevel{
	"LOW":      generated.RateLimitingRuleDataSensitivityLevelLow,
	"MEDIUM":   generated.RateLimitingRuleDataSensitivityLevelMedium,
	"HIGH":     generated.RateLimitingRuleDataSensitivityLevelHigh,
	"CRITICAL": generated.RateLimitingRuleDataSensitivityLevelCritical,
}

// minSensitivityCondition builds the datatype condition for
// sources.min_sensitivity, or nil when it is not set.
func minSensitivityCondition(m *models.MinSensitivity) (*generated.InputRateLimitingRuleCondition, error) {
	if m == nil {
		return nil, nil
	}
	level, ok := sensitivityLevels[m.Level.ValueString()]
	if !ok {
		return nil, utils.NewInvalidError("min_sensitivity level", fmt.Sprintf("%q is invalid; use LOW, MEDIUM, HIGH or CRITICAL", m.Level.ValueString()))
	}
	cond := &generated.InputRateLimitingRuleDatatypeCondition{MinDataSensitivityLevel: &level}
	if HasValue(m.DataLocation) {
		loc, ok := RateLimitingDataLocationMap[m.DataLocation.ValueString()]
		if !ok {
			return nil, utils.NewInvalidError("min_sensitivity data_location", fmt.Sprintf("%q is invalid; use REQUEST or RESPONSE, or omit for both", m.DataLocation.ValueString()))
		}
		cond.DataLocation = &loc
	}
	return &generated.InputRateLimitingRuleCondition{
		LeafCondition: &generated.InputRateLimitingRuleLeafCondition{
			ConditionType:     generated.RateLimitingRuleLeafConditionTypeDatatype,
			DatatypeCondition: cond,
		},
	}, nil
}

// minSensitivityFromRule reads sources.min_sensitivity back from the rule.
func minSensitivityFromRule(rule *generated.RateLimitingRuleFields) *models.MinSensitivity {
	if rule == nil {
		return nil
	}
	for _, c := range rule.GetConditions() {
		if c.LeafCondition == nil || c.LeafCondition.DatatypeCondition == nil {
			continue
		}
		dc := c.LeafCondition.DatatypeCondition
		if dc.MinDataSensitivityLevel == nil {
			continue
		}
		m := &models.MinSensitivity{
			Level:        types.StringValue(string(*dc.MinDataSensitivityLevel)),
			DataLocation: types.StringNull(),
		}
		if dc.DataLocation != nil {
			m.DataLocation = types.StringValue(string(*dc.DataLocation))
		}
		return m
	}
	return nil
}

// appendMinSensitivity appends the sources.min_sensitivity condition, if any.
func appendMinSensitivity(conditions []*generated.InputRateLimitingRuleCondition, sources *models.SensitivitySources) ([]*generated.InputRateLimitingRuleCondition, error) {
	if sources == nil {
		return conditions, nil
	}
	c, err := minSensitivityCondition(sources.MinSensitivity)
	if err != nil || c == nil {
		return conditions, err
	}
	return append(conditions, c), nil
}
