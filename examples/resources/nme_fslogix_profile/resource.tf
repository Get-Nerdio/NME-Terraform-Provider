resource "nme_fslogix_profile" "example" {
  name              = "fslogix-example"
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
