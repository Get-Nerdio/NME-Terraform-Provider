resource "nme_scripted_action" "example" {
  name                  = "example-group-action"
  description           = "Example action for a scripted action group"
  script                = "param([string]$Message) Write-Output $Message"
  execution_mode        = "Combined"
  execution_environment = "CustomScript"
  execution_timeout     = 30
}

resource "nme_scripted_action_group" "example" {
  name        = "example-scripted-action-group"
  description = "Example scripted action group"
  tags        = ["terraform", "example"]

  scripted_actions = [
    {
      scripted_action_id = nme_scripted_action.example.id
      default_params = {
        Message = {
          value = "Hello from a scripted action group"
        }
      }
    }
  ]
}
