package resources

import (
	"context"
	"fmt"
	"strings"

	"github.com/Khan/genqlient/graphql"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/traceableai/terraform-provider-traceable/internal/generated"
	"github.com/traceableai/terraform-provider-traceable/internal/models"
	"github.com/traceableai/terraform-provider-traceable/internal/schemas"
	"github.com/traceableai/terraform-provider-traceable/internal/utils"
)

type CustomSignatureResource struct {
	client *graphql.Client
}

func NewCustomSignatureResource() resource.Resource {
	return &CustomSignatureResource{}
}

func (r *CustomSignatureResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *CustomSignatureResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_custom_signature"
}

func (r *CustomSignatureResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.CustomSignatureResourceSchema()
}

func (r *CustomSignatureResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Info(ctx, "Entering Create Block")
	var data *models.CustomSignatureModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input, err := convertCustomSignatureModelToCreateInput(ctx, data)
	if input == nil || err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return
	}

	id, err := getCustomSignatureId(input.Name, ctx, *r.client)
	if err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return
	}

	if id != "" {
		resp.Diagnostics.AddError("Resource already exists",
			fmt.Sprintf("%s custom signature already exists, please try with a different name or import it", input.Name))
		return
	}

	signature, err := generated.CreateCustomSignature(ctx, *r.client, *input)
	if err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return
	}

	data.Id = types.StringValue(signature.CreateCustomSignatureRule.Id)
	created := &signature.CreateCustomSignatureRule.CustomSignatureFields
	// The create mutation ignores disabled=true; apply it with an update.
	if data.Disabled.ValueBool() && (created.Disabled == nil || !*created.Disabled) {
		updateInput, err := convertCustomSignatureModelToUpdateInput(ctx, data, data.Id.ValueString())
		if err != nil {
			utils.AddError(ctx, &resp.Diagnostics, err)
			return
		}
		updated, err := generated.UpdateCustomSignature(ctx, *r.client, *updateInput)
		if err != nil {
			utils.AddError(ctx, &resp.Diagnostics, err)
			return
		}
		created = &updated.UpdateCustomSignatureRule.CustomSignatureFields
	}
	// The create response has no auditDetails; read the rule back so
	// created_at/created_by are set now instead of on the next refresh.
	if created.AuditDetails == nil {
		if fetched, err := getCustomSignatureRule(data.Id.ValueString(), ctx, *r.client); err == nil && fetched != nil {
			created = fetched
		}
	}
	setCustomSignatureComputedFields(data, created)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Info(ctx, "Exiting Create Block")
}

func (r *CustomSignatureResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *models.CustomSignatureModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	response, err := getCustomSignatureRule(data.Id.ValueString(), ctx, *r.client)
	if err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	if response == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	updatedData, err := convertCustomSignatureFieldsToModel(ctx, response)

	if err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	// The API normalizes durations (PT60S comes back as PT1M). Keep the
	// configured spelling when it means the same, otherwise every plan diffs.
	if HasValue(data.Action.Duration) && HasValue(updatedData.Action.Duration) {
		prev, errPrev := utils.ConvertDurationToSeconds(data.Action.Duration.ValueString())
		cur, errCur := utils.ConvertDurationToSeconds(updatedData.Action.Duration.ValueString())
		if errPrev == nil && errCur == nil && prev == cur {
			updatedData.Action.Duration = data.Action.Duration
		}
	}
	// Same for custom_sec_rule: the API trims and reformats whitespace.
	if prev, cur := data.PayloadCriteria.CustomSecRule, updatedData.PayloadCriteria.CustomSecRule; HasValue(prev) && HasValue(cur) &&
		strings.TrimSpace(utils.EscapeString(prev.ValueString())) == strings.TrimSpace(utils.EscapeString(cur.ValueString())) {
		updatedData.PayloadCriteria.CustomSecRule = prev
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &updatedData)...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *CustomSignatureResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *models.CustomSignatureModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var dataState *models.CustomSignatureModel
	resp.Diagnostics.Append(req.State.Get(ctx, &dataState)...)

	if resp.Diagnostics.HasError() {
		return
	}
	
	
	input, err := convertCustomSignatureModelToUpdateInput(ctx, data, dataState.Id.ValueString())
	if err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return
	}

	resp1, err2 := generated.UpdateCustomSignature(ctx, *r.client, *input)
	if err2 != nil {
		utils.AddError(ctx, &resp.Diagnostics, err2)
		return
	}
	data.Id = types.StringValue(resp1.UpdateCustomSignatureRule.Id)
	setCustomSignatureComputedFields(data, &resp1.UpdateCustomSignatureRule.CustomSignatureFields)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *CustomSignatureResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *models.CustomSignatureModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, err := generated.DeleteCustomSignature(ctx, *r.client, generated.InputCustomSignatureRuleDelete{Id: data.Id.ValueString()})
	if err != nil {
		resp.Diagnostics.AddError("Error deleting custom signature", err.Error())
		return
	}

	resp.State.RemoveResource(ctx)
}

func getCustomSignatureRule(id string, ctx context.Context, r graphql.Client) (*generated.CustomSignatureFields, error) {
	customSignatureFeilds := generated.CustomSignatureFields{}
	filter := &generated.InputCustomSignatureRulesFilter{}
	response, err := generated.GetCustomSignature(ctx, r, *filter)
	if err != nil {
		return nil, err
	}

	for _, rule := range response.CustomSignatureRules.Results {
		if rule.Id == id {
			customSignatureFeilds = rule.CustomSignatureFields
			return &customSignatureFeilds, nil
		}
	}

	return nil, nil
}

func convertCustomSignatureFieldsToModel(ctx context.Context, data *generated.CustomSignatureFields) (*models.CustomSignatureModel, error) {
	customSignatureModel := models.CustomSignatureModel{}
	if data.Id != "" {
		customSignatureModel.Id = types.StringValue(data.Id)
	}
	if data.Name != "" {
		customSignatureModel.Name = types.StringValue(data.Name)
	}
	if data.Description != "" {
		customSignatureModel.Description = types.StringValue(data.Description)
	}
	if data.RuleScope != nil && data.RuleScope.EnvironmentScope != nil {
		environments, err := utils.ConvertStringPtrToTerraformSet(data.RuleScope.EnvironmentScope.EnvironmentIds)
		if err != nil {
			return nil, err
		}
		customSignatureModel.Environments = environments
		tflog.Trace(ctx, "custom sig test", map[string]interface{}{
			"environments": environments,
		})

	} else {
		customSignatureModel.Environments = types.SetNull(types.StringType)
	}
	if data.Disabled != nil {
		customSignatureModel.Disabled = types.BoolValue(*data.Disabled)
	} else {
		customSignatureModel.Disabled = types.BoolValue(false)
	}
	payload, err := flattenPayloadCriteria(ctx, &data.RuleDefinition.ClauseGroup)
	if err != nil {
		return nil, err
	}
	customSignatureModel.PayloadCriteria = *payload
	labels := []models.LabelModel{}
	for _, label := range data.RuleDefinition.GetLabels() {
		if label != nil {
			labels = append(labels, models.LabelModel{Key: types.StringValue(label.GetKey()), Value: types.StringValue(label.GetValue())})
		}
	}
	if customSignatureModel.Labels, err = setFromModels(ctx, labelObjectType, labels); err != nil {
		return nil, err
	}
	headerInjections := []models.HeaderInjectionModel{}
	for _, effect := range data.RuleEffect.GetEffects() {
		if effect == nil {
			continue
		}
		for _, modification := range effect.AgentEffect.GetAgentModifications() {
			if modification == nil || modification.GetAgentModificationType() != generated.CustomSignatureRuleAgentModificationTypeHeaderInjection {
				continue
			}
			injection := modification.GetHeaderInjection()
			headerInjections = append(headerInjections, models.HeaderInjectionModel{
				Key:            types.StringValue(injection.GetKey()),
				Value:          types.StringValue(injection.GetValue()),
				HeaderCategory: types.StringValue(string(injection.GetHeaderCategory())),
			})
		}
	}
	if customSignatureModel.Action.HeaderInjections, err = setFromModels(ctx, headerInjectionObjectType, headerInjections); err != nil {
		return nil, err
	}
	customSignatureModel.Action.EvaluationPoints = setFromEnums(data.RuleEffect.GetRuleEvaluationPoints())
	ruleEffect := data.RuleEffect
	if ruleEffect.GetEventSeverity() != nil {
		eventSev := types.StringValue(string(*ruleEffect.GetEventSeverity()))
		customSignatureModel.Action.EventSeverity = eventSev
	} else {
		customSignatureModel.Action.EventSeverity = types.StringNull()
	}
	eventType := types.StringValue(string(ruleEffect.GetEventType()))
	customSignatureModel.Action.ActionType = eventType
	if data.GetBlockingExpirationDuration() != nil {
		duration := types.StringValue(string(*data.GetBlockingExpirationDuration()))
		customSignatureModel.Action.Duration = duration
	} else {
		customSignatureModel.Action.Duration = types.StringNull()
	}
	setCustomSignatureComputedFields(&customSignatureModel, data)
	return &customSignatureModel, nil
}

func convertCustomSignatureModelToUpdateInput(ctx context.Context, data *models.CustomSignatureModel, id string) (*generated.InputCustomSignatureRuleUpdate, error) {
	input := generated.InputCustomSignatureRuleUpdate{}
	err := checkInputCondition(data)
	if err != nil {
		return nil, err
	}
	if id != "" {
		input.Id = id
	} else {
		return nil, fmt.Errorf("id can not be empty")
	}
	if HasValue(data.Name) {
		name := data.Name.ValueString()
		input.Name = name
	} else {
		return nil, utils.NewInvalidError("Name", "Name field must be present and must not be empty")
	}
	if HasValue(data.Description) {
		description := data.Description.ValueString()
		input.Description = description
	}
	if HasValue(data.Disabled) {
		disabled := data.Disabled.ValueBool()
		input.Disabled = &disabled
	}
	internal := false
	input.Internal = &internal
	scope, err := convertToCustomSignatureRuleConfigScope(data.Environments)
	if err != nil {
		return nil, err
	} else {
		input.RuleScope = scope
	}
	RuleDefinitionScope, err := convertToCustomSignatureRuleDefination(data)
	if err != nil {
		return nil, err
	} else {
		input.RuleDefinition = *RuleDefinitionScope
	}
	ruleEffect, err := convertToCustomSignatureRuleEffect(data)
	if err != nil {
		return nil, err
	} else {
		input.RuleEffect = *ruleEffect
	}
	if HasValue(data.Action.Duration) {
		duration := data.Action.Duration.ValueString()
		input.BlockingExpirationDuration = &duration
	}
	return &input, nil
}

func getCustomSignatureId(ruleName string, ctx context.Context, r graphql.Client) (string, error) {
	filter := &generated.InputCustomSignatureRulesFilter{}

	response, err := generated.GetCustomSignatureId(ctx, r, *filter)
	if err != nil {
		return "", err
	}
	for _, rule := range response.CustomSignatureRules.Results {
		if rule.Name == ruleName {
			return rule.GetId(), nil
		}
	}
	return "", nil
}

func convertCustomSignatureModelToCreateInput(ctx context.Context, data *models.CustomSignatureModel) (*generated.InputCustomSignatureRuleDescriptor, error) {
	errInInput := checkInputCondition(data)
	if errInInput != nil {
		return nil, errInInput
	}
	if data == nil {
		return nil, fmt.Errorf("data model is nil")
	}
	var input = generated.InputCustomSignatureRuleDescriptor{}
	if HasValue(data.Name) {
		name := data.Name.ValueString()
		input.Name = name
	} else {
		return nil, utils.NewInvalidError("Name", "Name field must be present and must not be empty")
	}
	if HasValue(data.Description) {
		description := data.Description.ValueString()
		input.Description = description
	}
	if HasValue(data.Disabled) {
		disabled := data.Disabled.ValueBool()
		input.Disabled = &disabled
	}
	internal := false
	input.Internal = &internal
	scope, err := convertToCustomSignatureRuleConfigScope(data.Environments)
	if err != nil {
		return nil, err
	} else {
		input.RuleScope = scope
	}
	RuleDefinitionScope, err := convertToCustomSignatureRuleDefination(data)
	if err != nil {
		return nil, err
	} else {
		input.RuleDefinition = *RuleDefinitionScope
	}
	ruleEffect, err := convertToCustomSignatureRuleEffect(data)
	if err != nil {
		return nil, err
	} else {
		input.RuleEffect = *ruleEffect
	}
	if HasValue(data.Action.Duration) {
		duration := data.Action.Duration.ValueString()
		input.BlockingExpirationDuration = &duration
	}
	return &input, nil
}

func convertToCustomSignatureRuleEffect(data *models.CustomSignatureModel) (*generated.InputCustomSignatureRuleEffect, error) {
	if !HasValue(data) {
		return nil, nil
	}
	eventType := data.Action.ActionType.ValueString()
	if _, isValidEventType := CustomSignatureRuleEventTypeMap[eventType]; !isValidEventType {
		return nil, utils.NewInvalidError("sources action_type", fmt.Sprintf(" %s Invalid action_type", eventType))
	}
	ruleEffect := &generated.InputCustomSignatureRuleEffect{
		Effects:   []*generated.InputCustomSignatureRuleEffectWithModification{},
		EventType: generated.CustomSignatureRuleEventType(eventType),
	}
	if HasValue(data.Action.EventSeverity) {
		eventSeverity := data.Action.EventSeverity.ValueString()
		ruleEventSeverity, isValidEventSev := CustomSignatureRuleEventSeverityMap[eventSeverity]
		if !isValidEventSev {
			return nil, utils.NewInvalidError("sources action_type event_severity", fmt.Sprintf(" %s Invalid event_severity", eventSeverity))
		}
		ruleEffect.EventSeverity = &ruleEventSeverity
	}
	if HasValue(data.Action.HeaderInjections) {
		var injections []*models.HeaderInjectionModel
		if err := utils.ConvertElementsSet(data.Action.HeaderInjections, &injections); err != nil {
			return nil, err
		}
		modifications := []*generated.InputCustomSignatureRuleAgentModification{}
		for _, injection := range injections {
			category, ok := CustomSignatureRuleMatchCategoryMap[injection.HeaderCategory.ValueString()]
			if !ok {
				return nil, utils.NewInvalidError("action header_injections header_category", fmt.Sprintf(" %s Invalid header_category", injection.HeaderCategory.ValueString()))
			}
			modifications = append(modifications, &generated.InputCustomSignatureRuleAgentModification{
				AgentModificationType: generated.CustomSignatureRuleAgentModificationTypeHeaderInjection,
				HeaderInjection: generated.InputCustomSignatureRuleHeaderInjection{
					HeaderCategory: category,
					Key:            injection.Key.ValueString(),
					Value:          injection.Value.ValueString(),
				},
			})
		}
		ruleEffect.Effects = append(ruleEffect.Effects, &generated.InputCustomSignatureRuleEffectWithModification{
			RuleEffectType: generated.CustomSignatureRuleEffectModificationTypeAgentEffect,
			AgentEffect:    generated.InputCustomSignatureRuleAgentEffect{AgentModifications: modifications},
		})
	}
	if HasValue(data.Action.EvaluationPoints) {
		points, err := enumsFromSet(data.Action.EvaluationPoints, CustomSignatureRuleEvaluationPointMap, "action evaluation_points")
		if err != nil {
			return nil, err
		}
		ruleEffect.RuleEvaluationPoints = points
	}
	return ruleEffect, nil
}

func convertToCustomSignatureRuleDefination(data *models.CustomSignatureModel) (*generated.InputCustomSignatureRuleDefinition, error) {
	if !HasValue(data) {
		return nil, nil
	}
	clauses, err := expandClauses(&data.PayloadCriteria.CustomSignatureClausesModel)
	if err != nil {
		return nil, err
	}
	if HasValue(data.PayloadCriteria.ClauseGroups) {
		var groups []*models.ClauseGroupModel
		if err := utils.ConvertElementsSet(data.PayloadCriteria.ClauseGroups, &groups); err != nil {
			return nil, err
		}
		for _, group := range groups {
			groupClauses, err := expandClauses(&group.CustomSignatureClausesModel)
			if err != nil {
				return nil, err
			}
			if len(groupClauses) == 0 {
				return nil, utils.NewInvalidError("clause_groups", "each clause group needs at least one clause")
			}
			operator, err := expandClauseOperator(group.ClauseOperator)
			if err != nil {
				return nil, err
			}
			clauses = append(clauses, &generated.InputCustomSignatureRuleClauseRequest{
				ClauseType:  generated.CustomSignatureRuleClauseTypeClauseGroup,
				ClauseGroup: &generated.InputCustomSignatureRuleClauseGroup{ClauseOperator: operator, Clauses: groupClauses},
			})
		}
	}
	operator, err := expandClauseOperator(data.PayloadCriteria.ClauseOperator)
	if err != nil {
		return nil, err
	}
	labels := []*generated.InputCustomSignatureRuleLabel{}
	if HasValue(data.Labels) {
		var labelModels []*models.LabelModel
		if err := utils.ConvertElementsSet(data.Labels, &labelModels); err != nil {
			return nil, err
		}
		for _, label := range labelModels {
			labels = append(labels, &generated.InputCustomSignatureRuleLabel{Key: label.Key.ValueString(), Value: label.Value.ValueString()})
		}
	}
	return &generated.InputCustomSignatureRuleDefinition{
		ClauseGroup: generated.InputCustomSignatureRuleClauseGroup{Clauses: clauses, ClauseOperator: operator},
		Labels:      labels,
	}, nil
}

// expandClauses turns one clause group's attributes (top-level payload_criteria
// or one clause_groups entry) into API clauses.
func expandClauses(c *models.CustomSignatureClausesModel) ([]*generated.InputCustomSignatureRuleClauseRequest, error) {
	var customSignatureRuleClauseRequest []*generated.InputCustomSignatureRuleClauseRequest
	if HasValue(c.RequestResponse) {
		var customSigReqRes []*models.RequestResponseModel
		err := utils.ConvertElementsSet(c.RequestResponse, &customSigReqRes)
		if err != nil {
			return nil, fmt.Errorf("failed to convert elements: %v", err)
		}
		for _, reqResp := range customSigReqRes {
			clause, err := expandRequestResponse(reqResp)
			if err != nil {
				return nil, err
			}
			customSignatureRuleClauseRequest = append(customSignatureRuleClauseRequest, clause)
		}
	}
	if HasValue(c.Attributes) {
		var customSigAttributes []*models.AttributeConditionModel
		err := utils.ConvertElementsSet(c.Attributes, &customSigAttributes)
		if err != nil {
			return nil, fmt.Errorf("failed to convert elements: %v", err)
		}
		for _, attr := range customSigAttributes {
			_, keyCondtionOperatorExist := CustomSignatureRuleMatchOperatorMap[attr.KeyConditionOperator.ValueString()]
			if !keyCondtionOperatorExist {
				return nil, utils.NewInvalidError("sources attributes key_condition_operator", fmt.Sprintf(" %s Invalid keyOperator", attr.KeyConditionOperator.ValueString()))
			}
			_, valCondtionOperatorExist := CustomSignatureRuleMatchOperatorMap[attr.ValueConditionOperator.ValueString()]
			if !valCondtionOperatorExist {
				return nil, utils.NewInvalidError("sources attributes value_condition_operator", fmt.Sprintf(" %s Invalid valueOperator", attr.ValueConditionOperator.ValueString()))
			}
			customSignatureRuleClauseRequest = append(customSignatureRuleClauseRequest, &generated.InputCustomSignatureRuleClauseRequest{
				ClauseType: generated.CustomSignatureRuleClauseTypeAttributeKeyValueExpression,
				AttributeKeyValueExpression: &generated.InputCustomSignatureRuleAttributeKeyValueExpression{
					KeyCondition: &generated.InputCustomSignatureStringMatchCondition{
						Operator: generated.CustomSignatureRuleMatchOperator(attr.KeyConditionOperator.ValueString()),
						Value:    attr.KeyConditionValue.ValueString(),
					},
					ValueCondition: &generated.InputCustomSignatureStringMatchCondition{
						Operator: generated.CustomSignatureRuleMatchOperator(attr.ValueConditionOperator.ValueString()),
						Value:    attr.ValueConditionValue.ValueString(),
					},
				},
			})
		}
	}
	if HasValue(c.CustomSecRule) {
		customSecRuleString := strings.TrimSpace(c.CustomSecRule.ValueString())
		customSignatureRuleClauseRequest = append(customSignatureRuleClauseRequest, &generated.InputCustomSignatureRuleClauseRequest{
			ClauseType:    generated.CustomSignatureRuleClauseTypeCustomSecRule,
			CustomSecRule: &generated.InputCustomSignatureSecRule{InputSecRuleString: &customSecRuleString},
		})
	}
	for _, expand := range []struct {
		set types.Set
		fn  func(types.Set) ([]*generated.InputCustomSignatureRuleClauseRequest, error)
	}{
		{c.EventConditions, expandEventConditions},
		{c.LhsRhsKeys, expandLhsRhsKeys},
		{c.RegionConditions, expandRegionConditions},
		{c.IpAddress, expandIpAddress},
		{c.IpType, expandIpType},
		{c.IpReputation, expandIpReputation},
		{c.IpConnectionType, expandIpConnectionType},
		{c.IpOrganisation, expandIpOrganisation},
		{c.IpAsn, expandIpAsn},
		{c.IpAbuseVelocity, expandIpAbuseVelocity},
		{c.UserId, expandUserId},
		{c.EmailDomain, expandEmailDomain},
		{c.UserAgent, expandUserAgent},
		{c.RequestScannerType, expandRequestScannerType},
		{c.Scope, expandScope},
	} {
		clauses, err := expand.fn(expand.set)
		if err != nil {
			return nil, err
		}
		customSignatureRuleClauseRequest = append(customSignatureRuleClauseRequest, clauses...)
	}
	return customSignatureRuleClauseRequest, nil
}

func expandRequestResponse(reqResp *models.RequestResponseModel) (*generated.InputCustomSignatureRuleClauseRequest, error) {
	// match_category is optional: the API allows it to be null.
	var matchCategory *generated.CustomSignatureRuleMatchCategory
	if HasValue(reqResp.MatchCategory) {
		category, isValidMatchCat := CustomSignatureRuleMatchCategoryMap[reqResp.MatchCategory.ValueString()]
		if !isValidMatchCat {
			return nil, utils.NewInvalidError("sources request_response match_category", fmt.Sprintf(" %s Invalid match_category", reqResp.MatchCategory.ValueString()))
		}
		matchCategory = &category
	}
	// With key_value_tag, match_key is a free-form header/parameter/cookie name.
	if _, isValidMatchKey := CustomSignatureRuleMatchKeyMap[reqResp.MatchKey.ValueString()]; !isValidMatchKey && !HasValue(reqResp.KeyValueTag) {
		return nil, utils.NewInvalidError("sources request_response match_key", fmt.Sprintf(" %s Invalid match_key", reqResp.MatchKey.ValueString()))
	}
	_, isValidValueMatchOp := CustomSignatureRuleMatchOperatorMap[reqResp.ValueMatchOperator.ValueString()]
	if !isValidValueMatchOp {
		return nil, utils.NewInvalidError("sources request_response value_match_operator", fmt.Sprintf(" %s Invalid value_match_operator", reqResp.ValueMatchOperator.ValueString()))
	}
	keyNotExists := reqResp.ValueMatchOperator.ValueString() == string(generated.CustomSignatureRuleMatchOperatorKeyNotExists)
	if keyNotExists && HasValue(reqResp.KeyValueTag) {
		return nil, utils.NewInvalidError("sources request_response value_match_operator", "KEY_NOT_EXISTS can not be used with key_value_tag")
	}
	if keyNotExists && HasValue(reqResp.MatchValue) {
		return nil, utils.NewInvalidError("sources request_response match_value", "match_value must be omitted when value_match_operator is KEY_NOT_EXISTS")
	}
	if !keyNotExists && !HasValue(reqResp.MatchValue) {
		return nil, utils.NewInvalidError("sources request_response match_value", "match_value is required unless value_match_operator is KEY_NOT_EXISTS")
	}
	valueMatchOperator := generated.CustomSignatureRuleMatchOperator(reqResp.ValueMatchOperator.ValueString())
	if HasValue(reqResp.KeyValueTag) && HasValue(reqResp.KeyMatchOperator) {
		if _, isValidKeyValTag := CustomSignatureKeyValuesExpressionMap[reqResp.KeyValueTag.ValueString()]; !isValidKeyValTag {
			return nil, utils.NewInvalidError("key_value_tag", fmt.Sprintf("%s not a valid key_value_tag", reqResp.KeyValueTag.ValueString()))
		}
		if _, ok := CustomSignatureRuleMatchOperatorMap[reqResp.KeyMatchOperator.ValueString()]; !ok {
			return nil, utils.NewInvalidError("sources request_response key_match_operator", fmt.Sprintf(" %s Invalid key_match_operator", reqResp.KeyMatchOperator.ValueString()))
		}
		return &generated.InputCustomSignatureRuleClauseRequest{
			ClauseType: generated.CustomSignatureRuleClauseTypeKeyValueExpression,
			KeyValueExpression: &generated.InputCustomSignatureRuleKeyValueExpression{
				KeyMatchOperator:   generated.CustomSignatureRuleMatchOperator(reqResp.KeyMatchOperator.ValueString()),
				KeyValueTag:        generated.CustomSignatureRuleKeyValueTag(reqResp.KeyValueTag.ValueString()),
				MatchCategory:      matchCategory,
				MatchKey:           reqResp.MatchKey.ValueString(),
				MatchValue:         reqResp.MatchValue.ValueString(),
				ValueMatchOperator: valueMatchOperator,
			},
		}, nil
	}
	if HasValue(reqResp.KeyValueTag) || HasValue(reqResp.KeyMatchOperator) {
		return nil, utils.NewInvalidError("key_value_tag or key_match_operator", "either both or none of them is required")
	}
	return &generated.InputCustomSignatureRuleClauseRequest{
		ClauseType: generated.CustomSignatureRuleClauseTypeMatchExpression,
		MatchExpression: &generated.InputCustomSignatureRuleMatchExpression{
			MatchCategory: matchCategory,
			MatchValue:    stringPtrIfSet(reqResp.MatchValue),
			MatchKey:      generated.CustomSignatureRuleMatchKey(reqResp.MatchKey.ValueString()),
			MatchOperator: &valueMatchOperator,
		},
	}, nil
}

func convertToCustomSignatureRuleConfigScope(environments types.Set) (*generated.InputCustomSignatureRuleScope, error) {
	if !HasValue(environments) {
		return nil, nil
	}

	var scope *generated.InputCustomSignatureRuleScope
	var envIds []*string
	for _, env := range environments.Elements() {
		if env, ok := env.(types.String); ok {
			env1 := env.ValueString()
			envIds = append(envIds, &env1)
		}
	}
	scope = &generated.InputCustomSignatureRuleScope{
		EnvironmentScope: &generated.InputCustomSignatureEnvironmentScope{
			EnvironmentIds: envIds,
		},
	}
	return scope, nil
}

func (r *CustomSignatureResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ruleName := req.ID
	id, err := getCustomSignatureId(ruleName, ctx, *r.client)
	if err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	if id == "" {
		resp.Diagnostics.AddError("Resource Not Found", fmt.Sprintf("%s rule of this name not found", ruleName))
		return
	}
	response, err := getCustomSignatureRule(id, ctx, *r.client)
	if err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	data, err := convertCustomSignatureFieldsToModel(ctx, response)

	if err != nil {
		utils.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func checkInputCondition(data *models.CustomSignatureModel) (error) {
	if data.Action.ActionType.ValueString() == "NORMAL_DETECTION" && HasValue(data.Action.Duration) {
		return utils.NewInvalidError("duration not required with action_type", fmt.Sprintf("duration not required with action_type %s", data.Action.ActionType.ValueString()))
	}
	if data.Action.ActionType.ValueString() == "TESTING_DETECTION" && HasValue(data.Action.Duration) {
		return utils.NewInvalidError("duration not required with action_type", fmt.Sprintf("duration not required with action_type %s", data.Action.ActionType.ValueString()))
	}
	if data.Action.ActionType.ValueString() == "ALLOW" && HasValue(data.Action.EventSeverity) {
		return utils.NewInvalidError("event_severity not required with action_type", fmt.Sprintf("event_severity not required with action_type %s", data.Action.ActionType.ValueString()))
	}
	if data.Action.ActionType.ValueString() == "TESTING_DETECTION" && HasValue(data.Action.EventSeverity) {
		return utils.NewInvalidError("event_severity not required with action_type", fmt.Sprintf("event_severity not required with action_type %s", data.Action.ActionType.ValueString()))
	}
	if data.Action.ActionType.ValueString() == "DETECTION_AND_BLOCKING" && !HasValue(data.Action.EventSeverity) {
		return utils.NewInvalidError("event_severity required with action_type", fmt.Sprintf("event_severity required with action_type %s", data.Action.ActionType.ValueString()))
	}
	if data.Action.ActionType.ValueString() == "NORMAL_DETECTION" && !HasValue(data.Action.EventSeverity) {
		return utils.NewInvalidError("event_severity required with action_type", fmt.Sprintf("event_severity required with action_type %s", data.Action.ActionType.ValueString()))
	}
	if !hasAttributeClauses(data) {
		return nil
	}
	if data.Action.ActionType.ValueString() == "ALLOW" {
		return utils.NewInvalidError("action_type", "action_type ALLOW is not valid with payload_criteria attributes")
	}
	if data.Action.ActionType.ValueString() == "DETECTION_AND_BLOCKING" {
		return utils.NewInvalidError("action_type", "action_type DETECTION_AND_BLOCKING is not valid with payload_criteria attributes")
	}
	return nil
}

// customSignatureClause is the generated read-side clause, shared by the
// top level and nested clause groups.
type customSignatureClause = generated.CustomSignatureClauseFields

// Object types are derived from the schema so they can not drift from it.
var (
	customSignatureSchema      = schemas.CustomSignatureResourceSchema()
	customSignaturePayloadType = customSignatureSchema.Attributes["payload_criteria"].GetType().(types.ObjectType)
	customSignatureActionType  = customSignatureSchema.Attributes["action"].GetType().(types.ObjectType)

	requestResponseObjectType    = setElemObjectType(customSignaturePayloadType, "request_response")
	attributeObjectType          = setElemObjectType(customSignaturePayloadType, "attributes")
	eventConditionObjectType     = setElemObjectType(customSignaturePayloadType, "event_conditions")
	systemDefinedEventObjectType = setElemObjectType(eventConditionObjectType, "system_defined_events")
	lhsRhsKeysObjectType         = setElemObjectType(customSignaturePayloadType, "lhs_rhs_keys")
	regionConditionObjectType    = setElemObjectType(customSignaturePayloadType, "region_conditions")
	regionIdentifierObjectType   = setElemObjectType(regionConditionObjectType, "identifiers")
	ipAddressObjectType          = setElemObjectType(customSignaturePayloadType, "ip_address")
	valuesObjectType             = setElemObjectType(customSignaturePayloadType, "ip_type")
	regexesObjectType            = setElemObjectType(customSignaturePayloadType, "ip_asn")
	valuesRegexesObjectType      = setElemObjectType(customSignaturePayloadType, "user_id")
	minSeverityObjectType        = setElemObjectType(customSignaturePayloadType, "ip_reputation")
	scopeObjectType              = setElemObjectType(customSignaturePayloadType, "scope")
	clauseGroupObjectType        = setElemObjectType(customSignaturePayloadType, "clause_groups")
	labelObjectType              = customSignatureSchema.Attributes["labels"].GetType().(types.SetType).ElemType.(types.ObjectType)
	headerInjectionObjectType    = setElemObjectType(customSignatureActionType, "header_injections")
)

func setElemObjectType(parent types.ObjectType, name string) types.ObjectType {
	return parent.AttrTypes[name].(types.SetType).ElemType.(types.ObjectType)
}

func stringPtrIfSet(v types.String) *string {
	if !HasValue(v) {
		return nil
	}
	s := v.ValueString()
	return &s
}

func stringOrNull(p *string) types.String {
	if p == nil || *p == "" {
		return types.StringNull()
	}
	return types.StringValue(*p)
}

func enumOrNull[T ~string](p *T) types.String {
	if p == nil || *p == "" {
		return types.StringNull()
	}
	return types.StringValue(string(*p))
}

// setCustomSignatureComputedFields copies the server-owned fields from an API
// response into the model, so Create/Update never leave them unknown.
func setCustomSignatureComputedFields(m *models.CustomSignatureModel, f *generated.CustomSignatureFields) {
	// created_* are planned from prior state (UseStateForUnknown). The update
	// mutation may omit auditDetails, so only overwrite them when the API sends
	// a value; otherwise keep the planned one (or null if it was unknown).
	var createdBy, createdAt *string
	if f.AuditDetails != nil && f.AuditDetails.CreationDetails != nil {
		createdBy, createdAt = f.AuditDetails.CreationDetails.CreatedBy, f.AuditDetails.CreationDetails.CreatedAt
	}
	m.CreatedBy = keepOrSet(m.CreatedBy, createdBy)
	m.CreatedAt = keepOrSet(m.CreatedAt, createdAt)
	m.BlockingExpirationTime = stringOrNull(f.BlockingExpirationTime)
	// evaluation_points is optional+computed: keep what the user set, fill
	// in the server default otherwise.
	if !HasValue(m.Action.EvaluationPoints) {
		m.Action.EvaluationPoints = setFromEnums(f.RuleEffect.GetRuleEvaluationPoints())
	}
}

// keepOrSet returns the API value if present, else the current known value,
// else null. Never returns unknown.
func keepOrSet(current types.String, fromAPI *string) types.String {
	if fromAPI != nil && *fromAPI != "" {
		return types.StringValue(*fromAPI)
	}
	if current.IsUnknown() {
		return types.StringNull()
	}
	return current
}

func validMatchOperator(field string, op string) (generated.CustomSignatureRuleMatchOperator, error) {
	operator, ok := CustomSignatureRuleMatchOperatorMap[op]
	if !ok {
		return "", utils.NewInvalidError(field, fmt.Sprintf(" %s Invalid operator", op))
	}
	return operator, nil
}

// ---- EVENT_CONDITION ----

func expandEventConditions(set types.Set) ([]*generated.InputCustomSignatureRuleClauseRequest, error) {
	if !HasValue(set) {
		return nil, nil
	}
	var conditions []*models.EventConditionModel
	if err := utils.ConvertElementsSet(set, &conditions); err != nil {
		return nil, err
	}
	var clauses []*generated.InputCustomSignatureRuleClauseRequest
	for _, condition := range conditions {
		var events []*models.SystemDefinedEventModel
		if HasValue(condition.SystemDefinedEvents) {
			if err := utils.ConvertElementsSet(condition.SystemDefinedEvents, &events); err != nil {
				return nil, err
			}
		}
		if len(events) == 0 {
			return nil, utils.NewInvalidError("event_conditions system_defined_events", "at least one system_defined_events entry is required")
		}
		inputEvents := []*generated.InputCustomSignatureRuleSystemDefinedEvent{}
		for _, event := range events {
			inputEvent, err := expandSystemDefinedEvent(event)
			if err != nil {
				return nil, err
			}
			inputEvents = append(inputEvents, inputEvent)
		}
		clauses = append(clauses, &generated.InputCustomSignatureRuleClauseRequest{
			ClauseType:     generated.CustomSignatureRuleClauseTypeEventCondition,
			EventCondition: &generated.InputCustomSignatureRuleEventCondition{SystemDefinedEvents: inputEvents},
		})
	}
	return clauses, nil
}

func expandSystemDefinedEvent(event *models.SystemDefinedEventModel) (*generated.InputCustomSignatureRuleSystemDefinedEvent, error) {
	family, ok := CustomSignatureSystemDefinedEventFamilyMap[event.EventFamily.ValueString()]
	if !ok {
		return nil, utils.NewInvalidError("system_defined_events event_family", fmt.Sprintf(" %s Invalid event_family", event.EventFamily.ValueString()))
	}
	typeIdType, ok := CustomSignatureSystemDefinedEventTypeIdTypeMap[event.TypeIdType.ValueString()]
	if !ok {
		return nil, utils.NewInvalidError("system_defined_events type_id_type", fmt.Sprintf(" %s Invalid type_id_type", event.TypeIdType.ValueString()))
	}
	if typeIdType == generated.CustomSignatureRuleSystemDefinedEventTypeIdTypeType && !HasValue(event.EventTypeId) {
		return nil, utils.NewInvalidError("system_defined_events event_type_id", "event_type_id is required when type_id_type is TYPE")
	}
	if typeIdType == generated.CustomSignatureRuleSystemDefinedEventTypeIdTypeSubType && !HasValue(event.EventSubTypeId) {
		return nil, utils.NewInvalidError("system_defined_events event_sub_type_id", "event_sub_type_id is required when type_id_type is SUB_TYPE")
	}
	return &generated.InputCustomSignatureRuleSystemDefinedEvent{
		SystemDefinedEventFamily: family,
		TypeId: generated.InputCustomSignatureRuleSystemDefinedEventTypeId{
			TypeIdType:     typeIdType,
			EventTypeId:    stringPtrIfSet(event.EventTypeId),
			EventSubTypeId: stringPtrIfSet(event.EventSubTypeId),
		},
	}, nil
}

func flattenEventCondition(ctx context.Context, clause *customSignatureClause) (models.EventConditionModel, error) {
	events := []models.SystemDefinedEventModel{}
	if condition := clause.GetEventCondition(); condition != nil {
		for _, event := range condition.GetSystemDefinedEvents() {
			if event == nil {
				continue
			}
			typeId := event.GetTypeId()
			events = append(events, models.SystemDefinedEventModel{
				EventFamily:    types.StringValue(string(event.GetSystemDefinedEventFamily())),
				TypeIdType:     types.StringValue(string(typeId.GetTypeIdType())),
				EventTypeId:    stringOrNull(typeId.GetEventTypeId()),
				EventSubTypeId: stringOrNull(typeId.GetEventSubTypeId()),
			})
		}
	}
	set, diags := types.SetValueFrom(ctx, systemDefinedEventObjectType, events)
	if diags.HasError() {
		return models.EventConditionModel{}, fmt.Errorf("event condition conversion failed")
	}
	return models.EventConditionModel{SystemDefinedEvents: set}, nil
}

// ---- LHS_RHS_KEYS_EXPRESSION ----

func expandLhsRhsKeys(set types.Set) ([]*generated.InputCustomSignatureRuleClauseRequest, error) {
	if !HasValue(set) {
		return nil, nil
	}
	var expressions []*models.LhsRhsKeysModel
	if err := utils.ConvertElementsSet(set, &expressions); err != nil {
		return nil, err
	}
	var clauses []*generated.InputCustomSignatureRuleClauseRequest
	for _, expr := range expressions {
		operator, err := validMatchOperator("lhs_rhs_keys match_operator", expr.MatchOperator.ValueString())
		if err != nil {
			return nil, err
		}
		input := &generated.InputCustomSignatureRuleLhsRhsKeysExpression{MatchOperator: operator}
		hasKey := expr.KeyLhs != nil || expr.KeyRhs != nil
		hasAttribute := expr.AttributeLhs != nil || expr.AttributeRhs != nil
		switch {
		case hasKey && hasAttribute:
			return nil, utils.NewInvalidError("lhs_rhs_keys", "set either key_lhs/key_rhs or attribute_lhs/attribute_rhs, not both")
		case hasKey:
			if expr.KeyLhs == nil || expr.KeyRhs == nil {
				return nil, utils.NewInvalidError("lhs_rhs_keys", "key_lhs and key_rhs must be set together")
			}
			if input.KeyLhsExpression, err = expandKeyMatchExpr("lhs_rhs_keys key_lhs", expr.KeyLhs); err != nil {
				return nil, err
			}
			if input.KeyRhsExpression, err = expandKeyMatchExpr("lhs_rhs_keys key_rhs", expr.KeyRhs); err != nil {
				return nil, err
			}
		case hasAttribute:
			if expr.AttributeLhs == nil || expr.AttributeRhs == nil {
				return nil, utils.NewInvalidError("lhs_rhs_keys", "attribute_lhs and attribute_rhs must be set together")
			}
			if input.AttributeLhsExpression, err = expandStringMatchCond("lhs_rhs_keys attribute_lhs", expr.AttributeLhs); err != nil {
				return nil, err
			}
			if input.AttributeRhsExpression, err = expandStringMatchCond("lhs_rhs_keys attribute_rhs", expr.AttributeRhs); err != nil {
				return nil, err
			}
		default:
			return nil, utils.NewInvalidError("lhs_rhs_keys", "either key_lhs/key_rhs or attribute_lhs/attribute_rhs is required")
		}
		clauses = append(clauses, &generated.InputCustomSignatureRuleClauseRequest{
			ClauseType:           generated.CustomSignatureRuleClauseTypeLhsRhsKeysExpression,
			LhsRhsKeysExpression: input,
		})
	}
	return clauses, nil
}

func expandKeyMatchExpr(field string, m *models.KeyMatchExprModel) (*generated.InputCustomSignatureRuleMatchExpression, error) {
	matchKey, ok := CustomSignatureRuleMatchKeyMap[m.MatchKey.ValueString()]
	if !ok {
		return nil, utils.NewInvalidError(field+" match_key", fmt.Sprintf(" %s Invalid match_key", m.MatchKey.ValueString()))
	}
	expr := &generated.InputCustomSignatureRuleMatchExpression{MatchKey: matchKey, MatchValue: stringPtrIfSet(m.MatchValue)}
	if HasValue(m.MatchCategory) {
		category, ok := CustomSignatureRuleMatchCategoryMap[m.MatchCategory.ValueString()]
		if !ok {
			return nil, utils.NewInvalidError(field+" match_category", fmt.Sprintf(" %s Invalid match_category", m.MatchCategory.ValueString()))
		}
		expr.MatchCategory = &category
	}
	if HasValue(m.MatchOperator) {
		operator, err := validMatchOperator(field+" match_operator", m.MatchOperator.ValueString())
		if err != nil {
			return nil, err
		}
		expr.MatchOperator = &operator
	}
	return expr, nil
}

func expandStringMatchCond(field string, m *models.StringMatchCondModel) (*generated.InputCustomSignatureStringMatchCondition, error) {
	operator, err := validMatchOperator(field+" operator", m.Operator.ValueString())
	if err != nil {
		return nil, err
	}
	return &generated.InputCustomSignatureStringMatchCondition{Operator: operator, Value: m.Value.ValueString()}, nil
}

func flattenKeyMatchExpr(f *generated.CustomSignatureMatchExpressionFields) *models.KeyMatchExprModel {
	return &models.KeyMatchExprModel{
		MatchCategory: enumOrNull(f.MatchCategory),
		MatchKey:      types.StringValue(string(f.MatchKey)),
		MatchOperator: enumOrNull(f.MatchOperator),
		MatchValue:    stringOrNull(f.MatchValue),
	}
}

func flattenLhsRhsKeys(clause *customSignatureClause) models.LhsRhsKeysModel {
	result := models.LhsRhsKeysModel{MatchOperator: types.StringNull()}
	expr := clause.GetLhsRhsKeysExpression()
	if expr == nil {
		return result
	}
	result.MatchOperator = types.StringValue(string(expr.GetMatchOperator()))
	// Prefer the current fields; fall back to the deprecated lhs/rhsKeyExpression.
	if lhs := expr.GetKeyLhsExpression(); lhs != nil {
		result.KeyLhs = flattenKeyMatchExpr(&lhs.CustomSignatureMatchExpressionFields)
	} else if lhs := expr.GetLhsKeyExpression(); lhs != nil {
		result.KeyLhs = flattenKeyMatchExpr(&lhs.CustomSignatureMatchExpressionFields)
	}
	if rhs := expr.GetKeyRhsExpression(); rhs != nil {
		result.KeyRhs = flattenKeyMatchExpr(&rhs.CustomSignatureMatchExpressionFields)
	} else if rhs := expr.GetRhsKeyExpression(); rhs != nil {
		result.KeyRhs = flattenKeyMatchExpr(&rhs.CustomSignatureMatchExpressionFields)
	}
	if lhs := expr.GetAttributeLhsExpression(); lhs != nil {
		result.AttributeLhs = &models.StringMatchCondModel{Operator: types.StringValue(string(lhs.GetOperator())), Value: types.StringValue(lhs.GetValue())}
	}
	if rhs := expr.GetAttributeRhsExpression(); rhs != nil {
		result.AttributeRhs = &models.StringMatchCondModel{Operator: types.StringValue(string(rhs.GetOperator())), Value: types.StringValue(rhs.GetValue())}
	}
	return result
}

// ---- REGION_EXPRESSION ----

func expandRegionConditions(set types.Set) ([]*generated.InputCustomSignatureRuleClauseRequest, error) {
	if !HasValue(set) {
		return nil, nil
	}
	var conditions []*models.RegionConditionModel
	if err := utils.ConvertElementsSet(set, &conditions); err != nil {
		return nil, err
	}
	var clauses []*generated.InputCustomSignatureRuleClauseRequest
	for _, condition := range conditions {
		var identifiers []*models.RegionIdentifierModel
		if HasValue(condition.Identifiers) {
			if err := utils.ConvertElementsSet(condition.Identifiers, &identifiers); err != nil {
				return nil, err
			}
		}
		if len(identifiers) == 0 {
			return nil, utils.NewInvalidError("region_conditions identifiers", "at least one identifiers entry is required")
		}
		inputIdentifiers := []*generated.InputCustomSignatureRuleRegionIdentifier{}
		for _, identifier := range identifiers {
			inputIdentifier, err := expandRegionIdentifier(identifier)
			if err != nil {
				return nil, err
			}
			inputIdentifiers = append(inputIdentifiers, inputIdentifier)
		}
		exclude := condition.Exclude.ValueBool()
		clauses = append(clauses, &generated.InputCustomSignatureRuleClauseRequest{
			ClauseType: generated.CustomSignatureRuleClauseTypeRegionExpression,
			RegionExpression: &generated.InputCustomSignatureRuleRegionExpression{
				Exclude:           &exclude,
				RegionIdentifiers: inputIdentifiers,
			},
		})
	}
	return clauses, nil
}

func expandRegionIdentifier(m *models.RegionIdentifierModel) (*generated.InputCustomSignatureRuleRegionIdentifier, error) {
	identifierType, ok := CustomSignatureRegionIdentifierTypeMap[m.Type.ValueString()]
	if !ok {
		return nil, utils.NewInvalidError("region_conditions identifiers type", fmt.Sprintf(" %s Invalid type", m.Type.ValueString()))
	}
	hasState := HasValue(m.StateName) || HasValue(m.StateNameRegex)
	hasCity := HasValue(m.CityName) || HasValue(m.CityNameRegex)
	var country *generated.InputCustomSignatureRuleCountryRegionIdentifier
	if HasValue(m.CountryIsoCode) {
		country = &generated.InputCustomSignatureRuleCountryRegionIdentifier{IsoCode: m.CountryIsoCode.ValueString()}
	}
	state := func() *generated.InputCustomSignatureRuleStateRegionIdentifier {
		return &generated.InputCustomSignatureRuleStateRegionIdentifier{
			Name:      stringPtrIfSet(m.StateName),
			NameRegex: stringPtrIfSet(m.StateNameRegex),
			Country:   country,
		}
	}
	identifier := &generated.InputCustomSignatureRuleRegionIdentifier{RegionIdentifierType: &identifierType}
	switch identifierType {
	case generated.CustomSignatureRuleRegionIdentifierTypeCountry:
		if country == nil {
			return nil, utils.NewInvalidError("region_conditions identifiers", "country_iso_code is required when type is COUNTRY")
		}
		if hasState || hasCity {
			return nil, utils.NewInvalidError("region_conditions identifiers", "state_* and city_* are not allowed when type is COUNTRY")
		}
		identifier.CountryRegionIdentifier = country
		// countryIsoCode is the legacy field; older backends still require it.
		identifier.CountryIsoCode = &country.IsoCode
	case generated.CustomSignatureRuleRegionIdentifierTypeState:
		if !hasState {
			return nil, utils.NewInvalidError("region_conditions identifiers", "state_name or state_name_regex is required when type is STATE")
		}
		if hasCity {
			return nil, utils.NewInvalidError("region_conditions identifiers", "city_* is not allowed when type is STATE")
		}
		identifier.StateRegionIdentifier = state()
	case generated.CustomSignatureRuleRegionIdentifierTypeCity:
		if !hasCity {
			return nil, utils.NewInvalidError("region_conditions identifiers", "city_name or city_name_regex is required when type is CITY")
		}
		city := &generated.InputCustomSignatureRuleCityRegionIdentifier{
			Name:      stringPtrIfSet(m.CityName),
			NameRegex: stringPtrIfSet(m.CityNameRegex),
		}
		if hasState || country != nil {
			city.State = state()
		}
		identifier.CityRegionIdentifier = city
	}
	return identifier, nil
}

func flattenRegionCondition(ctx context.Context, clause *customSignatureClause) (models.RegionConditionModel, error) {
	result := models.RegionConditionModel{Exclude: types.BoolValue(false)}
	identifiers := []models.RegionIdentifierModel{}
	if expr := clause.GetRegionExpression(); expr != nil {
		if expr.GetExclude() != nil {
			result.Exclude = types.BoolValue(*expr.GetExclude())
		}
		for _, id := range expr.GetRegionIdentifiers() {
			if id == nil {
				continue
			}
			m := models.RegionIdentifierModel{
				CountryIsoCode: types.StringNull(), StateName: types.StringNull(), StateNameRegex: types.StringNull(),
				CityName: types.StringNull(), CityNameRegex: types.StringNull(),
			}
			identifierType := generated.CustomSignatureRuleRegionIdentifierTypeCountry
			if id.GetRegionIdentifierType() != nil {
				identifierType = *id.GetRegionIdentifierType()
			}
			m.Type = types.StringValue(string(identifierType))
			switch identifierType {
			case generated.CustomSignatureRuleRegionIdentifierTypeCountry:
				if c := id.GetCountryRegionIdentifier(); c != nil {
					m.CountryIsoCode = types.StringValue(c.GetIsoCode())
				} else {
					m.CountryIsoCode = stringOrNull(id.GetCountryIsoCode())
				}
			case generated.CustomSignatureRuleRegionIdentifierTypeState:
				if s := id.GetStateRegionIdentifier(); s != nil {
					m.StateName, m.StateNameRegex = stringOrNull(s.GetName()), stringOrNull(s.GetNameRegex())
					if s.GetCountry() != nil {
						m.CountryIsoCode = types.StringValue(s.GetCountry().GetIsoCode())
					}
				}
			case generated.CustomSignatureRuleRegionIdentifierTypeCity:
				if c := id.GetCityRegionIdentifier(); c != nil {
					m.CityName, m.CityNameRegex = stringOrNull(c.GetName()), stringOrNull(c.GetNameRegex())
					if s := c.GetState(); s != nil {
						m.StateName, m.StateNameRegex = stringOrNull(s.GetName()), stringOrNull(s.GetNameRegex())
						if s.GetCountry() != nil {
							m.CountryIsoCode = types.StringValue(s.GetCountry().GetIsoCode())
						}
					}
				}
			}
			identifiers = append(identifiers, m)
		}
	}
	set, diags := types.SetValueFrom(ctx, regionIdentifierObjectType, identifiers)
	if diags.HasError() {
		return models.RegionConditionModel{}, fmt.Errorf("region condition conversion failed")
	}
	result.Identifiers = set
	return result, nil
}

func setFromModels[T any](ctx context.Context, objectType types.ObjectType, items []T) (types.Set, error) {
	if len(items) == 0 {
		return types.SetNull(objectType), nil
	}
	set, diags := types.SetValueFrom(ctx, objectType, items)
	if diags.HasError() {
		return types.SetNull(objectType), fmt.Errorf("conversion to set failed: %v", diags)
	}
	return set, nil
}

// ---- clause groups / operator ----

func expandClauseOperator(v types.String) (generated.CustomSignatureRuleClauseOperator, error) {
	if !HasValue(v) {
		return generated.CustomSignatureRuleClauseOperatorAnd, nil
	}
	operator, ok := CustomSignatureRuleClauseOperatorMap[v.ValueString()]
	if !ok {
		return "", utils.NewInvalidError("clause_operator", fmt.Sprintf(" %s Invalid clause_operator", v.ValueString()))
	}
	return operator, nil
}

func hasAttributeClauses(data *models.CustomSignatureModel) bool {
	if HasValue(data.PayloadCriteria.Attributes) {
		return true
	}
	var groups []*models.ClauseGroupModel
	if HasValue(data.PayloadCriteria.ClauseGroups) && utils.ConvertElementsSet(data.PayloadCriteria.ClauseGroups, &groups) == nil {
		for _, group := range groups {
			if HasValue(group.Attributes) {
				return true
			}
		}
	}
	return false
}

func flattenPayloadCriteria(ctx context.Context, group *generated.CustomSignatureFieldsRuleDefinitionCustomSignatureRuleDefinitionClauseGroupCustomSignatureRuleClauseGroup) (*models.PayloadCriteriaModel, error) {
	topLevel := make([]*customSignatureClause, 0, len(group.Clauses))
	groups := []models.ClauseGroupModel{}
	for _, clause := range group.Clauses {
		if clause == nil {
			continue
		}
		if clause.GetClauseType() == generated.CustomSignatureRuleClauseTypeClauseGroup {
			nested := clause.ClauseGroup
			if nested == nil {
				continue
			}
			nestedClauses := make([]*customSignatureClause, 0, len(nested.Clauses))
			for _, c := range nested.Clauses {
				if c == nil {
					continue
				}
				if c.GetClauseType() == generated.CustomSignatureRuleClauseTypeClauseGroup {
					return nil, fmt.Errorf("custom signature has clause groups nested more than one level deep, which this provider does not support")
				}
				nestedClauses = append(nestedClauses, &c.CustomSignatureClauseFields)
			}
			clauses, err := flattenClauses(ctx, nestedClauses)
			if err != nil {
				return nil, err
			}
			groups = append(groups, models.ClauseGroupModel{
				ClauseOperator:              types.StringValue(string(nested.ClauseOperator)),
				CustomSignatureClausesModel: *clauses,
			})
			continue
		}
		topLevel = append(topLevel, &clause.CustomSignatureClauseFields)
	}
	clauses, err := flattenClauses(ctx, topLevel)
	if err != nil {
		return nil, err
	}
	operator := string(group.ClauseOperator)
	if operator == "" {
		operator = string(generated.CustomSignatureRuleClauseOperatorAnd)
	}
	result := &models.PayloadCriteriaModel{
		ClauseOperator:              types.StringValue(operator),
		CustomSignatureClausesModel: *clauses,
	}
	if result.ClauseGroups, err = setFromModels(ctx, clauseGroupObjectType, groups); err != nil {
		return nil, err
	}
	return result, nil
}

// flattenClauses maps API clauses onto one clause-group model. Clause types
// the provider can not represent are an error rather than silently dropped,
// so an apply can never delete them.
func flattenClauses(ctx context.Context, clauses []*customSignatureClause) (*models.CustomSignatureClausesModel, error) {
	requestResponse := []models.RequestResponseModel{}
	attributes := []models.AttributeConditionModel{}
	eventConditions := []models.EventConditionModel{}
	lhsRhsKeys := []models.LhsRhsKeysModel{}
	regions := []models.RegionConditionModel{}
	ipAddresses := []models.IpAddressConditionModel{}
	ipTypes, ipConnectionTypes, scannerTypes := []models.ValuesConditionModel{}, []models.ValuesConditionModel{}, []models.ValuesConditionModel{}
	ipOrganisations, ipAsns := []models.RegexesConditionModel{}, []models.RegexesConditionModel{}
	userIds, emailDomains, userAgents := []models.ValuesRegexesConditionModel{}, []models.ValuesRegexesConditionModel{}, []models.ValuesRegexesConditionModel{}
	ipReputations, ipAbuseVelocities := []models.MinSeverityConditionModel{}, []models.MinSeverityConditionModel{}
	scopes := []models.ScopeConditionModel{}
	result := &models.CustomSignatureClausesModel{CustomSecRule: types.StringNull()}

	for _, clause := range clauses {
		switch clause.GetClauseType() {
		case generated.CustomSignatureRuleClauseTypeKeyValueExpression:
			expr := clause.GetKeyValueExpression()
			if expr == nil {
				continue
			}
			requestResponse = append(requestResponse, models.RequestResponseModel{
				MatchCategory:      enumOrNull(expr.GetMatchCategory()),
				MatchKey:           types.StringValue(expr.GetMatchKey()),
				ValueMatchOperator: types.StringValue(string(expr.GetValueMatchOperator())),
				MatchValue:         types.StringValue(expr.GetMatchValue()),
				KeyValueTag:        types.StringValue(string(expr.GetKeyValueTag())),
				KeyMatchOperator:   types.StringValue(string(expr.GetKeyMatchOperator())),
			})
		case generated.CustomSignatureRuleClauseTypeMatchExpression:
			expr := clause.GetMatchExpression()
			if expr == nil {
				continue
			}
			requestResponse = append(requestResponse, models.RequestResponseModel{
				MatchCategory:      enumOrNull(expr.GetMatchCategory()),
				MatchKey:           types.StringValue(string(expr.GetMatchKey())),
				ValueMatchOperator: enumOrNull(expr.GetMatchOperator()),
				MatchValue:         stringOrNull(expr.GetMatchValue()), // nil for KEY_NOT_EXISTS
				KeyValueTag:        types.StringNull(),
				KeyMatchOperator:   types.StringNull(),
			})
		case generated.CustomSignatureRuleClauseTypeAttributeKeyValueExpression:
			expr := clause.GetAttributeKeyValueExpression()
			if expr == nil {
				continue
			}
			model := models.AttributeConditionModel{
				KeyConditionOperator: types.StringNull(), KeyConditionValue: types.StringNull(),
				ValueConditionOperator: types.StringNull(), ValueConditionValue: types.StringNull(),
			}
			if k := expr.GetKeyCondition(); k != nil {
				model.KeyConditionOperator, model.KeyConditionValue = types.StringValue(string(k.GetOperator())), types.StringValue(k.GetValue())
			}
			if v := expr.GetValueCondition(); v != nil {
				model.ValueConditionOperator, model.ValueConditionValue = types.StringValue(string(v.GetOperator())), types.StringValue(v.GetValue())
			}
			attributes = append(attributes, model)
		case generated.CustomSignatureRuleClauseTypeCustomSecRule:
			if rule := clause.GetCustomSecRule(); rule != nil {
				if !result.CustomSecRule.IsNull() {
					return nil, fmt.Errorf("custom signature has more than one CUSTOM_SEC_RULE clause in a group, which this provider does not support")
				}
				result.CustomSecRule = stringOrNull(rule.GetInputSecRuleString())
			}
		case generated.CustomSignatureRuleClauseTypeEventCondition:
			model, err := flattenEventCondition(ctx, clause)
			if err != nil {
				return nil, err
			}
			eventConditions = append(eventConditions, model)
		case generated.CustomSignatureRuleClauseTypeLhsRhsKeysExpression:
			lhsRhsKeys = append(lhsRhsKeys, flattenLhsRhsKeys(clause))
		case generated.CustomSignatureRuleClauseTypeRegionExpression:
			model, err := flattenRegionCondition(ctx, clause)
			if err != nil {
				return nil, err
			}
			regions = append(regions, model)
		case generated.CustomSignatureRuleClauseTypeIpAddressExpression:
			if e := clause.GetIpAddressExpression(); e != nil {
				ipAddresses = append(ipAddresses, models.IpAddressConditionModel{
					IpAddresses:   stringSetOrNull(e.GetIpAddresses()),
					CidrIpRanges:  stringSetOrNull(e.GetCidrIpRanges()),
					IpAddressType: enumOrNull(e.GetIpAddressExpressionType()),
					Exclude:       boolOrFalse(e.GetExclude()),
				})
			}
		case generated.CustomSignatureRuleClauseTypeIpTypeExpression:
			if e := clause.GetIpTypeExpression(); e != nil {
				ipTypes = append(ipTypes, models.ValuesConditionModel{Values: setFromEnums(e.GetIpTypes()), Exclude: boolOrFalse(e.GetExclude())})
			}
		case generated.CustomSignatureRuleClauseTypeIpConnectionTypeExpression:
			if e := clause.GetIpConnectionTypeExpression(); e != nil {
				ipConnectionTypes = append(ipConnectionTypes, models.ValuesConditionModel{Values: setFromEnums(e.GetIpConnectionTypes()), Exclude: boolOrFalse(e.GetExclude())})
			}
		case generated.CustomSignatureRuleClauseTypeRequestScannerTypeExpression:
			if e := clause.GetRequestScannerTypeExpression(); e != nil {
				scannerTypes = append(scannerTypes, models.ValuesConditionModel{Values: stringSetOrNull(e.GetScannerTypes()), Exclude: boolOrFalse(e.GetExclude())})
			}
		case generated.CustomSignatureRuleClauseTypeIpOrganisationExpression:
			if e := clause.GetIpOrganisationExpression(); e != nil {
				ipOrganisations = append(ipOrganisations, models.RegexesConditionModel{Regexes: stringSetOrNull(e.GetIpOrganisationRegexes()), Exclude: boolOrFalse(e.GetExclude())})
			}
		case generated.CustomSignatureRuleClauseTypeIpAsnExpression:
			if e := clause.GetIpAsnExpression(); e != nil {
				ipAsns = append(ipAsns, models.RegexesConditionModel{Regexes: stringSetOrNull(e.GetIpAsnRegexes()), Exclude: boolOrFalse(e.GetExclude())})
			}
		case generated.CustomSignatureRuleClauseTypeUserIdExpression:
			if e := clause.GetUserIdExpression(); e != nil {
				userIds = append(userIds, models.ValuesRegexesConditionModel{Values: stringSetOrNull(e.GetUserIds()), Regexes: stringSetOrNull(e.GetUserIdRegexes()), Exclude: boolOrFalse(e.GetExclude())})
			}
		case generated.CustomSignatureRuleClauseTypeEmailDomainExpression:
			if e := clause.GetEmailDomainExpression(); e != nil {
				emailDomains = append(emailDomains, models.ValuesRegexesConditionModel{Values: stringSetOrNull(e.GetEmailDomains()), Regexes: stringSetOrNull(e.GetEmailRegexes()), Exclude: boolOrFalse(e.GetExclude())})
			}
		case generated.CustomSignatureRuleClauseTypeUserAgentExpression:
			if e := clause.GetUserAgentExpression(); e != nil {
				userAgents = append(userAgents, models.ValuesRegexesConditionModel{Values: stringSetOrNull(e.GetUserAgents()), Regexes: stringSetOrNull(e.GetUserAgentRegexes()), Exclude: boolOrFalse(e.GetExclude())})
			}
		case generated.CustomSignatureRuleClauseTypeIpReputationExpression:
			if e := clause.GetIpReputationExpression(); e != nil {
				ipReputations = append(ipReputations, models.MinSeverityConditionModel{MinSeverity: types.StringValue(string(e.GetMinIpReputationSeverity()))})
			}
		case generated.CustomSignatureRuleClauseTypeIpAbuseVelocityExpression:
			if e := clause.GetIpAbuseVelocityExpression(); e != nil {
				ipAbuseVelocities = append(ipAbuseVelocities, models.MinSeverityConditionModel{MinSeverity: types.StringValue(string(e.GetMinIpAbuseVelocity()))})
			}
		case generated.CustomSignatureRuleClauseTypeScopeExpression:
			if e := clause.GetScopeExpression(); e != nil {
				model := models.ScopeConditionModel{
					Exclude:    boolOrFalse(e.GetExclude()),
					UrlRegexes: types.SetNull(types.StringType), EntityType: types.StringNull(), EntityIds: types.SetNull(types.StringType),
					LabelType: types.StringNull(), LabelIds: types.SetNull(types.StringType),
				}
				if u := e.GetUrlScope(); u != nil {
					model.UrlRegexes = stringSetOrNull(u.GetUrlRegexes())
				}
				if en := e.GetEntityScope(); en != nil {
					model.EntityType, model.EntityIds = types.StringValue(string(en.GetEntityType())), stringSetOrNull(en.GetEntityIds())
				}
				if l := e.GetLabelScope(); l != nil {
					model.LabelType, model.LabelIds = types.StringValue(string(l.GetLabelType())), stringSetOrNull(l.GetLabelIds())
				}
				scopes = append(scopes, model)
			}
		default:
			return nil, fmt.Errorf("custom signature has a %s clause, which this provider does not support; manage this rule outside Terraform to avoid losing it", clause.GetClauseType())
		}
	}

	var err error
	for _, s := range []struct {
		target *types.Set
		build  func() (types.Set, error)
	}{
		{&result.RequestResponse, func() (types.Set, error) { return setFromModels(ctx, requestResponseObjectType, requestResponse) }},
		{&result.Attributes, func() (types.Set, error) { return setFromModels(ctx, attributeObjectType, attributes) }},
		{&result.EventConditions, func() (types.Set, error) { return setFromModels(ctx, eventConditionObjectType, eventConditions) }},
		{&result.LhsRhsKeys, func() (types.Set, error) { return setFromModels(ctx, lhsRhsKeysObjectType, lhsRhsKeys) }},
		{&result.RegionConditions, func() (types.Set, error) { return setFromModels(ctx, regionConditionObjectType, regions) }},
		{&result.IpAddress, func() (types.Set, error) { return setFromModels(ctx, ipAddressObjectType, ipAddresses) }},
		{&result.IpType, func() (types.Set, error) { return setFromModels(ctx, valuesObjectType, ipTypes) }},
		{&result.IpConnectionType, func() (types.Set, error) { return setFromModels(ctx, valuesObjectType, ipConnectionTypes) }},
		{&result.RequestScannerType, func() (types.Set, error) { return setFromModels(ctx, valuesObjectType, scannerTypes) }},
		{&result.IpOrganisation, func() (types.Set, error) { return setFromModels(ctx, regexesObjectType, ipOrganisations) }},
		{&result.IpAsn, func() (types.Set, error) { return setFromModels(ctx, regexesObjectType, ipAsns) }},
		{&result.UserId, func() (types.Set, error) { return setFromModels(ctx, valuesRegexesObjectType, userIds) }},
		{&result.EmailDomain, func() (types.Set, error) { return setFromModels(ctx, valuesRegexesObjectType, emailDomains) }},
		{&result.UserAgent, func() (types.Set, error) { return setFromModels(ctx, valuesRegexesObjectType, userAgents) }},
		{&result.IpReputation, func() (types.Set, error) { return setFromModels(ctx, minSeverityObjectType, ipReputations) }},
		{&result.IpAbuseVelocity, func() (types.Set, error) { return setFromModels(ctx, minSeverityObjectType, ipAbuseVelocities) }},
		{&result.Scope, func() (types.Set, error) { return setFromModels(ctx, scopeObjectType, scopes) }},
	} {
		if *s.target, err = s.build(); err != nil {
			return nil, err
		}
	}
	return result, nil
}

// ---- small conversion helpers ----

func boolOrFalse(p *bool) types.Bool {
	return types.BoolValue(p != nil && *p)
}

func stringSetOrNull(values []*string) types.Set {
	elements := []attr.Value{}
	for _, v := range values {
		if v != nil {
			elements = append(elements, types.StringValue(*v))
		}
	}
	if len(elements) == 0 {
		return types.SetNull(types.StringType)
	}
	return types.SetValueMust(types.StringType, elements)
}

func setFromEnums[T ~string](values []*T) types.Set {
	elements := []attr.Value{}
	for _, v := range values {
		if v != nil {
			elements = append(elements, types.StringValue(string(*v)))
		}
	}
	if len(elements) == 0 {
		return types.SetNull(types.StringType)
	}
	return types.SetValueMust(types.StringType, elements)
}

func stringsFromSet(set types.Set) []*string {
	if !HasValue(set) {
		return nil
	}
	result := []*string{}
	for _, element := range set.Elements() {
		if s, ok := element.(types.String); ok && !s.IsNull() && !s.IsUnknown() {
			v := s.ValueString()
			result = append(result, &v)
		}
	}
	return result
}

func enumsFromSet[T ~string](set types.Set, allowed map[string]T, field string) ([]*T, error) {
	result := []*T{}
	for _, s := range stringsFromSet(set) {
		v, ok := allowed[*s]
		if !ok {
			return nil, utils.NewInvalidError(field, fmt.Sprintf(" %s Invalid value", *s))
		}
		result = append(result, &v)
	}
	return result, nil
}

func excludePtr(v types.Bool) *bool {
	b := v.ValueBool()
	return &b
}

// convertClauseSet decodes a set attribute into models and expands each one
// into a single clause.
func convertClauseSet[T any](set types.Set, expand func(*T) (*generated.InputCustomSignatureRuleClauseRequest, error)) ([]*generated.InputCustomSignatureRuleClauseRequest, error) {
	if !HasValue(set) {
		return nil, nil
	}
	var items []*T
	if err := utils.ConvertElementsSet(set, &items); err != nil {
		return nil, err
	}
	clauses := []*generated.InputCustomSignatureRuleClauseRequest{}
	for _, item := range items {
		clause, err := expand(item)
		if err != nil {
			return nil, err
		}
		clauses = append(clauses, clause)
	}
	return clauses, nil
}

// ---- IP / user / scope clause writers ----

func expandIpAddress(set types.Set) ([]*generated.InputCustomSignatureRuleClauseRequest, error) {
	return convertClauseSet(set, func(m *models.IpAddressConditionModel) (*generated.InputCustomSignatureRuleClauseRequest, error) {
		addresses, ranges := stringsFromSet(m.IpAddresses), stringsFromSet(m.CidrIpRanges)
		expr := &generated.InputCustomSignatureRuleIpAddressExpression{IpAddresses: addresses, CidrIpRanges: ranges, Exclude: excludePtr(m.Exclude)}
		hasList := len(addresses) > 0 || len(ranges) > 0
		if HasValue(m.IpAddressType) {
			if hasList {
				return nil, utils.NewInvalidError("ip_address", "ip_address_type can not be combined with ip_addresses or cidr_ip_ranges")
			}
			t, ok := CustomSignatureIpAddressTypeMap[m.IpAddressType.ValueString()]
			if !ok {
				return nil, utils.NewInvalidError("ip_address ip_address_type", fmt.Sprintf(" %s Invalid ip_address_type", m.IpAddressType.ValueString()))
			}
			expr.IpAddressExpressionType = &t
		} else if !hasList {
			return nil, utils.NewInvalidError("ip_address", "set ip_addresses, cidr_ip_ranges or ip_address_type")
		}
		return &generated.InputCustomSignatureRuleClauseRequest{ClauseType: generated.CustomSignatureRuleClauseTypeIpAddressExpression, IpAddressExpression: expr}, nil
	})
}

func expandIpType(set types.Set) ([]*generated.InputCustomSignatureRuleClauseRequest, error) {
	return convertClauseSet(set, func(m *models.ValuesConditionModel) (*generated.InputCustomSignatureRuleClauseRequest, error) {
		values, err := enumsFromSet(m.Values, CustomSignatureIpTypeMap, "ip_type values")
		if err != nil {
			return nil, err
		}
		return &generated.InputCustomSignatureRuleClauseRequest{
			ClauseType:       generated.CustomSignatureRuleClauseTypeIpTypeExpression,
			IpTypeExpression: &generated.InputCustomSignatureRuleIpTypeExpression{IpTypes: values, Exclude: excludePtr(m.Exclude)},
		}, nil
	})
}

func expandIpConnectionType(set types.Set) ([]*generated.InputCustomSignatureRuleClauseRequest, error) {
	return convertClauseSet(set, func(m *models.ValuesConditionModel) (*generated.InputCustomSignatureRuleClauseRequest, error) {
		values, err := enumsFromSet(m.Values, CustomSignatureIpConnectionTypeMap, "ip_connection_type values")
		if err != nil {
			return nil, err
		}
		return &generated.InputCustomSignatureRuleClauseRequest{
			ClauseType:                 generated.CustomSignatureRuleClauseTypeIpConnectionTypeExpression,
			IpConnectionTypeExpression: &generated.InputCustomSignatureRuleIpConnectionTypeExpression{IpConnectionTypes: values, Exclude: excludePtr(m.Exclude)},
		}, nil
	})
}

func expandRequestScannerType(set types.Set) ([]*generated.InputCustomSignatureRuleClauseRequest, error) {
	return convertClauseSet(set, func(m *models.ValuesConditionModel) (*generated.InputCustomSignatureRuleClauseRequest, error) {
		return &generated.InputCustomSignatureRuleClauseRequest{
			ClauseType:                   generated.CustomSignatureRuleClauseTypeRequestScannerTypeExpression,
			RequestScannerTypeExpression: &generated.InputCustomSignatureRuleRequestScannerTypeExpression{ScannerTypes: stringsFromSet(m.Values), Exclude: excludePtr(m.Exclude)},
		}, nil
	})
}

func expandIpOrganisation(set types.Set) ([]*generated.InputCustomSignatureRuleClauseRequest, error) {
	return convertClauseSet(set, func(m *models.RegexesConditionModel) (*generated.InputCustomSignatureRuleClauseRequest, error) {
		return &generated.InputCustomSignatureRuleClauseRequest{
			ClauseType:               generated.CustomSignatureRuleClauseTypeIpOrganisationExpression,
			IpOrganisationExpression: &generated.InputCustomSignatureRuleIpOrganisationExpression{IpOrganisationRegexes: stringsFromSet(m.Regexes), Exclude: excludePtr(m.Exclude)},
		}, nil
	})
}

func expandIpAsn(set types.Set) ([]*generated.InputCustomSignatureRuleClauseRequest, error) {
	return convertClauseSet(set, func(m *models.RegexesConditionModel) (*generated.InputCustomSignatureRuleClauseRequest, error) {
		return &generated.InputCustomSignatureRuleClauseRequest{
			ClauseType:      generated.CustomSignatureRuleClauseTypeIpAsnExpression,
			IpAsnExpression: &generated.InputCustomSignatureRuleIpAsnExpression{IpAsnRegexes: stringsFromSet(m.Regexes), Exclude: excludePtr(m.Exclude)},
		}, nil
	})
}

func valuesOrRegexesRequired(field string, m *models.ValuesRegexesConditionModel) error {
	if !HasValue(m.Values) && !HasValue(m.Regexes) {
		return utils.NewInvalidError(field, "set values and/or regexes")
	}
	return nil
}

func expandUserId(set types.Set) ([]*generated.InputCustomSignatureRuleClauseRequest, error) {
	return convertClauseSet(set, func(m *models.ValuesRegexesConditionModel) (*generated.InputCustomSignatureRuleClauseRequest, error) {
		if err := valuesOrRegexesRequired("user_id", m); err != nil {
			return nil, err
		}
		return &generated.InputCustomSignatureRuleClauseRequest{
			ClauseType:       generated.CustomSignatureRuleClauseTypeUserIdExpression,
			UserIdExpression: &generated.InputCustomSignatureRuleUserIdExpression{UserIds: stringsFromSet(m.Values), UserIdRegexes: stringsFromSet(m.Regexes), Exclude: excludePtr(m.Exclude)},
		}, nil
	})
}

func expandEmailDomain(set types.Set) ([]*generated.InputCustomSignatureRuleClauseRequest, error) {
	return convertClauseSet(set, func(m *models.ValuesRegexesConditionModel) (*generated.InputCustomSignatureRuleClauseRequest, error) {
		if err := valuesOrRegexesRequired("email_domain", m); err != nil {
			return nil, err
		}
		return &generated.InputCustomSignatureRuleClauseRequest{
			ClauseType:            generated.CustomSignatureRuleClauseTypeEmailDomainExpression,
			EmailDomainExpression: &generated.InputCustomSignatureRuleEmailDomainExpression{EmailDomains: stringsFromSet(m.Values), EmailRegexes: stringsFromSet(m.Regexes), Exclude: excludePtr(m.Exclude)},
		}, nil
	})
}

func expandUserAgent(set types.Set) ([]*generated.InputCustomSignatureRuleClauseRequest, error) {
	return convertClauseSet(set, func(m *models.ValuesRegexesConditionModel) (*generated.InputCustomSignatureRuleClauseRequest, error) {
		if err := valuesOrRegexesRequired("user_agent", m); err != nil {
			return nil, err
		}
		return &generated.InputCustomSignatureRuleClauseRequest{
			ClauseType:          generated.CustomSignatureRuleClauseTypeUserAgentExpression,
			UserAgentExpression: &generated.InputCustomSignatureRuleUserAgentExpression{UserAgents: stringsFromSet(m.Values), UserAgentRegexes: stringsFromSet(m.Regexes), Exclude: excludePtr(m.Exclude)},
		}, nil
	})
}

func expandIpReputation(set types.Set) ([]*generated.InputCustomSignatureRuleClauseRequest, error) {
	return convertClauseSet(set, func(m *models.MinSeverityConditionModel) (*generated.InputCustomSignatureRuleClauseRequest, error) {
		severity, ok := CustomSignatureIpReputationSeverityMap[m.MinSeverity.ValueString()]
		if !ok {
			return nil, utils.NewInvalidError("ip_reputation min_severity", fmt.Sprintf(" %s Invalid min_severity", m.MinSeverity.ValueString()))
		}
		return &generated.InputCustomSignatureRuleClauseRequest{
			ClauseType:             generated.CustomSignatureRuleClauseTypeIpReputationExpression,
			IpReputationExpression: &generated.InputCustomSignatureRuleIpReputationExpression{MinIpReputationSeverity: severity},
		}, nil
	})
}

func expandIpAbuseVelocity(set types.Set) ([]*generated.InputCustomSignatureRuleClauseRequest, error) {
	return convertClauseSet(set, func(m *models.MinSeverityConditionModel) (*generated.InputCustomSignatureRuleClauseRequest, error) {
		velocity, ok := CustomSignatureIpAbuseVelocityMap[m.MinSeverity.ValueString()]
		if !ok {
			return nil, utils.NewInvalidError("ip_abuse_velocity min_severity", fmt.Sprintf(" %s Invalid min_severity", m.MinSeverity.ValueString()))
		}
		return &generated.InputCustomSignatureRuleClauseRequest{
			ClauseType:                generated.CustomSignatureRuleClauseTypeIpAbuseVelocityExpression,
			IpAbuseVelocityExpression: &generated.InputCustomSignatureRuleIpAbuseVelocityExpression{MinIpAbuseVelocity: velocity},
		}, nil
	})
}

func expandScope(set types.Set) ([]*generated.InputCustomSignatureRuleClauseRequest, error) {
	return convertClauseSet(set, func(m *models.ScopeConditionModel) (*generated.InputCustomSignatureRuleClauseRequest, error) {
		expr := &generated.InputCustomSignatureRuleScopeExpression{Exclude: excludePtr(m.Exclude)}
		kinds := 0
		if HasValue(m.UrlRegexes) {
			kinds++
			expr.UrlScope = &generated.InputCustomSignatureUrlScopeExpression{UrlRegexes: stringsFromSet(m.UrlRegexes)}
		}
		if HasValue(m.EntityType) || HasValue(m.EntityIds) {
			kinds++
			entityType, ok := CustomSignatureEntityTypeMap[m.EntityType.ValueString()]
			if !ok {
				return nil, utils.NewInvalidError("scope entity_type", fmt.Sprintf(" %s Invalid entity_type", m.EntityType.ValueString()))
			}
			if !HasValue(m.EntityIds) {
				return nil, utils.NewInvalidError("scope", "entity_ids is required with entity_type")
			}
			expr.EntityScope = &generated.InputCustomSignatureRuleEntityScopeExpression{EntityType: entityType, EntityIds: stringsFromSet(m.EntityIds)}
		}
		if HasValue(m.LabelType) || HasValue(m.LabelIds) {
			kinds++
			labelType, ok := CustomSignatureLabelTypeMap[m.LabelType.ValueString()]
			if !ok {
				return nil, utils.NewInvalidError("scope label_type", fmt.Sprintf(" %s Invalid label_type", m.LabelType.ValueString()))
			}
			if !HasValue(m.LabelIds) {
				return nil, utils.NewInvalidError("scope", "label_ids is required with label_type")
			}
			expr.LabelScope = &generated.InputCustomSignatureRuleLabelScopeExpression{LabelType: labelType, LabelIds: stringsFromSet(m.LabelIds)}
		}
		if kinds != 1 {
			return nil, utils.NewInvalidError("scope", "set exactly one of url_regexes, entity_type+entity_ids or label_type+label_ids")
		}
		return &generated.InputCustomSignatureRuleClauseRequest{ClauseType: generated.CustomSignatureRuleClauseTypeScopeExpression, ScopeExpression: expr}, nil
	})
}
