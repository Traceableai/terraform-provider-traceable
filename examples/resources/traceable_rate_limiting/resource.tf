resource "traceable_rate_limiting" "test"{
    name = "test-rule"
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
        event_severity = "MEDIUM"
        duration="PT1M"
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
            },
            # Dynamic (UI "Dynamic" toggle on): compare two keys with each other.
            # Fires when the "user" attribute does not match the "session_user" request cookie.
            {
                metadata_type = "TAG"
                key_operator  = "EQUALS"
                key_value     = "user"
                dynamic_match = {
                    match_operator = "NOT_EQUAL"
                    metadata_type  = "REQUEST_COOKIE"
                    key_operator   = "EQUALS"
                    key_value      = "session_user"
                }
            }
        ]
    }
}
