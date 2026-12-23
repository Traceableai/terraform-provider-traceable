package resources

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/traceableai/terraform-provider-traceable/internal/generated"
	"github.com/traceableai/terraform-provider-traceable/internal/models"
	"github.com/traceableai/terraform-provider-traceable/internal/schemas"
)

func dlpRequestBasedWithAction(actionType, duration, severity string) *models.DataLossPreventionRequestBasedRuleModel {
	m := &models.DataLossPreventionRequestBasedRuleModel{}
	m.Action.ActionType = types.StringValue(actionType)
	m.Action.Duration = types.StringNull()
	if duration != "" {
		m.Action.Duration = types.StringValue(duration)
	}
	m.Action.EventSeverity = types.StringNull()
	if severity != "" {
		m.Action.EventSeverity = types.StringValue(severity)
	}
	return m
}

func TestDlpRequestBasedMarkForTesting(t *testing.T) {
	cfg, err := convertToDlpRequestBasedTransactionActionConfigType(dlpRequestBasedWithAction("MARK_FOR_TESTING", "", "HIGH"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	a := cfg.Action
	if a.ActionType != generated.RateLimitingRuleActionTypeMarkForTesting || a.MarkForTesting == nil || a.MarkForTesting.EventSeverity != generated.RateLimitingRuleEventSeverityHigh {
		t.Fatalf("unexpected action: %+v", a)
	}

	if _, err := convertToDlpRequestBasedTransactionActionConfigType(dlpRequestBasedWithAction("MARK_FOR_TESTING", "PT1H", "HIGH")); err == nil {
		t.Fatal("expected error for duration with MARK_FOR_TESTING")
	}
	if _, err := convertToDlpRequestBasedTransactionActionConfigType(dlpRequestBasedWithAction("MARK_FOR_TESTING", "", "")); err == nil {
		t.Fatal("expected error for missing event_severity with MARK_FOR_TESTING")
	}
}

func TestDlpRequestBasedSchemaHasNoIpLocationType(t *testing.T) {
	sources, ok := schemas.DataLossPreventionRequestBasedResourceSchema().Attributes["sources"]
	if !ok {
		t.Fatal("sources attribute missing")
	}
	nested, ok := sources.(schema.SingleNestedAttribute)
	if !ok {
		t.Fatalf("sources is %T, want SingleNestedAttribute", sources)
	}
	if _, found := nested.Attributes["ip_location_type"]; found {
		t.Fatal("ip_location_type should not be in the DLP request based schema")
	}
}
