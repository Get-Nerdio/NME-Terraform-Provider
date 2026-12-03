data "nme_auto_scale_profile" "example_by_name" {
  name = "Default profile example"
}

data "nme_auto_scale_profile" "example_by_id" {
  id = 1
}

output "auto_scale_profile_mode" {
  value = data.nme_auto_scale_profile.example_by_name.mode
}

output "auto_scale_method" {
  value = data.nme_auto_scale_profile.example_by_name.default.auto_scale_method
}