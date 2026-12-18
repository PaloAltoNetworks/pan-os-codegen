# Requires the Panorama plugin for Azure to be installed.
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
