package resources

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/traceableai/terraform-provider-traceable/internal/models"
)

func TestNormalizeThresholdSpelling(t *testing.T) {
	cfgs := []models.RateLimitingThresholdConfig{{DynamicPercentageExcedingMeanAllowed: types.Int64Value(10)}}
	if err := normalizeThresholdSpelling(cfgs); err != nil {
		t.Fatal(err)
	}
	if cfgs[0].DynamicPercentageExceedingMeanAllowed.ValueInt64() != 10 || !cfgs[0].DynamicPercentageExcedingMeanAllowed.IsNull() {
		t.Errorf("old spelling not folded into new: %+v", cfgs[0])
	}

	both := []models.RateLimitingThresholdConfig{{
		DynamicPercentageExcedingMeanAllowed:  types.Int64Value(10),
		DynamicPercentageExceedingMeanAllowed: types.Int64Value(20),
	}}
	if err := normalizeThresholdSpelling(both); err == nil {
		t.Error("expected an error when both spellings are set")
	}
}

func TestResolveDatasetDatatypeFilter(t *testing.T) {
	ids := models.DataSetDataTypeIds{DataSetsIds: types.SetNull(types.StringType), DataTypesIds: types.SetNull(types.StringType)}

	got, err := resolveDatasetDatatypeFilter(models.DlpRequestBasedSources{
		DataSetDataType: &models.DlpRequestBasedDataSetDataTypeFilterSource{DataSetDataTypeIds: ids},
	})
	if err != nil || got == nil {
		t.Fatalf("legacy spelling not accepted: %v", err)
	}

	got, err = resolveDatasetDatatypeFilter(models.DlpRequestBasedSources{
		DatasetDatatypeFilter: &models.DlpRequestBasedDatasetDatatypeFilterSource{DatasetDatatypeIds: ids},
	})
	if err != nil || got == nil {
		t.Fatalf("new spelling not accepted: %v", err)
	}

	if _, err := resolveDatasetDatatypeFilter(models.DlpRequestBasedSources{
		DataSetDataType:       &models.DlpRequestBasedDataSetDataTypeFilterSource{DataSetDataTypeIds: ids},
		DatasetDatatypeFilter: &models.DlpRequestBasedDatasetDatatypeFilterSource{DatasetDatatypeIds: ids},
	}); err == nil {
		t.Error("expected an error when both spellings are set")
	}
	if _, err := resolveDatasetDatatypeFilter(models.DlpRequestBasedSources{}); err == nil {
		t.Error("expected an error when neither spelling is set")
	}
}

func TestKeepLegacyDatasetSpelling(t *testing.T) {
	prior := &models.DataLossPreventionRequestBasedRuleModel{Sources: models.DlpRequestBasedSources{
		DataSetDataType: &models.DlpRequestBasedDataSetDataTypeFilterSource{},
	}}
	updated := &models.DataLossPreventionRequestBasedRuleModel{Sources: models.DlpRequestBasedSources{
		DatasetDatatypeFilter: &models.DlpRequestBasedDatasetDatatypeFilterSource{},
	}}
	keepLegacyDatasetSpelling(prior, updated)
	if updated.Sources.DataSetDataType == nil || updated.Sources.DatasetDatatypeFilter != nil {
		t.Error("read should keep the legacy spelling when state uses it")
	}
}
