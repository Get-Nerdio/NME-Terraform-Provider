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
  description       = "Terraform-managed workspace for host pools"
}

data "nme_ad_config" "example" {
  friendly_name = "Default AD configuration"
}

data "nme_fslogix_profile" "example" {
  name = "Default FSLogix profile"
}

data "nme_scripted_action_profile" "example" {
  name = "Default scripted action profile"
}

resource "nme_static_host_pool" "example" {
  resource_group_id   = nme_linked_resource_group.example.id
  name                = "tf-static-host-pool"
  description         = "Terraform-managed static host pool"
  friendly_name       = "TF Static Host Pool"
  host_pool_type      = "Pooled"
  app_group_type      = "Desktop"
  load_balancer_type  = "BreadthFirst"
  max_session_limit   = 10
  validation_env      = false
  start_vm_on_connect = true
  app_group_name      = "tf-static-desktop"

  workspace = {
    id = nme_workspace.example.id
  }

  active_directory = {
    id = data.nme_ad_config.example.id
  }

  fslogix = {
    enabled = true
    id      = data.nme_fslogix_profile.example.id
  }

  session_timeout = {
    enabled             = true
    max_idle_time       = 30
    max_connection_time = 0
  }

  tracking = {
    cpu_usage               = true
    ram_usage               = true
    average_active_sessions = true
  }

  backup = {
    mode = "TurnOn"
  }

  console_connect = {
    enabled = true
    region  = "US"
  }

  scripted_actions = {
    profile_id = data.nme_scripted_action_profile.example.id
  }

  vm_deployment = {
    accelerated_networking_enabled = true
    enable_timezone_redirection    = true
    vm_timezone                    = "Pacific Standard Time"
    rdp_shortpath                  = "ForceEnable"
    security_type                  = "TrustedLaunch"
    secure_boot_enabled            = true
    vtpm_enabled                   = true
    enable_hevc                    = true
  }

  agent_update = {
    type      = "Scheduled"
    time_zone = "Pacific Standard Time"

    primary_window = {
      day_of_week = 0
      hour        = 2
    }
  }

  tags = {
    managed_by = "terraform"
  }
}

resource "nme_static_host_pool" "personal" {
  resource_group_id   = nme_linked_resource_group.example.id
  name                = "tf-personal-host-pool"
  description         = "Terraform-managed personal host pool"
  friendly_name       = "TF Personal Host Pool"
  host_pool_type      = "Personal"
  app_group_type      = "Desktop"
  load_balancer_type  = "Persistent"
  assignment_type     = "Direct"
  validation_env      = false
  start_vm_on_connect = true
  app_group_name      = "tf-personal-desktop"

  workspace = {
    id = nme_workspace.example.id
  }

  tags = {
    managed_by = "terraform"
  }
}
