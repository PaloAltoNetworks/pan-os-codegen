# An Azure notify group can be imported by providing the following base64 encoded object as the ID
# {
#   location = {
#     panorama = {
#       panorama_device = "localhost.localdomain"
#     }
#   }
#
#   name = "example-notify-group"
# }
terraform import panos_azure_notify_group.example $(echo '{"location":{"panorama":{"panorama_device":"localhost.localdomain"}},"name":"example-notify-group"}' | base64)
