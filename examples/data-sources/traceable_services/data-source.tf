# Only the first 100 services seen in the last 7 days are searched.
data "traceable_services" "example" {
  services = ["checkout-service", "payments-service"]
}

output "service_ids" {
  value = data.traceable_services.example.service_ids
}
