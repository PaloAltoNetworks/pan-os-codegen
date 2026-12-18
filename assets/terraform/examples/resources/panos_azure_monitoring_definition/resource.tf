variable "azure_client_secret" {
  type      = string
  sensitive = true
}

# Requires the Panorama plugin for Azure to be installed.
resource "panos_azure_monitoring_definition" "example" {
  location = {
    panorama = {}
  }

  name            = "example-monitoring"
  description     = "Example monitoring definition"
  enable          = true
  azure_locations = ["westeurope"]
  notify_group    = panos_azure_notify_group.example.name

  type = {
    azure_monitoring = {
      service_principal = panos_azure_service_principal.example.name
    }
  }
}

resource "panos_azure_service_principal" "example" {
  location = {
    panorama = {}
  }

  name            = "example-subscription"
  subscription_id = "00000000-0000-0000-0000-000000000001"
  tenant_id       = "00000000-0000-0000-0000-000000000002"
  client_id       = "00000000-0000-0000-0000-000000000003"
  client_secret   = var.azure_client_secret
}

resource "panos_azure_notify_group" "example" {
  location = {
    panorama = {}
  }

  name          = "example-notify-group"
  device_groups = [panos_device_group.example.name]

  tags = {
    select_all_tags = {}
  }
}

resource "panos_device_group" "example" {
  location = {
    panorama = {}
  }

  name = "example-device-group"
}
