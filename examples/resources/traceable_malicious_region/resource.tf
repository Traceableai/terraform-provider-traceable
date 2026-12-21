resource "traceable_malicious_region" "sample"{
    name = "mal_region"
    description = "traceable-des"
    enabled = true
    event_severity = "HIGH"
    duration = "PT1M"
    action = "ALERT"
    environments = ["env1","env2"]
    regions = ["AF","AW"]
}
