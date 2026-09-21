data "nme_scripted_action_profile" "example" {
  name = "example-scripted-action-profile"
}

output "scripted_action_profile_id" {
  value = data.nme_scripted_action_profile.example.id
}
