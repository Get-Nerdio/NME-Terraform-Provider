data "nme_linked_subscription" "example" {
  subscription_id = "96b0a29c-06b4-4a15-82f3-ae7d653980cd"
}

resource "nme_linked_resource_group" "example" {
  subscription_id = data.nme_linked_subscription.example.id
  name            = "denver-test"
  is_default      = false
}

resource "nme_workspace" "example" {
  resource_group_id = nme_linked_resource_group.example.id
  name              = "tf-test-workspace"
  location          = "westeurope"
  deployment_scope  = "Geographical"
  friendly_name     = "TF Test Workspace"
  description       = "Terraform-managed workspace for tests"
}
