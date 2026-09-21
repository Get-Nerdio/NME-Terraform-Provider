data "nme_fslogix_profile" "example_by_name" {
  name = "fslogix-example"
}

data "nme_fslogix_profile" "example_by_id" {
  id = 1
}


output "fslogix_profile_id" {
  value = data.nme_fslogix_profile.example_by_id.id
}
