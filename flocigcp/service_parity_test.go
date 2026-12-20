package flocigcp_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/floci-io/testcontainers-floci-go/flocigcp"
)

func TestRun_CloudBillingProjectRoundTrip(t *testing.T) {
	integration(t)
	c := run(t, flocigcp.WithCloudBillingConfig(flocigcp.DefaultCloudBillingConfig()))
	account := "billingAccounts/000000-AAAAAA-BBBBBB"
	project := "projects/" + c.GetProjectID()
	path := c.GetEndpoint() + "/v1/" + project + "/billingInfo"
	var info struct {
		ProjectID          string `json:"projectId"`
		BillingAccountName string `json:"billingAccountName"`
		BillingEnabled     bool   `json:"billingEnabled"`
	}
	call(t, http.MethodPut, path, "application/json", []byte(fmt.Sprintf(`{"billingAccountName":%q}`, account)), &info)
	call(t, http.MethodGet, path, "", nil, &info)
	if info.ProjectID != c.GetProjectID() || info.BillingAccountName != account || !info.BillingEnabled {
		t.Fatalf("billing info=%+v", info)
	}
	var projects struct {
		Items []struct {
			ProjectID string `json:"projectId"`
		} `json:"projectBillingInfo"`
	}
	call(t, http.MethodGet, c.GetEndpoint()+"/v1/"+account+"/projects", "", nil, &projects)
	found := false
	for _, p := range projects.Items {
		if p.ProjectID == c.GetProjectID() {
			found = true
		}
	}
	if !found {
		t.Fatalf("linked project missing: %+v", projects)
	}
	var billing struct {
		Name string `json:"name"`
		Open bool   `json:"open"`
	}
	call(t, http.MethodGet, c.GetEndpoint()+"/v1/"+account, "", nil, &billing)
	if billing.Name != account || !billing.Open {
		t.Fatalf("billing account=%+v", billing)
	}
}
