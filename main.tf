terraform {
  required_providers {
    traceable = {
      source  = "terraform.local/local/traceable"
      version = "0.0.1"
    }
  }
}

variable "API_TOKEN" {
  type = string
}

provider "traceable" {
  platform_url = "https://api-dev.traceable.ai"
  api_token    = var.API_TOKEN
}


# Same rule as built in the UI (Create Rule: Rate Limiting) with every
# Payload variant, including the "Dynamic" toggle.
resource "traceable_rate_limiting" "ui_example" {
  name         = "aditya tf test"
  description  = "test tf rule"
  enabled      = true
  environments = ["3095459266-custom-signature"]

  # Conditions: Access Exceed 10 in 1 minute, Per User, Across all selected endpoints
  threshold_configs = [
    {
      threshold_config_type        = "ROLLING_WINDOW"
      rolling_window_count_allowed = 10
      rolling_window_duration      = "PT1M"
      user_aggregate_type          = "ACROSS_USER"
      api_aggregate_type           = "PER_ENDPOINT"
    }
  ]

  # Actions: Do not block, monitor only; severity Low
  action = {
    action_type    = "ALERT"
    event_severity = "LOW"
  }

  sources = {
    # Target: API Endpoints
    endpoints = [
      "52223a50-9570-3123-8643-88782c9c1326",
      "7032e534-7090-328f-a141-3fdb128d2ff2",
    ]

    # Payload: one entry per Request/Response/Attribute box
    request_response = [
      # Dynamic ON: Attribute "sdfsd" (Matches exactly)
      #   Does not match exactly
      # Request Cookie "sfdsc" (Matches exactly)
      {
        metadata_type = "TAG"
        key_operator  = "NOT_EQUAL"
        key_value     = "sdfsd"
        dynamic_match = {
          match_operator = "NOT_EQUAL"
          metadata_type  = "REQUEST_COOKIE"
          key_operator   = "EQUALS"
          key_value      = "test"
        }
      },
      # Dynamic OFF: Response Body Parameter, key Matches pattern "ade",
      # value Does not match pattern "afef"
      {
        metadata_type  = "RESPONSE_BODY_PARAMETER"
        key_operator   = "MATCHES_REGEX"
        key_value      = "test"
        value_operator = "NOT_MATCH_REGEX"
        value          = "test"
      },
      # Dynamic OFF: Attribute, key Does not match pattern "sfsd",
      # value Matches exactly "sdvsc"
      {
        metadata_type  = "TAG"
        key_operator   = "NOT_MATCH_REGEX"
        key_value      = "test"
        value_operator = "EQUALS"
        value          = "test"
      },
    ]
  }
}

# ---------------------------------------------------------------------------
# DLP user based (Create Rule: Data Loss Prevention, Rule Type: User Based)
# ---------------------------------------------------------------------------

# Look up IDs by the names shown in the UI pickers. Adjust the names to ones
# that exist in your tenant.
data "traceable_datasets" "dlp" {
  data_sets = ["PII"]
}

data "traceable_data_types" "dlp" {
  data_types = ["Email"]
}

# Full rule: Datasets + Datatypes, every Source, a Dynamic payload, three
# threshold conditions and Block for a period.
resource "traceable_data_loss_prevention_user_based" "ui_example" {
  name         = "aditya tf dlp test"
  description  = "test tf dlp user based rule"
  enabled      = true
  environments = ["3095459266-custom-signature"]

  threshold_configs = [
    # Static condition: more than 10 requests in 1 minute, Per User,
    # Per Selected Endpoints
    {
      threshold_config_type        = "ROLLING_WINDOW"
      rolling_window_count_allowed = 10
      rolling_window_duration      = "PT1M"
      user_aggregate_type          = "PER_USER"
      api_aggregate_type           = "PER_ENDPOINT"
    },
    # More than 10 unique sensitive values in 1 minute
    {
      threshold_config_type            = "VALUE_BASED"
      value_type                       = "SENSITIVE_PARAMS"
      unique_values_allowed            = 10
      duration                         = "PT1M"
      sensitive_params_evaluation_type = "ALL"
      user_aggregate_type              = "PER_USER"
      api_aggregate_type               = "PER_ENDPOINT"
    },
    # Dynamic: 10% above the 1 minute mean
    {
      threshold_config_type                     = "DYNAMIC"
      dynamic_mean_calculation_duration         = "PT1M"
      dynamic_duration                          = "PT1M"
      dynamic_percentage_exceeding_mean_allowed = 10
    },
  ]

  # Actions: Block user for 1 hour; severity High
  action = {
    action_type    = "BLOCK"
    duration       = "PT1H"
    event_severity = "HIGH"
  }

  sources = {
    # Payload: Data Sets / Data Types (required)
    data_set = [
      {
        data_sets_ids = data.traceable_datasets.dlp.data_set_ids
        data_location = "RESPONSE" # Data Location: Response
      }
    ]
    data_type = [
      {
        data_types_ids = data.traceable_data_types.dlp.data_type_ids
        # no data_location = Request & Response
      }
    ]

    # Payload: Request/Response/Attribute (optional)
    request_response = [
      # Dynamic ON: Attribute "user" Does not match exactly Request Cookie "session"
      {
        metadata_type = "TAG"
        key_operator  = "EQUALS"
        key_value     = "user"
        dynamic_match = {
          match_operator = "NOT_EQUAL"
          metadata_type  = "REQUEST_COOKIE"
          key_operator   = "EQUALS"
          key_value      = "session"
        }
      },
      # Dynamic OFF: Request Header "x-env" Matches exactly "prod"
      {
        metadata_type  = "REQUEST_HEADER"
        key_operator   = "EQUALS"
        key_value      = "x-env"
        value_operator = "EQUALS"
        value          = "prod"
      },
    ]

    # Source
    ip_address = {
      ip_address_list = ["10.0.0.1"]
      exclude         = true
    }
    ip_location_type = {
      ip_location_types = ["BOT"]
      exclude           = true
    }
    email_domain = {
      email_domain_regexes = [".*@example\\.com"]
      exclude              = true
    }
    user_id = {
      user_ids = ["test-user"]
      exclude  = true
    }
    user_agents = {
      user_agents_list = ["curl"]
      exclude          = true
    }
    ip_asn = {
      ip_asn_regexes = ["AS123"]
      exclude        = true
    }
    ip_connection_type = {
      ip_connection_type_list = ["RESIDENTIAL"]
      exclude                 = true
    }
    ip_organisation = {
      ip_organisation_regexes = ["example-org"]
      exclude                 = true
    }
    regions = {
      regions_ids = ["AF"]
      exclude     = true
    }
    ip_abuse_velocity = "LOW"
    ip_reputation     = "LOW"

    # Target Scope: API Endpoints
    endpoints = [
      "52223a50-9570-3123-8643-88782c9c1326",
      "7032e534-7090-328f-a141-3fdb128d2ff2",
    ]
  }
}

# Minimal rule using the Minimum Sensitivity option instead of picking data
# sets / data types. Target Scope: All Endpoints. Monitor only.
resource "traceable_data_loss_prevention_user_based" "min_sensitivity" {
  name         = "aditya tf dlp min sensitivity"
  enabled      = true
  environments = ["3095459266-custom-signature"]

  threshold_configs = [
    {
      threshold_config_type        = "ROLLING_WINDOW"
      rolling_window_count_allowed = 5
      rolling_window_duration      = "PT1M"
      user_aggregate_type          = "ACROSS_USERS"
      api_aggregate_type           = "ACROSS_ENDPOINTS"
    }
  ]

  action = {
    action_type    = "ALERT"
    event_severity = "MEDIUM"
  }

  sources = {
    min_sensitivity = {
      level         = "HIGH"    # LOW, MEDIUM, HIGH or CRITICAL
      data_location = "REQUEST" # omit for Request & Response
    }
  }
}
