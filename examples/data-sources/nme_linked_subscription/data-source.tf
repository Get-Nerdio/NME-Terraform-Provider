data "nme_linked_subscription" "example" {
  subscription_id = "96b0a29c-06b4-4a15-82f3-ae7d653980cd"
}

output "subscription_id" {
  value = data.nme_linked_subscription.example.id
}

output "subscription_tenant_id" {
  value = data.nme_linked_subscription.example.tenant_id
}