package resources

import (
	"context"
	"fmt"

	"github.com/Khan/genqlient/graphql"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/traceableai/terraform-provider-traceable/internal/generated"
	"github.com/traceableai/terraform-provider-traceable/internal/models"
	"github.com/traceableai/terraform-provider-traceable/internal/schemas"
	"github.com/traceableai/terraform-provider-traceable/internal/utils"
)

type EnumerationResource struct {
	client *graphql.Client
}

func NewEnumerationResource() resource.Resource {
	return &EnumerationResource{}
}

func (r *EnumerationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	tflog.Info(ctx, "Entering in Configure Block")
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*graphql.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *graphql.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = client
	tflog.Trace(ctx, "Client Intialization Successfully And Existing from Configure Block")
}

func (r *EnumerationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_enumeration"
}

func (r *EnumerationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.RuleResourceSchema(schemas.EnumerationLabels)
}

func (r *EnumerationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "Entering in Create Block")
	var data *models.EnumerationRuleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ruleInput, err := convertEnumerationRateLimitingModelToCreateInput(ctx, data, r.client)
	if ruleInput == nil || err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return
	}

	id, err := getEnumerationRateLimitingRuleId(ruleInput.Name, ctx, *r.client)
	if err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return
	}

	if id != "" {
		resp.Diagnostics.AddError("Resource already Exist", fmt.Sprintf("%s rate limiting rule already please try with different name or import it", ruleInput.Name))
		return
	}

	rule, err := generated.CreateRateLimitingRule(ctx, *r.client, *ruleInput)
	if err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return
	}

	data.Id = types.StringValue(rule.CreateRateLimitingRule.Id)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Info(ctx, "Exiting in Create Block")

}

func (r *EnumerationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *models.EnumerationRuleModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	response, err := getEnumerationRateLimitingRule(data.Id.ValueString(), ctx, *r.client)
	if err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	if response == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	updatedRule, err := convertRateLimitingRuleFieldsToModel(ctx, response)

	if err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	if err := keepLegacyThresholdSpelling(ctx, data.ToRule(), updatedRule); err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	updatedData := models.EnumerationFromRule(updatedRule, minSensitivityFromRule(response))

	resp.Diagnostics.Append(resp.State.Set(ctx, &updatedData)...)
	if resp.Diagnostics.HasError() {
		return
	}

}

func (r *EnumerationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *models.EnumerationRuleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var dataState *models.EnumerationRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &dataState)...)

	if resp.Diagnostics.HasError() {
		return
	}
	input, err := convertEnumerationRateLimitingModelToUpdateInput(ctx, data, dataState.Id.ValueString(), r.client)
	if err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return

	}

	resp1, err2 := generated.UpdateRateLimitingRule(ctx, *r.client, *input)
	if err2 != nil {
		utils.AddError(ctx, &resp.Diagnostics, err2)
		return
	}
	data.Id = types.StringValue(resp1.UpdateRateLimitingRule.Id)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *EnumerationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *models.EnumerationRuleModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, err := generated.DeleteRateLimitingRule(ctx, *r.client, data.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error deleting rate limiting rule", err.Error())
		return
	}

	resp.State.RemoveResource(ctx)
}

func (r *EnumerationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ruleName := req.ID
	id, err := getEnumerationRateLimitingRuleId(ruleName, ctx, *r.client)
	if err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	if id == "" {
		resp.Diagnostics.AddError("Resource Not Found", fmt.Sprintf("%s rule of this name not found", ruleName))
		return
	}
	response, err := getEnumerationRateLimitingRule(id, ctx, *r.client)
	if err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	rule, err := convertRateLimitingRuleFieldsToModel(ctx, response)

	if err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	data := models.EnumerationFromRule(rule, minSensitivityFromRule(response))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

}

func getEnumerationRateLimitingRule(id string, ctx context.Context, r graphql.Client) (*generated.RateLimitingRuleFields, error) {
	rateLimitingfields := generated.RateLimitingRuleFields{}
	category := []*generated.RateLimitingRuleCategory{}
	enumeration := generated.RateLimitingRuleCategoryEnumeration
	category = append(category, &enumeration)
	response, err := generated.GetRateLimitingDetails(ctx, r, category, nil)
	if err != nil {
		return nil, err
	}

	for _, rule := range response.RateLimitingRules.Results {
		if rule.Id == id {
			rateLimitingfields = rule.RateLimitingRuleFields
			return &rateLimitingfields, nil
		}
	}

	return nil, nil
}

func getEnumerationRateLimitingRuleId(ruleName string, ctx context.Context, r graphql.Client) (string, error) {
	category := []*generated.RateLimitingRuleCategory{}
	enumeration := generated.RateLimitingRuleCategoryEnumeration
	category = append(category, &enumeration)

	response, err := generated.GetRateLimitingRulesName(ctx, r, category, nil)
	if err != nil {
		return "", err
	}
	for _, rule := range response.RateLimitingRules.Results {
		if rule.Name == ruleName {
			return rule.GetId(), nil
		}
	}
	return "", nil

}
func convertEnumerationRateLimitingModelToCreateInput(ctx context.Context, enum *models.EnumerationRuleModel, client *graphql.Client) (*generated.InputRateLimitingRuleData, error) {
	data := enum.ToRule()
	var input = generated.InputRateLimitingRuleData{}
	if HasValue(data.Name) {
		name := data.Name.ValueString()
		input.Name = name
	} else {
		return nil, utils.NewInvalidError("Name", "Name field must be present and must not be empty")
	}
	if HasValue(data.Description) {
		description := data.Description.ValueString()
		input.Description = &description
	}
	if HasValue(data.Enabled) {
		enabled := data.Enabled.ValueBool()
		input.Enabled = enabled
	}
	category := generated.RateLimitingRuleCategoryEnumeration
	input.Category = category
	scope, err := convertToRuleConfigScope(data.Environments)
	if err != nil {
		return nil, err
	} else {
		input.RuleConfigScope = scope
	}
	status, err := convertToRateLimitingRuleStatus(data)
	if err != nil {
		return nil, err
	} else {
		input.RuleStatus = status
	}
	thresholdActionConfigs, err := convertToRateLimitingRuleThresholdActionConfigType(data)
	if err != nil {
		return nil, err
	} else {
		input.ThresholdActionConfigs = thresholdActionConfigs
	}
	conditions, err := convertToRateLimitingRuleCondition(ctx, data, client)
	if err != nil {
		return nil, err
	}
	if conditions, err = appendMinSensitivity(conditions, enum.Sources); err != nil {
		return nil, err
	}
	if err := requireConditions(conditions); err != nil {
		return nil, err
	}
	input.Conditions = conditions

	if HasValue(data.Sources.EndpointLabels) && HasValue(data.Sources.Endpoints) {
		return nil, utils.NewInvalidError("sources.endpoint", "endpoint_labels field must not be present at same time ")
	}
	err = checkEnumerationInputCondition(ctx, data)
	if err != nil {
		return nil, err
	}

	return &input, nil
}

func convertEnumerationRateLimitingModelToUpdateInput(ctx context.Context, enum *models.EnumerationRuleModel, id string, client *graphql.Client) (*generated.InputRateLimitingRule, error) {
	data := enum.ToRule()
	input := generated.InputRateLimitingRule{}

	if id != "" {
		input.Id = id
	} else {
		return nil, fmt.Errorf("Id can not be empty")
	}
	if HasValue(data.Name) {
		name := data.Name.ValueString()
		input.Name = name
	} else {
		return nil, utils.NewInvalidError("Name", "Name field must be present and must not be empty")
	}
	if HasValue(data.Description) {
		description := data.Description.ValueString()
		input.Description = &description
	}
	if HasValue(data.Enabled) {
		enabled := data.Enabled.ValueBool()
		input.Enabled = enabled
	}
	category := generated.RateLimitingRuleCategoryEnumeration
	input.Category = category
	scope, err := convertToRuleConfigScope(data.Environments)
	if err != nil {
		return nil, err
	} else {
		input.RuleConfigScope = scope
	}
	status, err := convertToRateLimitingRuleStatus(data)
	if err != nil {
		return nil, err
	} else {
		input.RuleStatus = status
	}
	thresholdActionConfigs, err := convertToRateLimitingRuleThresholdActionConfigType(data)
	if err != nil {
		return nil, err
	} else {
		input.ThresholdActionConfigs = thresholdActionConfigs
	}
	conditions, err := convertToRateLimitingRuleCondition(ctx, data, client)
	if err != nil {
		return nil, err
	}
	if conditions, err = appendMinSensitivity(conditions, enum.Sources); err != nil {
		return nil, err
	}
	if err := requireConditions(conditions); err != nil {
		return nil, err
	}
	input.Conditions = conditions

	if HasValue(data.Sources.EndpointLabels) && HasValue(data.Sources.Endpoints) {
		return nil, utils.NewInvalidError("sources.endpoint", "endpoint_labels field must not be present at same time ")
	}
	err = checkEnumerationInputCondition(ctx, data)
	if err != nil {
		return nil, err
	}
	return &input, nil

}

func checkEnumerationInputCondition(ctx context.Context, data *models.RateLimitingRuleModel) error {

	if HasValue(data.ThresholdConfigs) {
		var thresholdConfigsModel []models.RateLimitingThresholdConfig
		err := utils.ConvertElementsSet(data.ThresholdConfigs, &thresholdConfigsModel)
		if err != nil {
			return fmt.Errorf("failed to convert threshold configs: %v", err)
		}

		for _, config := range thresholdConfigsModel {
			if config.ThresholdConfigType.ValueString() != "VALUE_BASED" {
				return utils.NewInvalidError("threshold_configs threshold_config_type", fmt.Sprintf("%s is not a suported threshold_config_type", config.ThresholdConfigType.ValueString()))
			}
			if HasValue(config.RollingWindowCountAllowed) {
				return utils.NewInvalidError("threshold_configs rolling_window_count_allowed", "RollingWindowCountAllowed must be present")
			}
			if HasValue(config.RollingWindowDuration) {
				return utils.NewInvalidError("threshold_configs rolling_window_duration", "RollingWindowDuration must be present")
			}
			if HasValue(config.DynamicMeanCalculationDuration) {
				return utils.NewInvalidError("threshold_configs dynamic_mean_calculation_duration", "DynamicMeanCalculationDuration must be present")
			}
			if HasValue(config.DynamicDuration) {
				return utils.NewInvalidError("threshold_configs dynamic_duration", "DynamicDuration must be present")
			}
			if HasValue(config.DynamicPercentageExcedingMeanAllowed) || HasValue(config.DynamicPercentageExceedingMeanAllowed) {
				return utils.NewInvalidError("threshold_configs dynamic_percentage_exceeding_mean_allowed", "dynamic_percentage_exceeding_mean_allowed is not supported for enumeration rules")
			}
		}
	}
	return nil
}
