data "azuread_user" "example" {
  user_principal_name = "admin@contoso.com"
}

data "nme_workspace" "example" {
  resource_group_id = "/subscriptions/96b0a29c-06b4-4a15-82f3-ae7d653980cd/resourceGroups/denver-test"
  name              = "tf-test-workspace"
}

resource "nme_user_assignment" "example" {
  object_id = data.azuread_user.example.object_id

  avd_workspaces = [
    {
      workspace_id = data.nme_workspace.example.id
    }
  ]
}
