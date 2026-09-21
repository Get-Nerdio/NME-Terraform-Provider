resource "nme_scripted_action" "example" {
  name                  = "example-scripted-action"
  description           = "Example scripted action"
  script                = "Write-Output \"Hello from Nerdio Manager\""
  execution_mode        = "Combined"
  execution_environment = "CustomScript"
  execution_timeout     = 30

  tags = ["terraform", "example"]
}
