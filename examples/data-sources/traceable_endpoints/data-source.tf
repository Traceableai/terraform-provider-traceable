# Only the first 100 live-traffic endpoints seen in the last 7 days are searched.
data "traceable_endpoints" "example" {
  endpoints = ["GET /api/v1/users", "POST /api/v1/orders"]
}

output "endpoint_ids" {
  value = data.traceable_endpoints.example.endpoint_ids
}
