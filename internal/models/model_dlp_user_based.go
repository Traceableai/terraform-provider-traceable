package models

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// DlpUserBasedRuleModel is the traceable_data_loss_prevention_user_based
// resource model. Compared with RateLimitingRuleModel its action has no
// header_injections (not offered by the DLP UI) and its sources add
// min_sensitivity (UI: Data Sets / Data Types > Minimum Sensitivity).
type DlpUserBasedRuleModel struct {
	Id               types.String             `tfsdk:"id"`
	Name             types.String             `tfsdk:"name"`
	Environments     types.Set                `tfsdk:"environments"`
	Description      types.String             `tfsdk:"description"`
	Enabled          types.Bool               `tfsdk:"enabled"`
	ThresholdConfigs types.Set                `tfsdk:"threshold_configs"`
	Action           RateLimitingCommonAction `tfsdk:"action"`
	Sources          *DlpUserBasedSources     `tfsdk:"sources"`
}

type DlpUserBasedSources struct {
	RateLimitingSources
	MinSensitivity *DlpMinSensitivity `tfsdk:"min_sensitivity"`
}

type DlpMinSensitivity struct {
	DataLocation types.String `tfsdk:"data_location"`
	Level        types.String `tfsdk:"level"`
}

// ToRule converts to the shared model used by the conversion code.
// min_sensitivity is not carried over; the DLP resource converts it itself.
func (m *DlpUserBasedRuleModel) ToRule() *RateLimitingRuleModel {
	if m == nil {
		return nil
	}
	r := &RateLimitingRuleModel{
		Id: m.Id, Name: m.Name, Environments: m.Environments, Description: m.Description,
		Enabled: m.Enabled, ThresholdConfigs: m.ThresholdConfigs,
		Action: RateLimitingAction{
			RateLimitingCommonAction: m.Action,
			HeaderInjections:         types.SetNull(HeaderInjectionObjectType),
		},
	}
	if m.Sources != nil {
		s := m.Sources.RateLimitingSources
		r.Sources = &s
	}
	return r
}

// DlpUserBasedFromRule converts the shared model back, dropping
// header_injections and setting min_sensitivity.
func DlpUserBasedFromRule(r *RateLimitingRuleModel, minSensitivity *DlpMinSensitivity) *DlpUserBasedRuleModel {
	if r == nil {
		return nil
	}
	m := &DlpUserBasedRuleModel{
		Id: r.Id, Name: r.Name, Environments: r.Environments, Description: r.Description,
		Enabled: r.Enabled, ThresholdConfigs: r.ThresholdConfigs, Action: r.Action.RateLimitingCommonAction,
	}
	// Sources is always set when the rule has conditions, and a minimum
	// sensitivity is a condition, so minSensitivity is never dropped here.
	if r.Sources != nil {
		m.Sources = &DlpUserBasedSources{RateLimitingSources: *r.Sources, MinSensitivity: minSensitivity}
	}
	return m
}
