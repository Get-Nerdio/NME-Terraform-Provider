data "nme_linked_subscription" "example" {
  subscription_id = "96b0a29c-06b4-4a15-82f3-ae7d653980cd"
}

data "nme_linked_resource_group" "example" {
  subscription_id = data.nme_linked_subscription.example.id
  name            = "denver-test"
}

output "linked_resource_group_id" {
  value = data.nme_linked_resource_group.example.id
}

output "linked_resource_group_db_id" {
  value = data.nme_linked_resource_group.example.db_id
}