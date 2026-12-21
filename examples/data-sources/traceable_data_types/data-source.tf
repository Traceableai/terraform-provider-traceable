data "traceable_data_types" "example" {
  data_types = ["Email", "Credit Card Number"]
}

output "data_type_ids" {
  value = data.traceable_data_types.example.data_type_ids
}
