data "azuread_group" "example" {
  display_name = "AVD Desktop Users"
}

data "nme_user_assignment" "example" {
  object_id = data.azuread_group.example.object_id
}

output "assignment_role" {
  value = data.nme_user_assignment.example.role
}

output "assigned_workspace_ids" {
  value = [for workspace in data.nme_user_assignment.example.avd_workspaces : workspace.workspace_id]
}
