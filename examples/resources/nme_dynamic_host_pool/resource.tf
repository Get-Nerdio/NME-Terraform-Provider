data "nme_linked_subscription" "example" {
  subscription_id = "96b0a29c-06b4-4a15-82f3-ae7d653980cd"
}

data "nme_linked_resource_group" "example" {
  subscription_id = data.nme_linked_subscription.example.id
  name            = "denver-test"
}

data "nme_linked_resource_group" "session_hosts" {
  subscription_id = data.nme_linked_subscription.example.id
  name            = "denver-session-hosts"
}

data "nme_linked_network" "session_hosts" {
  subscription_id     = data.nme_linked_subscription.example.id
  resource_group_name = "denver-network"
  name                = "denver-vnet"
  subnet              = "default"
}

data "nme_workspace" "example" {
  resource_group_id = data.nme_linked_resource_group.example.id
  name              = "tf-test-workspace"
}

data "nme_ad_config" "example" {
  friendly_name = "Default AD configuration"
}

data "nme_fslogix_profile" "example" {
  name = "Default FSLogix profile"
}

data "nme_auto_scale_profile" "example" {
  name = "Default Auto Scale profile"
}

data "nme_scripted_action_profile" "example" {
  name = "Default scripted action profile"
}

resource "nme_dynamic_host_pool" "example" {
  resource_group_id   = data.nme_linked_resource_group.example.id
  name                = "tf-dynamic-host-pool"
  description         = "Terraform-managed dynamic host pool"
  friendly_name       = "TF Dynamic Host Pool"
  host_pool_type      = "Pooled"
  app_group_type      = "Desktop"
  load_balancer_type  = "DepthFirst"
  max_session_limit   = 16
  validation_env      = false
  start_vm_on_connect = true
  app_group_name      = "tf-dynamic-desktop"

  workspace = {
    id = data.nme_workspace.example.id
  }

  active_directory = {
    id = data.nme_ad_config.example.id
  }

  fslogix = {
    enabled = true
    id      = data.nme_fslogix_profile.example.id
  }

  auto_scale = {
    enabled     = true
    profile_id  = data.nme_auto_scale_profile.example.id
    timezone_id = "Pacific Standard Time"

    vm_template = {
      prefix            = "tfhp"
      size              = "Standard_D4s_v5"
      image             = "MicrosoftWindowsDesktop/windows-11/win11-23h2-avd/latest"
      storage_type      = "Premium_LRS"
      resource_group_id = data.nme_linked_resource_group.session_hosts.id
      linked_network_id = data.nme_linked_network.session_hosts.id
      disk_size         = 128
    }
  }

  session_timeout = {
    enabled                = true
    max_idle_time          = 30
    max_disconnection_time = 60
  }

  tracking = {
    cpu_usage = true
    ram_usage = true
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
    enable_vm_deallocation         = true
    preferred_disk_controller_type = "NVMe"
    patch_orchestration            = "AutomaticByPlatform"
    enable_hevc                    = true
    enable_appv_client_service     = true
  }

  tags = {
    managed_by = "terraform"
  }
}
