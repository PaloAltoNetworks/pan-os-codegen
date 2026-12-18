# An Azure service principal can be imported by providing the following base64 encoded object as the ID
# {
#   location = {
#     panorama = {
#       panorama_device = "localhost.localdomain"
#     }
#   }
#
#   name = "example-subscription"
# }
terraform import panos_azure_service_principal.example $(echo '{"location":{"panorama":{"panorama_device":"localhost.localdomain"}},"name":"example-subscription"}' | base64)
