package resources

import (
	"context"
	"fmt"

	"github.com/Khan/genqlient/graphql"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/traceableai/terraform-provider-traceable/internal/generated"
)

func NewDataSetResource() resource.Resource {
	return &DataSetResource{}
}

type DataSetResource struct {
	client *graphql.Client
}
type DataSetResourceModel struct {
	Id          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	IconType    types.String `tfsdk:"icon_type"`
}

func (r *DataSetResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_data_set"
}

func (r *DataSetResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a data set: a named group of data types used by DLP rules.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Identifier of the data set.",
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the data set. Must be unique; it is also the import ID. Changing it destroys and recreates the data set.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description of the data set. Leave it out rather than setting `\"\"`: an empty value is read back as unset, so `\"\"` shows a change on every plan.",
				Optional:            true,
			},
			"icon_type": schema.StringAttribute{
				MarkdownDescription: "Icon shown for the data set in the UI, for example `Protect`. The value is case-sensitive; an unknown value (such as `DATABASE`) is accepted but no icon is shown. Leave it out rather than setting `\"\"`: an empty value is read back as unset.",
				Optional:            true,
			},
		},
	}

}

func (r *DataSetResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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
	fmt.Println("hello inside resource")
	tflog.Trace(ctx, "Client Intialization Successfully")
}

func (r *DataSetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Trace(ctx, "Entering in Create Block")
	var data *DataSetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	existDataSet, err := getDataSet(ctx, data.Name.ValueString(), r.client)

	if err != nil {
		resp.Diagnostics.AddError("Failed to Connect to Platform",
			fmt.Sprintf("Some internal error occurs %s check your token and url once and retry", err.Error()),
		)
		return
	}

	if existDataSet != nil {
		tflog.Trace(ctx, "DataSet is already present")
		resp.Diagnostics.AddError("Data Set already Exist",
			fmt.Sprintf("DataSet with name %s, already exist please import (in case of import import id is name of Data Set)or try using other name", data.Name.ValueString()),
		)
		return
	}
	tflog.Trace(ctx, "Exist from function 2")

	description := data.Description.ValueString()
	iconType := data.IconType.ValueString()

	input := generated.InputDataSetCreate{
		Name:        data.Name.ValueString(),
		Description: &description,
		IconType:    &iconType,
	}

	dataSet, err1 := generated.CreateDataSet(ctx, *r.client, input)
	tflog.Debug(ctx, "create Data Set response", map[string]interface{}{
		"resp": dataSet.CreateDataSet,
	})
	tflog.Trace(ctx, "Exist from function 3")

	if err1 != nil {
		resp.Diagnostics.AddError("Failed to Connect to Platform",
			fmt.Sprintf("Some internal error occurs %s check your token and url once and retry", err1.Error()),
		)
		return
	}

	tflog.Trace(ctx, "Exist from function 4")

	if dataSet.CreateDataSet.Id == "" {
		resp.Diagnostics.AddError("Some Internal Error Occur", "Error Message: After creating dataset Id is empty")
	}
	data.Id = types.StringValue(dataSet.CreateDataSet.Id)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DataSetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *DataSetResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	dataSet, err := getDataSet(ctx, data.Name.ValueString(), r.client)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read data set", err.Error())
		return
	}
	if dataSet == nil {
		// Deleted outside Terraform: drop it so the next plan recreates it.
		resp.State.RemoveResource(ctx)
		return
	}

	data.Id = types.StringValue(dataSet.Id)
	data.Name = types.StringValue(dataSet.Name)
	data.IconType = optionalStringValue(dataSet.IconType)
	data.Description = optionalStringValue(dataSet.Description)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)

}
func (r *DataSetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *DataSetResourceModel

	var dataState *DataSetResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &dataState)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}
	description := data.Description.ValueString()
	iconType := data.IconType.ValueString()
	input := generated.InputDataSetUpdate{
		Id:          dataState.Id.ValueString(),
		Name:        data.Name.ValueString(),
		IconType:    &iconType,
		Description: &description,
	}
	tflog.Trace(ctx, "Not able to update 1 ")
	tflog.Trace(ctx, "updatedDataSetResPonse", map[string]interface{}{
		"updated shreyansh 1 ": input,
		"client":               *r.client,
		"ctx":                  ctx,
	})
	updateDataSetResponse, err := generated.UpdateDataSet(ctx, *r.client, input)

	if err != nil {
		resp.Diagnostics.AddError("Failed to Connect to Platform",
			fmt.Sprintf("Some internal error occurs %s check your token and url once and retry", err.Error()),
		)
		return
	}

	data.Description = optionalStringValue(updateDataSetResponse.UpdateDataSet.Description)
	data.IconType = optionalStringValue(updateDataSetResponse.UpdateDataSet.IconType)
	data.Name = types.StringValue(updateDataSetResponse.UpdateDataSet.Name)
	data.Id = types.StringValue(updateDataSetResponse.UpdateDataSet.Id)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)

}
func (r *DataSetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {

	var data *DataSetResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, err := generated.DeleteDataSet(ctx, *r.client, data.Id.ValueString())

	if err != nil {
		resp.Diagnostics.AddError("Failed to Connect to Platform",
			fmt.Sprintf("Some internal error occurs %s check your token and url once and retry", err.Error()),
		)
		return
	}
	resp.State.RemoveResource(ctx)

}
func (r *DataSetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	dataSetName := req.ID

	dataSet, err := getDataSet(ctx, dataSetName, r.client)
	if err != nil {
		resp.Diagnostics.AddError("Failed to Connect to Platform",
			fmt.Sprintf("Some internal error occurs %s check your token and url once and retry", err.Error()))
		return
	}

	if dataSet == nil {
		resp.Diagnostics.AddError("Data set not found", fmt.Sprintf("No data set named %q exists.", dataSetName))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(dataSet.Id))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), types.StringValue(dataSet.Name))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("description"), optionalStringValue(dataSet.Description))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("icon_type"), optionalStringValue(dataSet.IconType))...)
}

func getDataSet(ctx context.Context, dataSetName string, client *graphql.Client) (*generated.DataSetsDataSetsDataSetResultSetResultsDataSet, error) {
	dataSetsResponse, err := generated.DataSets(ctx, *client)
	tflog.Trace(ctx, "getting result from query", map[string]interface{}{
		"dataSetsResponse": dataSetsResponse,
		"err":              err,
	})

	if err != nil {
		return nil, err
	}

	for _, dataSet := range dataSetsResponse.DataSets.Results {
		if dataSet.Name == dataSetName {
			return dataSet, nil
		}
	}
	tflog.Trace(ctx, "Exist from function")
	return nil, nil
}

// optionalStringValue reads an optional API string as null when it is missing
// or empty, so an omitted optional attribute does not drift to "".
func optionalStringValue(v *string) types.String {
	if v == nil || *v == "" {
		return types.StringNull()
	}
	return types.StringValue(*v)
}
