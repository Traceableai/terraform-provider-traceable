data "traceable_endpoint_labels" "labels" {
  labels = ["External"]
}

resource "traceable_data_loss_prevention_user_based" "test" {
  name         = "sample-dlp-user-based-rule"
  description  = "Example DLP user-based rule"
  enabled      = true
  environments = ["dev", "prod"]

  action = {
    action_type    = "BLOCK"  
    duration     = "PT60S"
    event_severity = "MEDIUM"    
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
        endpoint_labels = data.traceable_endpoint_labels.labels.label_ids
       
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

    # UI "Minimum Sensitivity" instead of picking data sets / data types:
    # min_sensitivity = {
    #   level         = "HIGH"     # LOW, MEDIUM, HIGH or CRITICAL
    #   data_location = "RESPONSE" # omit for Request & Response
    # }
  }
}
