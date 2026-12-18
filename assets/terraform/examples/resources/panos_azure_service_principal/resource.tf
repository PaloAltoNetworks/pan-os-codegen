variable "azure_client_secret" {
  type      = string
  sensitive = true
}

# Requires the Panorama plugin for Azure to be installed.
resource "panos_azure_service_principal" "example" {
  location = {
    panorama = {}
  }

  name            = "example-subscription"
  description     = "Example subscription"
  subscription_id = "00000000-0000-0000-0000-000000000001"
  tenant_id       = "00000000-0000-0000-0000-000000000002"
  client_id       = "00000000-0000-0000-0000-000000000003"
  client_secret   = var.azure_client_secret
}
