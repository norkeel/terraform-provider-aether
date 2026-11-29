package provider_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"

	"github.com/norkeel/terraform-provider-norkeel/internal/provider"
)

// requiredProviders names both test providers' sources: outside the hashicorp
// namespace, Terraform cannot infer them.
const requiredProviders = `
terraform {
  required_providers {
    aether  = { source = "plane-shift/aether" }
    norkeel = { source = "plane-shift/norkeel" }
  }
}
`

// withLegacy adds the provider as plane-shift/aether served it.
func withLegacy(f map[string]func() (tfprotov6.ProviderServer, error)) map[string]func() (tfprotov6.ProviderServer, error) {
	f["aether"] = providerserver.NewProtocol6WithError(provider.NewLegacy("test")())
	return f
}

// A configuration written for plane-shift/aether moves to norkeel/norkeel with
// a `moved` block and nothing is recreated: the plan after the move is a
// no-op and the API sees no write.
func TestMoveFromAether_KeepsTheObject(t *testing.T) {
	for _, tc := range []struct {
		name, address, config string
		setup                 func(*testing.T)
	}{
		{
			name:    "billing budget",
			address: "billing_budget.b",
			config:  budgetHCL("100", []int64{50, 100}),
		},
		{
			name:    "cluster",
			address: "cluster.c",
			config:  clusterCfg("1.37"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := setupFake(t)
			// Serve both providers from plane-shift, so the move request names
			// the source the way state written by plane-shift/aether does.
			t.Setenv("TF_ACC_PROVIDER_NAMESPACE", "plane-shift")
			legacy := requiredProviders + strings.NewReplacer(`provider "norkeel"`, `provider "aether"`, `"norkeel_`, `"aether_`).Replace(tc.config)
			moved := requiredProviders + tc.config + fmt.Sprintf("\nmoved {\n  from = aether_%s\n  to   = norkeel_%s\n}\n", tc.address, tc.address)
			var seen int
			resource.UnitTest(t, resource.TestCase{
				IsUnitTest: true,
				TerraformVersionChecks: []tfversion.TerraformVersionCheck{
					tfversion.SkipBelow(tfversion.Version1_8_0), // moves between resource types
				},
				ProtoV6ProviderFactories: withLegacy(factories()),
				Steps: []resource.TestStep{
					{Config: legacy},
					{
						PreConfig: func() { seen = len(api.Requests()) },
						Config:    moved,
						ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction("norkeel_"+tc.address, plancheck.ResourceActionNoop),
						}},
						Check: func(s *terraform.State) error {
							if _, ok := s.RootModule().Resources["aether_"+tc.address]; ok {
								return fmt.Errorf("aether_%s is still in state after the move", tc.address)
							}
							for _, r := range requestsSince(api, seen) {
								if r.Method != http.MethodGet {
									return fmt.Errorf("the move sent %s %s; want reads only", r.Method, r.Path)
								}
							}
							return nil
						},
					},
				},
			})
		})
	}
}
