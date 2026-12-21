package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

func AgentTokenResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Traceable Agent Token Resource.\n\n" +
			"The token value is returned only when the token is created and is then kept in Terraform state; protect your state accordingly. " +
			"Import is not supported.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Identifier of the Agent Token",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the Agent Token. **Warning:** changing it destroys the token and creates a new one with a **new token value**; agents still using the old value stop working.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"token": schema.StringAttribute{
				MarkdownDescription: "The agent token value. Only available from the create response.",
				Computed:            true,
			},
		},
	}
}
