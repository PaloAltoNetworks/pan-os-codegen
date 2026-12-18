variable "aks_credentials" {
  description = "Kubernetes service account credentials in JSON format."
  type        = string
  sensitive   = true
}

# Requires the Panorama plugin for Azure to be installed.
resource "panos_azure_aks_cluster" "example" {
  location = {
    panorama = {}
  }

  name        = "example-cluster"
  description = "Example AKS cluster"
  fqdn        = "example.hcp.westeurope.azmk8s.io"

  aks_creds = {
    aks_creds_file = var.aks_credentials
  }

  tags = [
    {
      name      = "frontend"
      namespace = "default"
      selector  = "app=frontend"
      apply_on  = "service"
    }
  ]
}
