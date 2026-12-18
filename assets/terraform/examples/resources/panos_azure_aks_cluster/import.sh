# An Azure AKS cluster can be imported by providing the following base64 encoded object as the ID
# {
#   location = {
#     panorama = {
#       panorama_device = "localhost.localdomain"
#     }
#   }
#
#   name = "example-cluster"
# }
terraform import panos_azure_aks_cluster.example $(echo '{"location":{"panorama":{"panorama_device":"localhost.localdomain"}},"name":"example-cluster"}' | base64)
