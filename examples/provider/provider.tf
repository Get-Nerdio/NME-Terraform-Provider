terraform {
  required_providers {
    nme = {
      source  = "nerdio/nme"
      version = "0.0.1"
    }
  }
}

variable "nme_base_url" {
  type        = string
  description = "Base URL for the NME API."
}

variable "nme_tenant_id" {
  type        = string
  description = "Microsoft Entra tenant ID used for OAuth client credentials."
}

variable "nme_client_id" {
  type        = string
  description = "Client ID used for OAuth client credentials."
}

variable "nme_client_secret" {
  type        = string
  description = "Client secret used for OAuth client credentials."
  sensitive   = true
}

variable "nme_scope" {
  type        = string
  description = "OAuth scope for the NME API, for example api://<application-id>/.default."
}

provider "nme" {
  base_url      = var.nme_base_url
  tenant_id     = var.nme_tenant_id
  client_id     = var.nme_client_id
  client_secret = var.nme_client_secret
  scope         = var.nme_scope
}
