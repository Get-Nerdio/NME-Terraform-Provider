resource "nme_scripted_action" "profile_action" {
  name                  = "example-profile-action"
  description           = "Example action for a scripted action profile"
  script                = "param([string]$Message) Write-Output $Message"
  execution_mode        = "Combined"
  execution_environment = "CustomScript"
  execution_timeout     = 30
}

resource "nme_scripted_action_profile" "example" {
  name        = "example-scripted-action-profile"
  description = "Example scripted action profile"

  configurations = {
    on_vm_create = {
      enabled          = false
      scripted_actions = []
    }

    on_host_create = {
      enabled          = false
      scripted_actions = []
    }

    on_start = {
      enabled    = true
      on_failure = "DrainMode"
      scripted_actions = [
        {
          type = "Action"
          id   = nme_scripted_action.profile_action.id
          params = {
            Message = {
              value = "Hello from a scripted action profile"
            }
          }
        }
      ]
    }

    on_stop = {
      enabled          = false
      scripted_actions = []
    }

    on_remove = {
      enabled          = false
      scripted_actions = []
    }
  }
}
