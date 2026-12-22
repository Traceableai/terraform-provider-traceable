package acctest

const RATE_LIMIT_CREATE = `resource "traceable_rate_limiting" "test"{
    name = "%s"
    description = "tf rate limit t1"
    enabled = true
    environments = ["fintech-app"]
    threshold_configs=[
    
      {
        api_aggregate_type = "PER_ENDPOINT"
        user_aggregate_type = "PER_USER"
        rolling_window_count_allowed = 10
        rolling_window_duration = "PT1M"
        threshold_config_type = "ROLLING_WINDOW"
    },
    {
       
       dynamic_duration = "PT1M"
       dynamic_percentage_exceeding_mean_allowed = 10
       dynamic_mean_calculation_duration ="PT1M"
        threshold_config_type = "DYNAMIC"
    }

    ]
    action = {
        action_type = "BLOCK"
        event_severity = "%s"
        duration="%s"
    }
    sources = {
        ip_asn = {
            ip_asn_regexes = ["vmv"]
            exclude = true  
        }
        ip_connection_type = {
            ip_connection_type_list = ["RESIDENTIAL","MOBILE"]
            exclude = true  
        }
        user_id = {
            user_id_regexes = ["192.168.1.1"]
            exclude = true  
        }
        ip_reputation = "LOW"
        ip_location_type = {
            ip_location_types = ["BOT"]
            exclude = true  
        }
        ip_abuse_velocity = "LOW"
        ip_address= {
            ip_address_list = ["192.168.1.1"]
            exclude = true  
        }
        email_domain = {
            email_domain_regexes = ["abc*.*gmail.com"]
            exclude = true  
        }

        user_agents = {
            user_agents_list = ["chrome"]
            exclude = true  
        }
        regions = {
            regions_ids =["NU","NF"]
            exclude = true  
        }
        ip_organisation = {
            ip_organisation_regexes = ["192.168.1.1"]
            exclude = true  
        }
        request_response = [  
            {
                metadata_type = "REQUEST_HEADER"
                key_operator = "EQUALS"
                key_value = "key"
                value_operator = "EQUALS"
                value = "value"
            },
            {
                metadata_type = "TAG"
                key_operator = "EQUALS"
                key_value = "key"
                value_operator = "NOT_EQUAL"
                value = "value"
            },
            {
                metadata_type = "TAG"
                key_operator = "EQUALS"
                key_value = "key"
            },
            {
                metadata_type = "URL"
                value_operator = "EQUALS"
                value = "https://example.com/abc"
            }
        ]
    }
}`

const ENUMERATION_RESOURCE = `resource "traceable_enumeration" "test"{
    name = "%s"
    description = "rule-description"
    enabled = true
    environments = ["env2","env1"]
    threshold_configs=[
      {
        api_aggregate_type = "PER_ENDPOINT"
        value_type ="SENSITIVE_PARAMS"
        unique_values_allowed = 10
        duration ="PT1M"
        threshold_config_type = "VALUE_BASED"
        user_aggregate_type = "PER_USER"
        sensitive_params_evaluation_type = "ALL"
    },
    {
        api_aggregate_type = "PER_ENDPOINT"
        value_type ="REQUEST_BODY"
        unique_values_allowed = 10
        duration ="PT1M"
        threshold_config_type = "VALUE_BASED"
        user_aggregate_type = "PER_USER"
    },
    {
        api_aggregate_type = "PER_ENDPOINT"
        value_type ="PATH_PARAMS"
        unique_values_allowed = 10
        duration ="PT1M"
        threshold_config_type = "VALUE_BASED"
        user_aggregate_type = "PER_USER"
    }
    ]
    action = {
        action_type = "BLOCK"
        duration="%s"
        event_severity = "%s"    
    }

    sources = {
        ip_asn = {
            ip_asn_regexes = ["vmv"]
            exclude = true  
        }
        ip_connection_type = {
            ip_connection_type_list = ["RESIDENTIAL","MOBILE"]
            exclude = true  
        }
        user_id = {
            user_ids = ["123"]
            exclude = true  
        }
        endpoint_labels = ["External","Critical"]
       
        ip_reputation = "LOW"
        ip_location_type = {
            ip_location_types = ["BOT"]
            exclude = true  
        }
        ip_abuse_velocity = "LOW"
        ip_address= {
            ip_address_list = ["192.168.1.1"]
            exclude = true  
        }
        email_domain = {
            email_domain_regexes = ["abc*.*gmail.com"]
            exclude = true  
        }

        user_agents = {
            user_agents_list = ["chrome"]
            exclude = true  
        }
        regions = {
            regions_ids = ["AF","AW"]
          
            exclude = true  
        }
        ip_organisation = {
            ip_organisation_regexes = ["192.168.1.1"]
            exclude = true  
        }
        request_response = [  
            {
                metadata_type = "REQUEST_HEADER"
                key_operator = "EQUALS"
                key_value = "key"
                value_operator = "EQUALS"
                value = "value"
            },
            {
                metadata_type = "URL"
                value_operator = "EQUALS"
                value = "https://example.com/abc"
            },
            {
              metadata_type ="TAG"
              key_operator = "EQUALS"
              key_value = "key"
              value_operator = "EQUALS"
              value = "value"
            }
        ]
    }
}`

const WAAP_CONFIG = `resource "traceable_waap_config" "test" {
  environment = "%s"
  rule_configs=[
    { 
      rule_name="XSS"
      enabled=true
      subrules=[
        {
          name="IE XSS Filters - Attack (Base href)"
          action="BLOCK"
        },
        {
          name="IE XSS Filters - Attack (Applet Tag)"
          action="BLOCK"
        }
      ]
    },
    { 
      rule_name="HTTPProtocolAttack"
      enabled=true
      subrules=[
        {
          name="HTTP Header Injection Attack via headers"
          action="MONITOR"
        },
        {
          name="IIS 6.0 WebDAV buffer overflow: (CVE-2017-7269)"
          action="DISABLE"
        }
      ]
    }
  ]
}`

const CUSTOM_SIGNATURE_RESOURCE = `resource "traceable_custom_signature" "test" {
  name         = "%s"         
  disabled     = false                       
  description  = "Sample custom signature"   
  environments = ["1260"]            

  payload_criteria = {
    request_response = [
      {
        match_category       = "REQUEST"         
        match_key            = "URL"    
        value_match_operator = "EQUALS"          
        match_value          = "secret"          
      }
    ]
    custom_sec_rule = <<EOF
    SecRule REQUEST_HEADERS:key-sec "@rx val-sec" \
    "id:92100120,\
    phase:2,\
    block,\
    msg:'Test sec Rule',\
    tag:'attack-protocol',\
    tag:'traceable/labels/OWASP_2021:A4,CWE:444,OWASP_API_2019:API8',\
    tag:'traceable/severity/HIGH',\
    tag:'traceable/type/safe,block',\
    severity:'CRITICAL',\
    setvar:'tx.anomaly_score_pl1=+tx.critical_anomaly_score'"
    EOF
  }

  action = {
    action_type    = "DETECTION_AND_BLOCKING" 
    duration       = "%s"  
    event_severity = "%s"   
  }
}`

const IP_TYPE_RESOURCE = `resource "traceable_malicious_ip_type" "test"{
    name = "%s"
    description = "terraform unit test"
    enabled = true
    event_severity = "%s"
    duration = "%s"
    action = "BLOCK"
    environments = ["1260"]
    ip_type = ["ANONYMOUS_VPN","BOT"]
}`

const EMAIL_DOMAIN = `resource "traceable_malicious_email_domain" "test" {
    name = "%s"
    description = "example rule"
    enabled = true
    event_severity = "%s"
    duration = "%s"
    action = "BLOCK"
    environments = ["1260"]
    email_domains_list = ["traceable.ai", "harness.io"]
    apply_rule_to_data_leaked_email = true
    min_email_fraud_score_level = "CRITICAL"
    email_regexes_list = ["traceable.ai", "harness.io"]
    apply_rule_to_disposable_email_domains = true
}`

const DATA_SET = `resource "traceable_data_set" "test" {
    name = "%s"
    description = "%s"
    icon_type = "Protect"
}`

const DLP_USER_BASED = `resource "traceable_data_loss_prevention_user_based" "test" {
  name         = "%s"
  description  = "Example DLP user-based rule"
  enabled      = true
  environments = ["dev", "prod"]

  action = {
    action_type    = "BLOCK"  
    duration     = "%s"
    event_severity = "%s"    
  }
     threshold_configs=[
         {
        api_aggregate_type = "PER_ENDPOINT"
        threshold_config_type = "ROLLING_WINDOW"
        rolling_window_count_allowed = 10
        rolling_window_duration = "PT1M"
        user_aggregate_type = "PER_USER"
     },
     {
        api_aggregate_type = "PER_ENDPOINT"
        user_aggregate_type = "PER_USER"
        threshold_config_type = "VALUE_BASED"
        value_type ="SENSITIVE_PARAMS"
        unique_values_allowed = 10
        duration ="PT1M"
        sensitive_params_evaluation_type = "ALL"
    },
    {
        threshold_config_type="DYNAMIC"
        dynamic_mean_calculation_duration = "PT1M"
        dynamic_duration = "PT1M"
        dynamic_percentage_exceeding_mean_allowed = 10   
    }
    ]
  sources = {

        ip_asn = {
            ip_asn_regexes = ["vmv"]
            exclude = true  
        }
        ip_connection_type = {
            ip_connection_type_list = ["RESIDENTIAL","MOBILE"]
            exclude = true  
        }
        user_id = {
            user_ids = ["123"]
            exclude = true  
        }
        endpoint_labels = ["External"]
       
        ip_reputation = "LOW"
        ip_location_type = {
            ip_location_types = ["BOT"]
            exclude = true  
        }
        ip_abuse_velocity = "LOW"
        ip_address= {
            ip_address_list = ["192.168.1.1"]
            exclude = true  
        }
        email_domain = {
            email_domain_regexes = ["abc*.*gmail.com"]
            exclude = true  
        }

        user_agents = {
            user_agents_list = ["chrome"]
            exclude = true  
        }
        regions = {
            regions_ids = ["AF","AW"]
          
            exclude = true  
        }
        ip_organisation = {
            ip_organisation_regexes = ["192.168.1.1"]
            exclude = true  
        }
        request_response = [  
            {
                metadata_type = "REQUEST_HEADER"
                key_operator = "EQUALS"
                key_value = "key"
                value_operator = "EQUALS"
                value = "value"
            },
            {
                metadata_type = "URL"
                value_operator = "EQUALS"
                value = "https://example.com/abc"
            },
            {
              metadata_type ="TAG"
              key_operator = "EQUALS"
              key_value = "key"
              value_operator = "EQUALS"
              value = "value"
            }

        ]

     data_set = [
        {
        data_sets_ids=["test-data-set"]
        data_location = "RESPONSE"

        }
    ] 

    data_type = [
        {
        data_types_ids=["test-data-type"]
        data_location = "RESPONSE"
        }
    ]
  }
}`

const DLP_REQ_BASED = `resource "traceable_data_loss_prevention_request_based" "test" {
  name         = "%s"
  description  = "Example DLP request-based rule"
  enabled      = true
  environments = ["dev", "prod"]

  action = {
    action_type    = "BLOCK"   
    duration     = "%s"   
    event_severity = "%s"     
  }

  sources = {
    service_scope = {
      service_ids = ["172d77d2-ae7a-3355-9a09-2db0803f3523"]
    }

    url_regex_scope = {
      url_regexes = ["/private/.*"]
    }

    regions = {
      region_ids = ["US", "CA"]
    }

    ip_location_type = {
      ip_location_types = ["BOT", "ANONYMOUS_VPN"]
    }

    ip_address = {
      ip_address_list = ["192.0.2.10","1.1.1.1"]
    }

    request_payload = [
      {
        metadata_type   = "REQUEST_HEADER" 
        key_operator    = "EQUALS"
        key_value       = "Content-Type"
        value_operator  = "CONTAINS"
        value           = "json"
      },
      {
        metadata_type  = "HTTP_METHOD"
        value_operator = "EQUALS"
        value          = "POST"
      }
    ]

    dataset_datatype_filter = {
      dataset_datatype_id = {
        data_sets_ids  = ["4c41bbe3-92a3-42c2-aa78-3d69cef1ef49"]
      }


      data_type_matching = {
        metadata_type = "REQUEST_BODY"
      }
    }
  }
}`


const API_NAMING=`resource "traceable_api_naming" "test" {
  name = "%s"
  disabled = %t
  service_names=["nginx"]
  environment_names=[] #empty for all env
  values=["someval"]
  regexes=["namedep"]
}`
// CUSTOM_SIGNATURE_REQUEST_RESPONSE_RESOURCE is a minimal rule with one
// request_response entry, used for validation-error tests. Args: name, request_response body.
const CUSTOM_SIGNATURE_REQUEST_RESPONSE_RESOURCE = `resource "traceable_custom_signature" "test" {
  name         = "%s"
  disabled     = false
  description  = "custom signature validation"
  environments = ["1260"]

  payload_criteria = {
    %s
  }

  action = {
    action_type    = "NORMAL_DETECTION"
    event_severity = "LOW"
  }
}`

// CUSTOM_SIGNATURE_ALL_CLAUSES_RESOURCE uses every clause type that has no
// dedicated test, plus labels, header injection, evaluation points and a
// nested OR group. Args: name, top-level clause_operator, label value.
const CUSTOM_SIGNATURE_ALL_CLAUSES_RESOURCE = `resource "traceable_custom_signature" "test" {
  name         = "%s"
  disabled     = false
  description  = "custom signature all clauses"
  environments = ["1260"]

  labels = [
    { key = "team", value = "%s" }
  ]

  payload_criteria = {
    clause_operator = "%s"

    ip_address           = [{ ip_addresses = ["1.2.3.4"], cidr_ip_ranges = ["10.0.0.0/8"] }]
    ip_type              = [{ values = ["BOT", "TOR_EXIT_NODE"], exclude = true }]
    ip_reputation        = [{ min_severity = "HIGH" }]
    ip_connection_type   = [{ values = ["DATA_CENTER"] }]
    ip_organisation      = [{ regexes = ["^Example.*"] }]
    ip_asn               = [{ regexes = ["AS13335"] }]
    ip_abuse_velocity    = [{ min_severity = "MEDIUM" }]
    user_id              = [{ values = ["blocked-user"] }]
    email_domain         = [{ regexes = [".*\\.example$"] }]
    user_agent           = [{ values = ["curl/8.0"], regexes = ["^python-requests.*"] }]
    request_scanner_type = [{ values = ["nikto"] }]
    scope                = [{ url_regexes = ["/admin/.*"] }]

    clause_groups = [
      {
        clause_operator = "OR"
        request_response = [
          {
            match_category       = "REQUEST"
            match_key            = "URL"
            value_match_operator = "CONTAINS"
            match_value          = "/debug"
          }
        ]
        region_conditions = [
          { identifiers = [{ type = "COUNTRY", country_iso_code = "KP" }] }
        ]
      }
    ]
  }

  action = {
    action_type       = "NORMAL_DETECTION"
    event_severity    = "LOW"
    evaluation_points = ["PLATFORM"]
    header_injections = [
      { key = "x-traceable-match", value = "custom-signature", header_category = "REQUEST" }
    ]
  }
}`

// CUSTOM_SIGNATURE_SCENARIOS are the working scenarios from
// examples/custom_signature_scenarios. Each body goes inside a
// traceable_custom_signature block after name/disabled/environments.
// Scenarios 02 (key_value_tag headers), 03 (new match keys), 09 (ALLOW with
// ALL_INTERNAL + exclude) and 15 (MODSEC event condition) are left out
// because the API currently rejects them.
var CUSTOM_SIGNATURE_SCENARIOS = map[string]string{
	"01_basic_block": `
  payload_criteria = {
    request_response = [
      { match_category = "REQUEST", match_key = "URL", value_match_operator = "EQUALS", match_value = "/api/secret" }
    ]
  }
  action = {
    action_type    = "DETECTION_AND_BLOCKING"
    event_severity = "HIGH"
    duration       = "PT5M"
  }`,
	"04_response": `
  payload_criteria = {
    request_response = [
      { match_category = "RESPONSE", match_key = "STATUS_CODE", value_match_operator = "EQUALS", match_value = "500" },
      { match_category = "RESPONSE", match_key = "BODY_SIZE", value_match_operator = "GREATER_THAN", match_value = "100000" }
    ]
  }
  action = {
    action_type    = "NORMAL_DETECTION"
    event_severity = "LOW"
  }`,
	"05_attributes": `
  payload_criteria = {
    attributes = [
      {
        key_condition_operator   = "EQUALS"
        key_condition_value      = "http.request.header.x-tenant"
        value_condition_operator = "EQUALS"
        value_condition_value    = "blocked-tenant"
      }
    ]
  }
  action = {
    action_type    = "NORMAL_DETECTION"
    event_severity = "MEDIUM"
  }`,
	"06_sec_rule": `
  payload_criteria = {
    custom_sec_rule = <<EOT
    SecRule REQUEST_HEADERS:x-scan "@rx sqlmap" \
    "id:92100199,\
    phase:2,\
    block,\
    msg:'Scanner header',\
    tag:'traceable/severity/HIGH',\
    tag:'traceable/type/safe,block',\
    severity:'CRITICAL'"
    EOT
  }
  action = {
    action_type    = "DETECTION_AND_BLOCKING"
    event_severity = "CRITICAL"
  }`,
	"07_ip": `
  payload_criteria = {
    ip_address    = [{ ip_addresses = ["203.0.113.10"], cidr_ip_ranges = ["198.51.100.0/24"] }]
    ip_type       = [{ values = ["TOR_EXIT_NODE", "BOT"] }]
    ip_reputation = [{ min_severity = "HIGH" }]
  }
  action = {
    action_type    = "DETECTION_AND_BLOCKING"
    event_severity = "HIGH"
    duration       = "PT1H"
  }`,
	"08_ip_network": `
  payload_criteria = {
    clause_operator    = "OR"
    ip_address         = [{ ip_address_type = "ALL_EXTERNAL" }]
    ip_connection_type = [{ values = ["DATA_CENTER"] }]
    ip_organisation    = [{ regexes = ["^Example Hosting.*"] }]
    ip_asn             = [{ regexes = ["AS64500"] }]
    ip_abuse_velocity  = [{ min_severity = "HIGH" }]
  }
  action = {
    action_type    = "NORMAL_DETECTION"
    event_severity = "MEDIUM"
  }`,
	"10_region": `
  payload_criteria = {
    region_conditions = [
      {
        identifiers = [
          { type = "COUNTRY", country_iso_code = "KP" },
          { type = "STATE", country_iso_code = "US", state_name = "Nevada" },
          { type = "CITY", country_iso_code = "IN", state_name = "Karnataka", city_name = "Bengaluru" }
        ]
      }
    ]
  }
  action = {
    action_type    = "NORMAL_DETECTION"
    event_severity = "LOW"
  }`,
	"11_region_exclude": `
  payload_criteria = {
    region_conditions = [
      {
        exclude = true
        identifiers = [
          { type = "COUNTRY", country_iso_code = "US" },
          { type = "COUNTRY", country_iso_code = "IN" }
        ]
      }
    ]
  }
  action = {
    action_type    = "NORMAL_DETECTION"
    event_severity = "LOW"
  }`,
	"12_user": `
  payload_criteria = {
    clause_operator      = "OR"
    user_id              = [{ values = ["blocked-user-1"], regexes = ["^bot-.*"] }]
    email_domain         = [{ values = ["mailinator.com"], regexes = [".*\\.example$"] }]
    user_agent           = [{ values = ["curl/8.0"], regexes = ["^python-requests.*"] }]
    request_scanner_type = [{ values = ["nikto"] }]
  }
  action = {
    action_type    = "NORMAL_DETECTION"
    event_severity = "MEDIUM"
  }`,
	"13_scope_url": `
  payload_criteria = {
    scope      = [{ url_regexes = ["^/admin/.*", "^/internal/.*"] }]
    user_agent = [{ regexes = ["^Mozilla.*"], exclude = true }]
  }
  action = {
    action_type    = "DETECTION_AND_BLOCKING"
    event_severity = "HIGH"
  }`,
	"14_lhs_rhs": `
  payload_criteria = {
    lhs_rhs_keys = [
      {
        match_operator = "NOT_EQUAL"
        key_lhs        = { match_category = "REQUEST", match_key = "HEADER", match_operator = "EQUALS", match_value = "x-user" }
        key_rhs        = { match_category = "REQUEST", match_key = "COOKIE", match_operator = "EQUALS", match_value = "user" }
      }
    ]
  }
  action = {
    action_type    = "NORMAL_DETECTION"
    event_severity = "HIGH"
  }`,
	"16_nested_groups": `
  payload_criteria = {
    clause_operator = "AND"
    request_response = [
      { match_category = "REQUEST", match_key = "URL", value_match_operator = "CONTAINS", match_value = "/login" }
    ]
    clause_groups = [
      {
        clause_operator   = "OR"
        ip_type           = [{ values = ["TOR_EXIT_NODE"] }]
        region_conditions = [{ identifiers = [{ type = "COUNTRY", country_iso_code = "KP" }] }]
      }
    ]
  }
  action = {
    action_type    = "DETECTION_AND_BLOCKING"
    event_severity = "CRITICAL"
    duration       = "PT10M"
  }`,
	"17_labels_effects": `
  labels = [
    { key = "team", value = "security" },
    { key = "ticket", value = "SEC-123" }
  ]
  payload_criteria = {
    request_response = [
      { match_category = "REQUEST", match_key = "HTTP_METHOD", value_match_operator = "EQUALS", match_value = "DELETE" }
    ]
  }
  action = {
    action_type       = "NORMAL_DETECTION"
    event_severity    = "LOW"
    evaluation_points = ["PLATFORM"]
    header_injections = [
      { key = "x-traceable-flag", value = "delete-call", header_category = "REQUEST" }
    ]
  }`,
	"18_disabled": `
  payload_criteria = {
    request_response = [
      { match_category = "REQUEST", match_key = "HOST", value_match_operator = "EQUALS", match_value = "staging.example.com" }
    ]
  }
  action = {
    action_type = "TESTING_DETECTION"
  }`,
	"19_kitchen_sink": `
  labels = [{ key = "suite", value = "kitchen-sink" }]
  payload_criteria = {
    clause_operator = "AND"
    request_response = [
      { match_category = "REQUEST", match_key = "HTTP_METHOD", value_match_operator = "EQUALS", match_value = "POST" }
    ]
    ip_reputation = [{ min_severity = "MEDIUM" }]
    user_agent    = [{ regexes = ["^Mozilla.*"], exclude = true }]
    scope         = [{ url_regexes = ["^/api/.*"] }]
    clause_groups = [
      {
        clause_operator = "OR"
        ip_type         = [{ values = ["ANONYMOUS_VPN", "PUBLIC_PROXY"] }]
        email_domain    = [{ values = ["mailinator.com"] }]
        request_response = [
          { match_category = "REQUEST", match_key = "QUERY_PARAMETER_NAME", value_match_operator = "EQUALS", match_value = "debug" }
        ]
      }
    ]
  }
  action = {
    action_type       = "NORMAL_DETECTION"
    event_severity    = "HIGH"
    header_injections = [{ key = "x-risk", value = "high", header_category = "REQUEST" }]
  }`,
}

// CUSTOM_SIGNATURE_SCENARIO_RESOURCE wraps a scenario body. Args: name, disabled, body.
const CUSTOM_SIGNATURE_SCENARIO_RESOURCE = `resource "traceable_custom_signature" "test" {
  name         = "%s"
  description  = "terraform acceptance scenario"
  disabled     = %t
  environments = ["1260"]
%s
}`
