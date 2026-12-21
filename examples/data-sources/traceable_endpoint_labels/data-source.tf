data "traceable_endpoint_labels" "example" {
  labels = ["External", "Critical"]
}

output "label_ids" {
  value = data.traceable_endpoint_labels.example.label_ids
}
