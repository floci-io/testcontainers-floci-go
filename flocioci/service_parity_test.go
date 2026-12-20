package flocioci_test

import (
	"context"
	"testing"

	"github.com/floci-io/testcontainers-floci-go/flocioci"
	"github.com/oracle/oci-go-sdk/v65/common"
	"github.com/oracle/oci-go-sdk/v65/governancerulescontrolplane"
	"github.com/oracle/oci-go-sdk/v65/tenantmanagercontrolplane"
)

func TestRun_OrganizationsAndGovernanceSDK(t *testing.T) {
	integration(t)
	c := run(t, flocioci.WithOrganizationsConfig(flocioci.DefaultOrganizationsConfig()), flocioci.WithGovernanceRulesConfig(flocioci.DefaultGovernanceRulesConfig()))
	provider := common.NewRawConfigurationProvider(c.GetTenancyID(), c.GetUserID(), c.GetRegion(), c.GetFingerprint(), c.GetPrivateKeyPEM(), nil)
	ctx := context.Background()
	t.Run("organizations", func(t *testing.T) {
		organizations, err := tenantmanagercontrolplane.NewOrganizationClientWithConfigurationProvider(provider)
		if err != nil {
			t.Fatal(err)
		}
		organizations.Host = c.GetEndpoint()
		created, err := organizations.CreateChildTenancy(ctx, tenantmanagercontrolplane.CreateChildTenancyRequest{CreateChildTenancyDetails: tenantmanagercontrolplane.CreateChildTenancyDetails{CompartmentId: common.String(c.GetTenancyID()), TenancyName: common.String("parity-child"), HomeRegion: common.String(c.GetRegion()), AdminEmail: common.String("admin@example.test"), Features: []string{"SUBSCRIPTION_SHARING"}}})
		if err != nil {
			t.Fatal(err)
		}
		if created.OpcWorkRequestId == nil {
			t.Fatal("child tenancy creation returned no work request")
		}
		listed, err := organizations.ListOrganizations(ctx, tenantmanagercontrolplane.ListOrganizationsRequest{CompartmentId: common.String(c.GetTenancyID())})
		if err != nil {
			t.Fatal(err)
		}
		if len(listed.Items) != 1 {
			t.Fatalf("organizations=%+v", listed.Items)
		}
	})
	t.Run("governancerules", func(t *testing.T) {
		rules, err := governancerulescontrolplane.NewGovernanceRuleClientWithConfigurationProvider(provider)
		if err != nil {
			t.Fatal(err)
		}
		rules.Host = c.GetEndpoint()
		created, err := rules.CreateGovernanceRule(ctx, governancerulescontrolplane.CreateGovernanceRuleRequest{CreateGovernanceRuleDetails: governancerulescontrolplane.CreateGovernanceRuleDetails{CompartmentId: common.String(c.GetTenancyID()), DisplayName: common.String("parity-allowed-regions"), Type: "ALLOWED_REGIONS", CreationOption: "TEMPLATE", Template: governancerulescontrolplane.AllowedRegionsTemplate{DisplayName: common.String("default-region"), Regions: []string{c.GetRegion()}}}})
		if err != nil {
			t.Fatal(err)
		}
		if created.GovernanceRule.Id == nil {
			t.Fatal("governance rule missing id")
		}
		list, err := rules.ListGovernanceRules(ctx, governancerulescontrolplane.ListGovernanceRulesRequest{CompartmentId: common.String(c.GetTenancyID())})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, rule := range list.Items {
			if rule.Id != nil && *rule.Id == *created.GovernanceRule.Id {
				found = true
			}
		}
		if !found {
			t.Fatalf("created rule missing: %+v", list.Items)
		}
	})
}
