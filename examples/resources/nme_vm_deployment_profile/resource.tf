resource "nme_vm_deployment_profile" "example" {
  name        = "example-vm-deployment-profile"
  description = "Example VM deployment profile"

  configuration = {
    apply_virtual_desktop_optimizations = true
    accelerated_networking_enabled      = true
    force_vm_restart                    = true
    enable_timezone_redirection         = true
    vm_timezone                         = "UTC"
    install_gpu_drivers                 = false
    hci_gpu_allocation_mode             = "None"
    use_availability_zones              = false
    availability_zones                  = []
    shadow_user_assignments             = []
    is_shadow_users_enabled             = false
    enable_vm_deallocation              = true
    install_certificates                = false
    certificates                        = {}
    enable_appv_client_service          = true
    run_app_policies                    = false
    always_prompt_for_password          = false
    security_type                       = "TrustedLaunch"
    secure_boot_enabled                 = true
    vtpm_enabled                        = true
    integrity_monitoring                = false
    encryption_at_host                  = true
    confidential_disk_encryption        = false
    disk_encryption_set_ids             = []
    use_dedicated_hosts                 = false
    hibernation_mode                    = "Disabled"
    boot_diagnostics_enabled            = true
    boot_diagnostics_storage_ids        = []

    watermarking = {
      enabled       = false
      scale         = 1
      opacity       = 0
      width_factor  = 0
      height_factor = 0
    }

    entra_id_groups                 = []
    compliance_enforcement          = "None"
    entra_device_timeout_in_minutes = 30
    capacity_reservation_group_ids  = []
    preferred_disk_controller_type  = "SCSI"
    proximity_placement_group_ids   = []
    patch_orchestration             = "Default"
    application_security_group_ids  = []
    user_assigned_identity_ids      = []
    enable_hevc                     = false
  }
}
