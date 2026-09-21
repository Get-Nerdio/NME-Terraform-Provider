data "nme_linked_subscription" "example" {
  subscription_id = "96b0a29c-06b4-4a15-82f3-ae7d653980cd"
}

data "nme_linked_resource_group" "example" {
  subscription_id = data.nme_linked_subscription.example.id
  name            = "denver-test"
}

data "nme_linked_network" "example" {
  resource_group_id = data.nme_linked_resource_group.example.id
  name              = "vnet-avd"
  subnet            = "session-hosts"
}

output "linked_network_id" {
  value = data.nme_linked_network.example.id
}

output "linked_network_db_id" {
  value = data.nme_linked_network.example.db_id
}
