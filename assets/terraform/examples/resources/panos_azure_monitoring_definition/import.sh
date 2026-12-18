# An Azure monitoring definition can be imported by providing the following base64 encoded object as the ID
# {
#   location = {
#     panorama = {
#       panorama_device = "localhost.localdomain"
#     }
#   }
#
#   name = "example-monitoring"
# }
terraform import panos_azure_monitoring_definition.example $(echo '{"location":{"panorama":{"panorama_device":"localhost.localdomain"}},"name":"example-monitoring"}' | base64)
