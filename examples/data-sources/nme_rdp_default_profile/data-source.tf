data "nme_rdp_default_profile" "example" {}

output "rdp_default_profile_id" {
  value = data.nme_rdp_default_profile.example.profile_id
}
