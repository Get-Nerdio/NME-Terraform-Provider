data "nme_vm_deployment_profile" "example_by_name" {
  name = "example-vm-deployment-profile"
}

data "nme_vm_deployment_profile" "example_by_id" {
  id = 1
}

output "vm_deployment_profile_id" {
  value = data.nme_vm_deployment_profile.example_by_id.id
}
