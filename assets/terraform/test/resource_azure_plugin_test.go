package provider_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// testAccAzurePluginSkip skips the test unless PANOS_TEST_AZURE_PLUGIN is set, as
// Panorama rejects this configuration unless the plugin for Azure is installed.
func testAccAzurePluginSkip(t *testing.T) {
	t.Helper()
	if os.Getenv("PANOS_TEST_AZURE_PLUGIN") == "" {
		t.Skip("PANOS_TEST_AZURE_PLUGIN must be set to run Azure plugin tests")
	}
}

func TestAccAzurePlugin(t *testing.T) {
	testAccAzurePluginSkip(t)
	t.Parallel()

	prefix := fmt.Sprintf("test-acc-%s", acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum))

	step := func(secret, clientId string) resource.TestStep {
		return resource.TestStep{
			Config: testAccAzurePluginTmpl,
			ConfigVariables: map[string]config.Variable{
				"prefix":        config.StringVariable(prefix),
				"client_secret": config.StringVariable(secret),
				"client_id":     config.StringVariable(clientId),
			},
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue(
					"panos_azure_service_principal.sp",
					tfjsonpath.New("description"),
					knownvalue.StringExact("service principal"),
				),
				statecheck.ExpectKnownValue(
					"panos_azure_monitoring_definition.md",
					tfjsonpath.New("description"),
					knownvalue.StringExact("monitoring definition"),
				),
				statecheck.ExpectKnownValue(
					"panos_azure_monitoring_definition.md",
					tfjsonpath.New("enable"),
					knownvalue.Bool(false),
				),
				statecheck.ExpectKnownValue(
					"panos_azure_monitoring_definition.md",
					tfjsonpath.New("azure_locations"),
					knownvalue.ListExact([]knownvalue.Check{
						knownvalue.StringExact("westeurope"),
					}),
				),
				statecheck.ExpectKnownValue(
					"panos_azure_service_principal.sp",
					tfjsonpath.New("subscription_id"),
					knownvalue.StringExact("00000000-0000-0000-0000-000000000001"),
				),
				statecheck.ExpectKnownValue(
					"panos_azure_service_principal.sp",
					tfjsonpath.New("tenant_id"),
					knownvalue.StringExact("00000000-0000-0000-0000-000000000002"),
				),
				statecheck.ExpectKnownValue(
					"panos_azure_service_principal.sp",
					tfjsonpath.New("client_id"),
					knownvalue.StringExact(clientId),
				),
				statecheck.ExpectKnownValue(
					"panos_azure_service_principal.sp",
					tfjsonpath.New("client_secret"),
					knownvalue.StringExact(secret),
				),
				statecheck.ExpectKnownValue(
					"panos_azure_notify_group.ng",
					tfjsonpath.New("device_groups"),
					knownvalue.ListExact([]knownvalue.Check{
						knownvalue.StringExact(prefix + "-dg"),
					}),
				),
				statecheck.ExpectKnownValue(
					"panos_azure_notify_group.ng",
					tfjsonpath.New("tags").AtMapKey("select_all_tags"),
					knownvalue.ObjectExact(map[string]knownvalue.Check{}),
				),
				statecheck.ExpectKnownValue(
					"panos_azure_monitoring_definition.md",
					tfjsonpath.New("type").AtMapKey("azure_monitoring").AtMapKey("service_principal"),
					knownvalue.StringExact(prefix+"-sp"),
				),
				statecheck.ExpectKnownValue(
					"panos_azure_monitoring_definition.md",
					tfjsonpath.New("notify_group"),
					knownvalue.StringExact(prefix+"-ng"),
				),
			},
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			step("first-secret", "00000000-0000-0000-0000-000000000003"),
			step("second-secret", "00000000-0000-0000-0000-000000000003"),
			step("second-secret", "00000000-0000-0000-0000-000000000004"),
		},
	})
}

const testAccAzurePluginTmpl = `
variable "prefix" { type = string }
variable "client_id" { type = string }
variable "client_secret" {
  type      = string
  sensitive = true
}

resource "panos_device_group" "dg" {
  location = { panorama = {} }
  name     = "${var.prefix}-dg"
}

resource "panos_azure_service_principal" "sp" {
  location = { panorama = {} }

  name            = "${var.prefix}-sp"
  description     = "service principal"
  subscription_id = "00000000-0000-0000-0000-000000000001"
  tenant_id       = "00000000-0000-0000-0000-000000000002"
  client_id       = var.client_id
  client_secret   = var.client_secret
}

resource "panos_azure_notify_group" "ng" {
  location = { panorama = {} }

  name          = "${var.prefix}-ng"
  device_groups = [panos_device_group.dg.name]
  tags          = { select_all_tags = {} }
}

resource "panos_azure_monitoring_definition" "md" {
  location = { panorama = {} }

  name            = "${var.prefix}-md"
  description     = "monitoring definition"
  enable          = false
  azure_locations = ["westeurope"]
  notify_group    = panos_azure_notify_group.ng.name
  type = {
    azure_monitoring = {
      service_principal = panos_azure_service_principal.sp.name
    }
  }
}
`

func TestAccAzurePlugin_CustomTags(t *testing.T) {
	testAccAzurePluginSkip(t)
	t.Parallel()

	prefix := fmt.Sprintf("test-acc-%s", acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccAzurePluginCustomTagsTmpl,
				ConfigVariables: map[string]config.Variable{
					"prefix": config.StringVariable(prefix),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"panos_azure_notify_group.ng",
						tfjsonpath.New("tags").AtMapKey("custom_tags"),
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"user_tags": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.StringExact("environment"),
							}),
							"predefined_tags": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.StringExact("azure.vm-name"),
								knownvalue.StringExact("azure.region"),
							}),
						}),
					),
				},
			},
		},
	})
}

const testAccAzurePluginCustomTagsTmpl = `
variable "prefix" { type = string }

resource "panos_device_group" "dg" {
  location = { panorama = {} }
  name     = "${var.prefix}-dg"
}

resource "panos_azure_notify_group" "ng" {
  location = { panorama = {} }

  name          = "${var.prefix}-ng"
  device_groups = [panos_device_group.dg.name]
  tags = {
    custom_tags = {
      user_tags       = ["environment"]
      predefined_tags = ["azure.vm-name", "azure.region"]
    }
  }
}
`

func TestAccAzurePlugin_AksCluster(t *testing.T) {
	testAccAzurePluginSkip(t)
	t.Parallel()

	prefix := fmt.Sprintf("test-acc-%s", acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccAzurePluginAksClusterTmpl,
				ConfigVariables: map[string]config.Variable{
					"prefix": config.StringVariable(prefix),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"panos_azure_aks_cluster.aks",
						tfjsonpath.New("description"),
						knownvalue.StringExact("aks cluster"),
					),
					statecheck.ExpectKnownValue(
						"panos_azure_aks_cluster.aks",
						tfjsonpath.New("fqdn"),
						knownvalue.StringExact("test.hcp.westeurope.azmk8s.io"),
					),
					statecheck.ExpectKnownValue(
						"panos_azure_aks_cluster.aks",
						tfjsonpath.New("tags"),
						knownvalue.ListExact([]knownvalue.Check{
							knownvalue.ObjectExact(map[string]knownvalue.Check{
								"name":      knownvalue.StringExact("frontend"),
								"namespace": knownvalue.StringExact("default"),
								"selector":  knownvalue.StringExact("app=frontend"),
								"apply_on":  knownvalue.StringExact("service"),
							}),
						}),
					),
					statecheck.ExpectKnownValue(
						"panos_azure_monitoring_definition.md",
						tfjsonpath.New("type").AtMapKey("aks_cluster_monitoring").AtMapKey("aks_cluster"),
						knownvalue.StringExact(prefix+"-aks"),
					),
				},
			},
		},
	})
}

const testAccAzurePluginAksClusterTmpl = `
variable "prefix" { type = string }

resource "panos_device_group" "dg" {
  location = { panorama = {} }
  name     = "${var.prefix}-dg"
}

resource "panos_azure_notify_group" "ng" {
  location = { panorama = {} }

  name          = "${var.prefix}-ng"
  device_groups = [panos_device_group.dg.name]
  tags          = { select_all_tags = {} }
}

resource "panos_azure_aks_cluster" "aks" {
  location = { panorama = {} }

  name        = "${var.prefix}-aks"
  description = "aks cluster"
  fqdn        = "test.hcp.westeurope.azmk8s.io"

  aks_creds = {
    aks_creds_file = jsonencode({
      apiVersion = "v1"
      kind       = "Secret"
      metadata   = { name = "test", namespace = "kube-system" }
      type       = "kubernetes.io/service-account-token"
      data       = { token = base64encode("dummy"), namespace = base64encode("kube-system") }
    })
  }

  tags = [{
    name      = "frontend"
    namespace = "default"
    selector  = "app=frontend"
    apply_on  = "service"
  }]
}

resource "panos_azure_monitoring_definition" "md" {
  location = { panorama = {} }

  name         = "${var.prefix}-md"
  enable       = false
  notify_group = panos_azure_notify_group.ng.name
  type = {
    aks_cluster_monitoring = {
      aks_cluster = panos_azure_aks_cluster.aks.name
    }
  }
}
`
