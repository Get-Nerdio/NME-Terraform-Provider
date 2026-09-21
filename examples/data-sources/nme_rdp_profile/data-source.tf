data "nme_rdp_profile" "example_by_name" {
  name = "example-rdp-profile"
}

data "nme_rdp_profile" "example_by_id" {
  id = 1
}

output "rdp_profile_id" {
  value = data.nme_rdp_profile.example_by_id.id
}
