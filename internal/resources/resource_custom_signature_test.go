package resources_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/traceableai/terraform-provider-traceable/internal/acctest"
	"github.com/traceableai/terraform-provider-traceable/internal/utils"
)

func TestAccCustomSignatureResourceDefault(t *testing.T) {
	var rule_name = "terraform_custom_signature_" + utils.GenerateRandomString(8)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{

			{
				Config: testAccCustomSignatureResourceConfigDefault(rule_name, "PT60S", "LOW"), // initalize the resource
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("traceable_custom_signature.test", "name", rule_name),
					resource.TestCheckResourceAttr("traceable_custom_signature.test", "action.duration", "PT60S"),
					resource.TestCheckResourceAttr("traceable_custom_signature.test", "action.event_severity", "LOW"),
				), //checking with state
			},
			{
				ResourceName:  "traceable_custom_signature.test",
				ImportState:   true,
				ImportStateId: rule_name,
			},
			{
				Config: testAccCustomSignatureResourceConfigDefault(rule_name, "PT5M", "HIGH"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("traceable_custom_signature.test", "name", rule_name),
					resource.TestCheckResourceAttr("traceable_custom_signature.test", "action.duration", "PT5M"),
					resource.TestCheckResourceAttr("traceable_custom_signature.test", "action.event_severity", "HIGH"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccCustomSignatureResourceConfigDefault(name string, duration string, severity string) string {
	return fmt.Sprintf(acctest.CUSTOM_SIGNATURE_RESOURCE, name, duration, severity)
}

// Covers the clause types added for gap 3.1 and the rule fields from gap 3.2
// (labels, AND/OR operator, nested clause groups, header injection,
// evaluation points). The no-op plan after each apply proves nothing is lost
// or changed on read, which is what used to wipe these fields.
func TestAccCustomSignatureResourceAllClauses(t *testing.T) {
	ruleName := "terraform_custom_signature_" + utils.GenerateRandomString(8)
	const res = "traceable_custom_signature.test"
	config := func(labelValue, operator string) string {
		return fmt.Sprintf(acctest.CUSTOM_SIGNATURE_ALL_CLAUSES_RESOURCE, ruleName, labelValue, operator)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("security", "AND"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "payload_criteria.clause_operator", "AND"),
					resource.TestCheckTypeSetElemNestedAttrs(res, "labels.*", map[string]string{"key": "team", "value": "security"}),
					resource.TestCheckTypeSetElemAttr(res, "action.evaluation_points.*", "PLATFORM"),
					resource.TestCheckTypeSetElemNestedAttrs(res, "action.header_injections.*", map[string]string{
						"key": "x-traceable-match", "value": "custom-signature", "header_category": "REQUEST",
					}),
					// IP clauses
					resource.TestCheckTypeSetElemAttr(res, "payload_criteria.ip_address.*.ip_addresses.*", "1.2.3.4"),
					resource.TestCheckTypeSetElemAttr(res, "payload_criteria.ip_address.*.cidr_ip_ranges.*", "10.0.0.0/8"),
					resource.TestCheckTypeSetElemNestedAttrs(res, "payload_criteria.ip_type.*", map[string]string{"exclude": "true", "values.#": "2"}),
					resource.TestCheckTypeSetElemAttr(res, "payload_criteria.ip_type.*.values.*", "TOR_EXIT_NODE"),
					resource.TestCheckTypeSetElemNestedAttrs(res, "payload_criteria.ip_reputation.*", map[string]string{"min_severity": "HIGH"}),
					resource.TestCheckTypeSetElemAttr(res, "payload_criteria.ip_connection_type.*.values.*", "DATA_CENTER"),
					resource.TestCheckTypeSetElemAttr(res, "payload_criteria.ip_organisation.*.regexes.*", "^Example.*"),
					resource.TestCheckTypeSetElemAttr(res, "payload_criteria.ip_asn.*.regexes.*", "AS13335"),
					resource.TestCheckTypeSetElemNestedAttrs(res, "payload_criteria.ip_abuse_velocity.*", map[string]string{"min_severity": "MEDIUM"}),
					// user / request clauses
					resource.TestCheckTypeSetElemAttr(res, "payload_criteria.user_id.*.values.*", "blocked-user"),
					resource.TestCheckTypeSetElemAttr(res, "payload_criteria.email_domain.*.regexes.*", `.*\.example$`),
					resource.TestCheckTypeSetElemAttr(res, "payload_criteria.user_agent.*.values.*", "curl/8.0"),
					resource.TestCheckTypeSetElemAttr(res, "payload_criteria.user_agent.*.regexes.*", "^python-requests.*"),
					resource.TestCheckTypeSetElemAttr(res, "payload_criteria.request_scanner_type.*.values.*", "nikto"),
					resource.TestCheckTypeSetElemAttr(res, "payload_criteria.scope.*.url_regexes.*", "/admin/.*"),
					// nested OR group
					resource.TestCheckResourceAttr(res, "payload_criteria.clause_groups.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(res, "payload_criteria.clause_groups.*", map[string]string{
						"clause_operator": "OR", "request_response.#": "1", "region_conditions.#": "1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(res, "payload_criteria.clause_groups.*.request_response.*", map[string]string{
						"match_key": "URL", "value_match_operator": "CONTAINS", "match_value": "/debug",
					}),
				),
			},
			{
				Config:   config("security", "AND"),
				PlanOnly: true,
			},
			{
				ResourceName:                         res,
				ImportState:                          true,
				ImportStateId:                        ruleName,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "name",
			},
			// Changing the operator and a label must update in place and
			// keep every other clause.
			{
				Config: config("platform", "OR"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(res, "payload_criteria.clause_operator", "OR"),
					resource.TestCheckTypeSetElemNestedAttrs(res, "labels.*", map[string]string{"key": "team", "value": "platform"}),
					resource.TestCheckResourceAttr(res, "labels.#", "1"),
					resource.TestCheckResourceAttr(res, "action.header_injections.#", "1"),
					resource.TestCheckResourceAttr(res, "payload_criteria.clause_groups.#", "1"),
					resource.TestCheckResourceAttr(res, "payload_criteria.ip_type.#", "1"),
				),
			},
			{
				Config:   config("platform", "OR"),
				PlanOnly: true,
			},
		},
	})
}

// Invalid combinations are rejected by the provider before any API call, so
// these steps never create anything.
func TestAccCustomSignatureResourceValidation(t *testing.T) {
	ruleName := "terraform_custom_signature_" + utils.GenerateRandomString(8)
	cfg := func(body string) string {
		return fmt.Sprintf(acctest.CUSTOM_SIGNATURE_REQUEST_RESPONSE_RESOURCE, ruleName, body)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      cfg(`request_response = [{ match_category = "REQUEST", match_key = "HEADER", value_match_operator = "KEY_NOT_EXISTS", match_value = "x" }]`),
				ExpectError: errRe(`match_value must be omitted`),
			},
			{
				Config:      cfg(`request_response = [{ match_category = "REQUEST", match_key = "URL", value_match_operator = "EQUALS" }]`),
				ExpectError: errRe(`match_value is required`),
			},
			{
				Config:      cfg(`request_response = [{ match_category = "REQUEST", match_key = "NOT_A_KEY", value_match_operator = "EQUALS", match_value = "x" }]`),
				ExpectError: errRe(`Invalid match_key`),
			},
			{
				Config:      cfg(`lhs_rhs_keys = [{ match_operator = "EQUALS", key_lhs = { match_key = "HEADER" } }]`),
				ExpectError: errRe(`key_lhs and key_rhs must be set together`),
			},
			{
				Config:      cfg(`lhs_rhs_keys = [{ match_operator = "EQUALS" }]`),
				ExpectError: errRe(`is required`),
			},
			{
				Config:      cfg(`region_conditions = [{ identifiers = [{ type = "COUNTRY" }] }]`),
				ExpectError: errRe(`country_iso_code is required`),
			},
			{
				Config:      cfg(`region_conditions = [{ identifiers = [{ type = "STATE", country_iso_code = "US", state_name = "CA", city_name = "LA" }] }]`),
				ExpectError: errRe(`city_\* is not allowed`),
			},
			{
				Config:      cfg(`event_conditions = [{ system_defined_events = [{ event_family = "MODSEC", type_id_type = "SUB_TYPE" }] }]`),
				ExpectError: errRe(`event_sub_type_id is required`),
			},
			{
				Config:      cfg("clause_operator = \"XOR\"\n    ip_reputation = [{ min_severity = \"HIGH\" }]"),
				ExpectError: errRe(`Invalid clause_operator`),
			},
			{
				Config:      cfg(`clause_groups = [{ clause_operator = "OR" }]`),
				ExpectError: errRe(`each clause group needs at least one clause`),
			},
			{
				Config:      cfg(`ip_address = [{ ip_addresses = ["1.2.3.4"], ip_address_type = "ALL_EXTERNAL" }]`),
				ExpectError: errRe(`ip_address_type can not be combined`),
			},
			{
				Config:      cfg(`ip_address = [{ exclude = true }]`),
				ExpectError: errRe(`set ip_addresses, cidr_ip_ranges or ip_address_type`),
			},
			{
				Config:      cfg(`ip_type = [{ values = ["SPACESHIP"] }]`),
				ExpectError: errRe(`Invalid value`),
			},
			{
				Config:      cfg(`ip_abuse_velocity = [{ min_severity = "CRITICAL" }]`),
				ExpectError: errRe(`Invalid min_severity`),
			},
			{
				Config:      cfg(`user_agent = [{ exclude = true }]`),
				ExpectError: errRe(`set values and/or regexes`),
			},
			{
				Config:      cfg(`scope = [{ url_regexes = ["/a"], entity_type = "API", entity_ids = ["x"] }]`),
				ExpectError: errRe(`set exactly one of`),
			},
			{
				Config:      cfg(`scope = [{ entity_type = "API" }]`),
				ExpectError: errRe(`entity_ids is required`),
			},
			{
				Config:      cfg(`event_conditions = [{ system_defined_events = [{ event_family = "OTHER", type_id_type = "TYPE", event_type_id = "1" }] }]`),
				ExpectError: errRe(`Invalid event_family`),
			},
		},
	})
}

// Runs every working scenario from examples/custom_signature_scenarios
// through create, a no-op plan and import. A non-empty plan after create
// means Read returned something different from the config.
func TestAccCustomSignatureResourceScenarios(t *testing.T) {
	for name, body := range acctest.CUSTOM_SIGNATURE_SCENARIOS {
		t.Run(name, func(t *testing.T) {
			ruleName := "terraform_custom_signature_" + name + "_" + utils.GenerateRandomString(6)
			const res = "traceable_custom_signature.test"
			config := fmt.Sprintf(acctest.CUSTOM_SIGNATURE_SCENARIO_RESOURCE, ruleName, name == "18_disabled", body)
			resource.ParallelTest(t, resource.TestCase{
				PreCheck:                 func() { acctest.TestAccPreCheck(t) },
				ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config: config,
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr(res, "name", ruleName),
							resource.TestCheckResourceAttrSet(res, "id"),
							resource.TestCheckResourceAttrSet(res, "created_at"),
							resource.TestCheckResourceAttrSet(res, "created_by"),
						),
					},
					{
						Config:   config,
						PlanOnly: true,
					},
					{
						ResourceName:                         res,
						ImportState:                          true,
						ImportStateId:                        ruleName,
						ImportStateVerify:                    true,
						ImportStateVerifyIdentifierAttribute: "name",
						// Import has no config, so it keeps the API's whitespace.
						ImportStateVerifyIgnore: []string{"payload_criteria.custom_sec_rule"},
					},
				},
			})
		})
	}
}

// errRe matches an error message even when Terraform wraps it across lines.
func errRe(msg string) *regexp.Regexp {
	return regexp.MustCompile(strings.ReplaceAll(msg, " ", `\s+`))
}
