package provider_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// Persistent dynamic IP and port source translation, with a translated address
// list and with an interface address, must round-trip through create, plan and import.
func TestAccNatPolicy_PersistentDynamicIpAndPort(t *testing.T) {
	t.Parallel()

	nameSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	prefix := fmt.Sprintf("test-acc-%s", nameSuffix)

	variables := map[string]config.Variable{
		"prefix": config.StringVariable(prefix),
	}

	persistent := func(idx int) tfjsonpath.Path {
		return tfjsonpath.New("rules").AtSliceIndex(idx).
			AtMapKey("source_translation").
			AtMapKey("persistent_dynamic_ip_and_port")
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProtoV6ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config:          natPolicyPersistentDippTmpl,
				ConfigVariables: variables,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"panos_nat_policy.policy",
						persistent(0).AtMapKey("translated_address"),
						knownvalue.ListExact([]knownvalue.Check{
							knownvalue.StringExact("172.24.73.0/24"),
						}),
					),
					statecheck.ExpectKnownValue(
						"panos_nat_policy.policy",
						persistent(1).AtMapKey("interface_address").AtMapKey("interface"),
						knownvalue.StringExact("ethernet1/1"),
					),
				},
			},
			{
				Config:             natPolicyPersistentDippTmpl,
				ConfigVariables:    variables,
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				// Forget the rulebase without deleting it, so the next step imports
				// the rules as they are stored on the server.
				Config:          natPolicyPersistentDippForgetTmpl,
				ConfigVariables: variables,
			},
			{
				Config:             natPolicyPersistentDippTmpl,
				ConfigVariables:    variables,
				ResourceName:       "panos_nat_policy.policy",
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateIdFunc: func(_ *terraform.State) (string, error) {
					return natPolicyPersistentDippImportID(prefix)
				},
			},
			{
				Config:             natPolicyPersistentDippTmpl,
				ConfigVariables:    variables,
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func natPolicyPersistentDippImportID(prefix string) (string, error) {
	importState := map[string]any{
		"location": map[string]any{
			"device_group": map[string]any{
				"panorama_device": "localhost.localdomain",
				"name":            fmt.Sprintf("%s-dg", prefix),
				"rulebase":        "pre-rulebase",
			},
		},
		"names": []string{
			fmt.Sprintf("%s-translated", prefix),
			fmt.Sprintf("%s-interface", prefix),
		},
	}

	marshalled, err := json.Marshal(importState)
	if err != nil {
		return "", fmt.Errorf("failed to marshal import state into JSON: %w", err)
	}

	return base64.StdEncoding.EncodeToString(marshalled), nil
}

const natPolicyPersistentDippTmpl = `
variable "prefix" { type = string }

resource "panos_device_group" "dg" {
  location = { panorama = {} }

  name = format("%s-dg", var.prefix)
}

resource "panos_nat_policy" "policy" {
  location = { device_group = { name = resource.panos_device_group.dg.name } }

  rules = [
    {
      name                  = format("%s-translated", var.prefix)
      source_zones          = ["any"]
      source_addresses      = ["any"]
      destination_zone      = ["external"]
      destination_addresses = ["any"]

      source_translation = {
        persistent_dynamic_ip_and_port = {
          translated_address = ["172.24.73.0/24"]
        }
      }
    },
    {
      name                  = format("%s-interface", var.prefix)
      source_zones          = ["any"]
      source_addresses      = ["any"]
      destination_zone      = ["external"]
      destination_addresses = ["any"]

      source_translation = {
        persistent_dynamic_ip_and_port = {
          interface_address = {
            interface = "ethernet1/1"
          }
        }
      }
    },
  ]
}
`

const natPolicyPersistentDippForgetTmpl = `
variable "prefix" { type = string }

resource "panos_device_group" "dg" {
  location = { panorama = {} }

  name = format("%s-dg", var.prefix)
}

removed {
  from = panos_nat_policy.policy

  lifecycle {
    destroy = false
  }
}
`
