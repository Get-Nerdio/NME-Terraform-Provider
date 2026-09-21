data "nme_scripted_action" "example" {
  name = "example-scripted-action"
}

output "scripted_action_id" {
  value = data.nme_scripted_action.example.id
}
