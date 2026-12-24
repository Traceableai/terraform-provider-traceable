package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

func WaapConfigResourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Enables, disables or changes the action of WAAP (WAF and API Protection) rules.\n\n" +
			"~> **Warning:** `terraform apply` and `terraform destroy` reset **all** WAF and API Protection overrides in the scope to their defaults " +
			"before applying this resource's settings, including overrides made in the UI or by other configurations. " +
			"When `environment` is omitted the scope is the whole account. Manage each scope with a single `traceable_waap_config` resource.\n\n" +
			"Import is not supported.",
		Attributes: map[string]schema.Attribute{
			"environment": schema.StringAttribute{
				MarkdownDescription: "Environment to apply the configuration to. When omitted, the configuration (and the reset described above) applies account-wide.",
				Optional:            true,
			},
			"rule_configs": schema.SetNestedAttribute{
				MarkdownDescription: "List of WAAP rule configurations.",
				Required:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"rule_name": schema.StringAttribute{
							MarkdownDescription: "Name of the WAAP rule group (case-sensitive). One of `contentSize`, `contentType`, `httpStatus`, `contentExplosion`, `unexpectedUserAgent`, `invalidEnumerations`, `unknownParam`, `missingParam`, `specialCharacter`, `typeAnomaly`, `valueOutofRange`, `ssrf`, `bola`, `userIdBola`, `bfla`, `volumetric`, `AccountTakeOver`, `sessionViolation`, `jwt`, `XSS`, `HTTPProtocolAttack`, `LFI`, `RFI`, `NodeJsInjection`, `SQLInjection`, `XMLInjection`, `JavaAppAttack`, `RCE`, `SessionFixation`, `SSRF`, `BasicAuthenticationViolation`, `ScannerDetection`, `GraphQLAttacks`. `sesionVoilation` is still accepted as the old spelling of `sessionViolation`. See [Supported rule names](#supported-rule-names) for which groups have subrules.",
							Required:            true,
						},
						"enabled": schema.BoolAttribute{
							MarkdownDescription: "Whether the rule is enabled (true) or disabled (false).",
							Required:            true,
						},
						"subrules": schema.SetNestedAttribute{
							MarkdownDescription: "List of sub rule configurations.",
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"name": schema.StringAttribute{
										MarkdownDescription: "Name of the subrule as shown in the Traceable UI (case-sensitive), for example `IE XSS Filters - Attack (Base href)`. Only valid for rule groups that have subrules; see [Supported subrule names](#supported-subrule-names) for the full list per group.",
										Required:            true,
									},
									"action": schema.StringAttribute{
										MarkdownDescription: "Action for the subrule: `MONITOR`, `DISABLE` or `BLOCK`.",
										Required:            true,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}
