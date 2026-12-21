resource "traceable_custom_signature" "test" {
  name         = "test-rule"         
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
  }

  action = {
    action_type    = "DETECTION_AND_BLOCKING" 
    duration       = "PT60S"  
    event_severity = "HIGH"   
  }
}
