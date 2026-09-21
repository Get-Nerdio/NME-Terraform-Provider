data "nme_ad_config" "example_by_name" {
  friendly_name = "My AD Config"
}

data "nme_ad_config" "example_by_id" {
  id = 1
}

output "ad_config_domain" {
  value = data.nme_ad_config.example_by_name.domain
}
