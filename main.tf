terraform {
  required_providers {
    traceable = {
      source = "terraform.local/local/traceable"
      version = "0.0.1"
    }
  }
}

variable "API_TOKEN" {
  type = string
}

provider "traceable" {
  platform_url="https://api-dev.traceable.ai"
  api_token = var.API_TOKEN
}

resource "traceable_api_naming" "test" {
  name = "adityatf27"
  disabled = false
  service_names=["nginx"]
  environment_names=[]
  values=["someval"]
  regexes=["nginx-traceshop"]
}

# Same rule as built in the UI (Create Rule: Rate Limiting) with every
# Payload variant, including the "Dynamic" toggle.
resource "traceable_rate_limiting" "ui_example" {
  name         = "eafaedf"
  description  = "sds"
  enabled      = true
  environments = ["3095459266-custom-signature"]

  # Conditions: Access Exceed 10 in 1 minute, Per User, Across all selected endpoints
  threshold_configs = [
    {
      threshold_config_type        = "ROLLING_WINDOW"
      rolling_window_count_allowed = 10
      rolling_window_duration      = "PT1M"
      user_aggregate_type          = "PER_USER"
      api_aggregate_type           = "ACROSS_ENDPOINTS"
    }
  ]

  # Actions: Do not block, monitor only; severity Low
  action = {
    action_type    = "ALERT"
    event_severity = "LOW"a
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
        key_operator  = "EQUALS"
        key_value     = "sdfsd"
        dynamic_match = {
          match_operator = "NOT_EQUAL"
          metadata_type  = "REQUEST_COOKIE"
          key_operator   = "EQUALS"
          key_value      = "sfdsc"
        }
      },
      # Dynamic OFF: Response Body Parameter, key Matches pattern "ade",
      # value Does not match pattern "afef"
      {
        metadata_type  = "RESPONSE_BODY_PARAMETER"
        key_operator   = "MATCHES_REGEX"
        key_value      = "ade"
        value_operator = "NOT_MATCH_REGEX"
        value          = "afef"
      },
      # Dynamic OFF: Attribute, key Does not match pattern "sfsd",
      # value Matches exactly "sdvsc"
      {
        metadata_type  = "TAG"
        key_operator   = "NOT_MATCH_REGEX"
        key_value      = "sfsd"
        value_operator = "EQUALS"
        value          = "sdvsc"
      },
    ]
  }
}
