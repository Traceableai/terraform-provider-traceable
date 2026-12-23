package resources

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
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

func TestDlpRequestBasedRejectsMarkForTesting(t *testing.T) {
	if _, err := convertToDlpRequestBasedTransactionActionConfigType(dlpRequestBasedWithAction("MARK_FOR_TESTING", "", "HIGH")); err == nil {
		t.Fatal("expected MARK_FOR_TESTING to be rejected")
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
