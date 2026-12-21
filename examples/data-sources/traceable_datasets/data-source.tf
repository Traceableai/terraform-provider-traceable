data "traceable_datasets" "example" {
  data_sets = ["PII", "PCI"]
}

output "data_set_ids" {
  value = data.traceable_datasets.example.data_set_ids
}
