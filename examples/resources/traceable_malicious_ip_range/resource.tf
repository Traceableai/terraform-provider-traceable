resource "traceable_malicious_ip_range" "block_sample"{
    name = "traceable-source"
    description = "traceable-des"
    enabled = true
    event_severity = "LOW"
    duration = "PT1M"
    action = "BLOCK_ALL_EXCEPT"
    ip_range = ["192.168.1.1","192.168.1.2"]
    environments = ["env1","env2"]
}
