data "nme_scripted_action_group" "example" {
  name = "example-scripted-action-group"
}

output "scripted_action_group_id" {
  value = data.nme_scripted_action_group.example.id
}
