package flociaz_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/floci-io/testcontainers-floci-go/flociaz"
)

// Azure's Java reference uses ARM REST for these management-plane APIs too.
func parityARM(t *testing.T, method, url, body string) map[string]any {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		t.Fatalf("%s %s: HTTP%d %s", method, url, resp.StatusCode, data)
	}
	var out map[string]any
	if len(data) > 0 {
		if err = json.Unmarshal(data, &out); err != nil {
			t.Fatalf("JSON: %v %s", err, data)
		}
	}
	return out
}

func TestRun_ManagementServiceParity(t *testing.T) {
	integration(t)
	c := run(t, flociaz.WithAuthorizationConfig(flociaz.DefaultAuthorizationConfig()), flociaz.WithDeploymentsConfig(flociaz.DefaultDeploymentsConfig()), flociaz.WithManagementGroupsConfig(flociaz.DefaultManagementGroupsConfig()), flociaz.WithResourceGraphConfig(flociaz.DefaultResourceGraphConfig()))
	endpoint := c.GetEndpoint()
	subscription := "/subscriptions/" + c.GetSubscriptionID()
	group := subscription + "/resourceGroups/parity"
	parityARM(t, http.MethodPut, endpoint+group+"?api-version=2021-04-01", `{"location":"eastus"}`)
	t.Cleanup(func() { parityARM(t, http.MethodDelete, endpoint+group+"?api-version=2021-04-01", "") })
	t.Run("authorization", func(t *testing.T) {
		roles := parityARM(t, http.MethodGet, endpoint+subscription+"/providers/Microsoft.Authorization/roleDefinitions?api-version=2022-04-01&$filter=roleName%20eq%20'Reader'", "")
		values, ok := roles["value"].([]any)
		if !ok || len(values) != 1 {
			t.Fatalf("Reader role=%v", roles)
		}
		if values[0].(map[string]any)["name"] != "acdd72a7-3385-48ef-bd42-f606fba81ae7" {
			t.Fatal(values)
		}
	})
	t.Run("resourcegraph", func(t *testing.T) {
		query := fmt.Sprintf(`{"query":"resourcecontainers | where type =~ 'microsoft.resources/subscriptions/resourcegroups' | where name == 'parity' | project name, location","subscriptions":[%q]}`, c.GetSubscriptionID())
		result := parityARM(t, http.MethodPost, endpoint+"/providers/Microsoft.ResourceGraph/resources?api-version=2024-04-01", query)
		if result["totalRecords"] != float64(1) {
			t.Fatal(result)
		}
		data := result["data"].([]any)
		if data[0].(map[string]any)["name"] != "parity" {
			t.Fatal(data)
		}
	})
	t.Run("managementgroups", func(t *testing.T) {
		path := endpoint + "/providers/Microsoft.Management/managementGroups/parity-parent"
		parityARM(t, http.MethodPut, path+"?api-version=2023-04-01", `{"properties":{"displayName":"Parity parent"}}`)
		t.Cleanup(func() { parityARM(t, http.MethodDelete, path+"?api-version=2023-04-01", "") })
		got := parityARM(t, http.MethodGet, path+"?api-version=2023-04-01", "")
		if got["properties"].(map[string]any)["displayName"] != "Parity parent" {
			t.Fatal(got)
		}
	})
	t.Run("deployments", func(t *testing.T) {
		path := endpoint + group + "/providers/Microsoft.Resources/deployments/storage"
		parityARM(t, http.MethodPut, path+"?api-version=2025-04-01", `{"properties":{"mode":"Incremental","template":{"$schema":"https://schema.management.azure.com/schemas/2019-04-01/deploymentTemplate.json#","contentVersion":"1.0.0.0","resources":[{"type":"Microsoft.Storage/storageAccounts","apiVersion":"2023-05-01","name":"paritystorage","location":"eastus","sku":{"name":"Standard_LRS"},"kind":"StorageV2"}]}}}`)
		deadline := time.Now().Add(30 * time.Second)
		for {
			got := parityARM(t, http.MethodGet, path+"?api-version=2025-04-01", "")
			state := got["properties"].(map[string]any)["provisioningState"]
			if state == "Succeeded" {
				break
			}
			if state == "Failed" || time.Now().After(deadline) {
				t.Fatalf("deployment=%v", got)
			}
			time.Sleep(200 * time.Millisecond)
		}
		account := parityARM(t, http.MethodGet, endpoint+group+"/providers/Microsoft.Storage/storageAccounts/paritystorage?api-version=2023-05-01", "")
		if account["name"] != "paritystorage" {
			t.Fatal(account)
		}
	})
}
