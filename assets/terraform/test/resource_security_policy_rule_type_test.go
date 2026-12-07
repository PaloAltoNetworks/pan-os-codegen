package provider_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/PaloAltoNetworks/pango/policies/rules/security"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Rules created without changing the rule type (for example in the GUI) are stored
// without a <rule-type> element. Importing them must not produce a rule_type diff.
// The action is stored explicitly, as the GUI always does.
func TestAccSecurityPolicy_RuleTypeNotStored(t *testing.T) {
	t.Parallel()

	nameSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	prefix := fmt.Sprintf("test-acc-%s", nameSuffix)

	ruleNames := []string{
		prefixed(prefix, "no-rule-type"),
		prefixed(prefix, "explicit-universal"),
	}

	variables := map[string]config.Variable{
		"prefix": config.StringVariable(prefix),
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProtoV6ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config:          securityPolicyRuleTypeDeviceGroupTmpl,
				ConfigVariables: variables,
			},
			{
				PreConfig: func() {
					securityPolicyRuleTypeCreateServerRules(prefix, ruleNames)
				},
				Config:             securityPolicyRuleTypeImportTmpl,
				ConfigVariables:    variables,
				ResourceName:       "panos_security_policy.imported",
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateIdFunc: func(_ *terraform.State) (string, error) {
					return securityPolicyRuleTypeImportID(prefix, ruleNames)
				},
			},
			{
				Config:             securityPolicyRuleTypeImportTmpl,
				ConfigVariables:    variables,
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func securityPolicyRuleTypeCreateServerRules(prefix string, ruleNames []string) {
	location := security.NewDeviceGroupLocation()
	location.DeviceGroup.DeviceGroup = fmt.Sprintf("%s-dg", prefix)
	location.DeviceGroup.Rulebase = "pre-rulebase"

	service := security.NewService(sdkClient)
	ctx := context.TODO()

	universal := "universal"
	allow := "allow"
	ruleTypes := []*string{nil, &universal}

	for idx, name := range ruleNames {
		entry := &security.Entry{
			Name:        name,
			From:        []string{"any"},
			To:          []string{"any"},
			Source:      []string{"any"},
			Destination: []string{"any"},
			Service:     []string{"any"},
			Application: []string{"any"},
			Action:      &allow,
			RuleType:    ruleTypes[idx],
		}
		if _, err := service.Create(ctx, *location, entry); err != nil {
			panic(fmt.Sprintf("securityPolicyRuleTypeCreateServerRules failed: %s", err))
		}
	}
}

func securityPolicyRuleTypeImportID(prefix string, ruleNames []string) (string, error) {
	importState := map[string]any{
		"location": map[string]any{
			"device_group": map[string]any{
				"panorama_device": "localhost.localdomain",
				"name":            fmt.Sprintf("%s-dg", prefix),
				"rulebase":        "pre-rulebase",
			},
		},
		"names": ruleNames,
	}

	marshalled, err := json.Marshal(importState)
	if err != nil {
		return "", fmt.Errorf("failed to marshal import state into JSON: %w", err)
	}

	return base64.StdEncoding.EncodeToString(marshalled), nil
}

const securityPolicyRuleTypeDeviceGroupTmpl = `
variable "prefix" { type = string }

resource "panos_device_group" "example" {
  location = { panorama = {} }

  name = format("%s-dg", var.prefix)
}
`

const securityPolicyRuleTypeImportTmpl = `
variable "prefix" { type = string }

resource "panos_device_group" "example" {
  location = { panorama = {} }

  name = format("%s-dg", var.prefix)
}

resource "panos_security_policy" "imported" {
  location = {
    device_group = {
      name     = panos_device_group.example.name
      rulebase = "pre-rulebase"
    }
  }

  rules = [
    {
      name   = format("%s-no-rule-type", var.prefix)
      action = "allow"

      source_zones          = ["any"]
      source_addresses      = ["any"]
      destination_zones     = ["any"]
      destination_addresses = ["any"]
      services              = ["any"]
      applications          = ["any"]
    },
    {
      name      = format("%s-explicit-universal", var.prefix)
      action    = "allow"
      rule_type = "universal"

      source_zones          = ["any"]
      source_addresses      = ["any"]
      destination_zones     = ["any"]
      destination_addresses = ["any"]
      services              = ["any"]
      applications          = ["any"]
    },
  ]
}
`
