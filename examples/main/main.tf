terraform {
  required_providers {
    nme = {
      source  = "nerdio/nme"
      version = "0.0.1"
    }
  }
}

variable "fslogix_profile_name" {
  type        = string
  description = "Name of the single FSLogix profile to find."
  default    = "Default profile"
}

provider "nme" {}

data "nme_fslogix_profile" "selected" {
  name = var.fslogix_profile_name
}

resource "nme_fslogix_profile" "example" {
  name              = "fslogix-example-2"
  is_default        = false
  cloud_cache       = true
  page_blobs        = false
  entra_id_kerberos = false
  redirections_xml  = <<-XML
    <FrxProfileFolderRedirection ExcludeCommonFolders="0">
    </FrxProfileFolderRedirection>
  XML

  installer = {
    version      = ""
    force_update = false
  }

  profile_container = {
    locations = ["\\\\storage.file.core.windows.net\\fslogix-profiles"]
    options   = ""
  }

  office_container = {
    locations = []
    options   = ""
  }

  exclusions = {
    exclusion_mode           = "None"
    excluded_domain_accounts = []
  }

  cloud_cache_registry_options = {
    common            = "\"SilenceACLWarning\"=dword:1"
    profile_container = "\"ClearCacheOnLogoff\"=dword:00000001"
    office_container  = "\"ClearCacheOnLogoff\"=dword:00000001"
  }

  app_service_registry_options = {
    registry_options_mode = "Apply"
    registry_options      = "\"CleanupInvalidSessions\"=dword:1"
  }

  log_registry_options = {
    registry_options_mode = "Apply"
    registry_options      = "\"LoggingEnabled\"=dword:1"
  }
}

data "nme_ad_config" "by_id" {
  id = 1
}

output "ad_config_domain" {
  value = {
       domain = data.nme_ad_config.by_id.domain
      	friendly_name = data.nme_ad_config.by_id.friendly_name
  }
}

output "fslogix_profile" {
  value = {
    id                          = data.nme_fslogix_profile.selected.id
    name                        = data.nme_fslogix_profile.selected.name
    is_default                  = data.nme_fslogix_profile.selected.is_default
    cloud_cache                 = data.nme_fslogix_profile.selected.cloud_cache
    profile_container_locations = data.nme_fslogix_profile.selected.profile_container.locations
  }
}


resource "nme_auto_scale_profile" "example" {
  name        = "Example Profile"
  mode        = "Default"
  description = "An example auto scale profile"

  default = {
    avd_properties = {
      start_vm_on_connect   = true
      max_sessions_per_host = 10
      load_balancing        = "BreadthFirst"
    }

    size = {
      active_host_type       = "Running"
      host_pool_capacity     = 5
      min_active_hosts_count = 1
      burst_capacity         = 2
    }

    triggers = [
      {
        trigger_type = "CPUUsage"
        cpu = {
          scale_out = {
            host_change_count             = 1
            value                         = 80
            average_time_range_in_minutes = 5
          }
          scale_in = {
            host_change_count             = 1
            value                         = 20
            average_time_range_in_minutes = 15
          }
        }
      }
    ]

    scale_in_policy = {
      restriction = {
        enable           = false
        put_to_drain_mode = false
      }
      aggressiveness = "Medium"
      messaging = {
        minutes_before_remove = 5
        message               = "Your session will end soon."
      }
    }

    rolling_drain_mode = {
      is_enabled = false
      windows    = []
    }

    pre_stage = {
      enable = false
    }

    auto_heal = {
      enable = false
    }
  }
}
