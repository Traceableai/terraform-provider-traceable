package models

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// SensitivitySources are the sources of rules whose Data Sets / Data Types
// section offers Minimum Sensitivity (enumeration, DLP user based).
type SensitivitySources struct {
	RateLimitingSources
	MinSensitivity *MinSensitivity `tfsdk:"min_sensitivity"`
}

// MinSensitivity is UI Data Sets / Data Types > Minimum Sensitivity.
type MinSensitivity struct {
	DataLocation types.String `tfsdk:"data_location"`
	Level        types.String `tfsdk:"level"`
}

// EnumerationRuleModel is the traceable_enumeration resource model: the
// shared model plus sources.min_sensitivity.
type EnumerationRuleModel struct {
	Id               types.String        `tfsdk:"id"`
	Name             types.String        `tfsdk:"name"`
	Environments     types.Set           `tfsdk:"environments"`
	Description      types.String        `tfsdk:"description"`
	Enabled          types.Bool          `tfsdk:"enabled"`
	ThresholdConfigs types.Set           `tfsdk:"threshold_configs"`
	Action           RateLimitingAction  `tfsdk:"action"`
	Sources          *SensitivitySources `tfsdk:"sources"`
}

// ToRule converts to the shared model used by the conversion code.
// min_sensitivity is not carried over; the resource converts it itself.
func (m *EnumerationRuleModel) ToRule() *RateLimitingRuleModel {
	if m == nil {
		return nil
	}
	r := &RateLimitingRuleModel{
		Id: m.Id, Name: m.Name, Environments: m.Environments, Description: m.Description,
		Enabled: m.Enabled, ThresholdConfigs: m.ThresholdConfigs, Action: m.Action,
	}
	if m.Sources != nil {
		s := m.Sources.RateLimitingSources
		r.Sources = &s
	}
	return r
}

// EnumerationFromRule converts the shared model back and sets min_sensitivity.
func EnumerationFromRule(r *RateLimitingRuleModel, minSensitivity *MinSensitivity) *EnumerationRuleModel {
	if r == nil {
		return nil
	}
	m := &EnumerationRuleModel{
		Id: r.Id, Name: r.Name, Environments: r.Environments, Description: r.Description,
		Enabled: r.Enabled, ThresholdConfigs: r.ThresholdConfigs, Action: r.Action,
	}
	// Sources is always set when the rule has conditions, and a minimum
	// sensitivity is a condition, so minSensitivity is never dropped here.
	if r.Sources != nil {
		m.Sources = &SensitivitySources{RateLimitingSources: *r.Sources, MinSensitivity: minSensitivity}
	}
	return m
}
