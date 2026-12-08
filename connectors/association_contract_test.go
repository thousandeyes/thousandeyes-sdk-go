package connectors

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/thousandeyes/thousandeyes-sdk-go/v3/client"
)

func TestAssociationReferences(t *testing.T) {
	cases := []struct {
		name, method, path, field, kind, resourcePath string
		call                                          func(*client.APIClient, []string) (interface{}, *http.Response, error)
	}{
		{"getOperationConnectors", "GET", "/operations/opentelemetry/resource-id/connectors", "connectors", "splunk-hec", "/connectors/splunk-hec/assigned-id", func(c *client.APIClient, ids []string) (interface{}, *http.Response, error) {
			return (*OperationConnectorsAPIService)(&c.Common).GetOperationConnectors("opentelemetry", "resource-id").Execute()
		}},
		{"setOperationConnectors", "PUT", "/operations/opentelemetry/resource-id/connectors", "connectors", "splunk-hec", "/connectors/splunk-hec/assigned-id", func(c *client.APIClient, ids []string) (interface{}, *http.Response, error) {
			return (*OperationConnectorsAPIService)(&c.Common).SetOperationConnectors("opentelemetry", "resource-id").RequestBody(ids).Execute()
		}},
		{"getPanoramaConnectorOperations", "GET", "/connectors/panorama/resource-id/operations", "operations", "agent", "", func(c *client.APIClient, ids []string) (interface{}, *http.Response, error) {
			return (*PanoramaConnectorsAPIService)(&c.Common).GetPanoramaConnectorOperations("resource-id").Execute()
		}},
		{"setPanoramaConnectorOperations", "PUT", "/connectors/panorama/resource-id/operations", "operations", "agent", "", func(c *client.APIClient, ids []string) (interface{}, *http.Response, error) {
			return (*PanoramaConnectorsAPIService)(&c.Common).SetPanoramaConnectorOperations("resource-id").RequestBody(ids).Execute()
		}},
		{"listGenericConnectorOperations", "GET", "/connectors/generic/resource-id/operations", "operations", "webhook", "/operations/webhooks/assigned-id", func(c *client.APIClient, ids []string) (interface{}, *http.Response, error) {
			return (*GenericConnectorsAPIService)(&c.Common).ListGenericConnectorOperations("resource-id").Execute()
		}},
		{"setGenericConnectorOperations", "PUT", "/connectors/generic/resource-id/operations", "operations", "webhook", "/operations/webhooks/assigned-id", func(c *client.APIClient, ids []string) (interface{}, *http.Response, error) {
			return (*GenericConnectorsAPIService)(&c.Common).SetGenericConnectorOperations("resource-id").RequestBody(ids).Execute()
		}},
		{"getConjurConnectorOperations", "GET", "/connectors/conjur/resource-id/operations", "operations", "credential-vault", "/operations/credential-vault/assigned-id", func(c *client.APIClient, ids []string) (interface{}, *http.Response, error) {
			return (*CyberArkConjurConnectorsAPIService)(&c.Common).GetConjurConnectorOperations("resource-id").Execute()
		}},
		{"setConjurConnectorOperations", "PUT", "/connectors/conjur/resource-id/operations", "operations", "credential-vault", "/operations/credential-vault/assigned-id", func(c *client.APIClient, ids []string) (interface{}, *http.Response, error) {
			return (*CyberArkConjurConnectorsAPIService)(&c.Common).SetConjurConnectorOperations("resource-id").ConfirmDisabledObjects(false).RequestBody(ids).Execute()
		}},
		{"listOpenTelemetryConnectorOperations", "GET", "/connectors/opentelemetry/resource-id/operations", "operations", "opentelemetry", "/operations/opentelemetry/assigned-id", func(c *client.APIClient, ids []string) (interface{}, *http.Response, error) {
			return (*OpenTelemetryConnectorsAPIService)(&c.Common).ListOpenTelemetryConnectorOperations("resource-id").Execute()
		}},
		{"setOpenTelemetryConnectorOperations", "PUT", "/connectors/opentelemetry/resource-id/operations", "operations", "opentelemetry", "/operations/opentelemetry/assigned-id", func(c *client.APIClient, ids []string) (interface{}, *http.Response, error) {
			return (*OpenTelemetryConnectorsAPIService)(&c.Common).SetOpenTelemetryConnectorOperations("resource-id").RequestBody(ids).Execute()
		}},
		{"listSplunkHecConnectorOperations", "GET", "/connectors/splunk-hec/resource-id/operations", "operations", "opentelemetry", "/operations/opentelemetry/assigned-id", func(c *client.APIClient, ids []string) (interface{}, *http.Response, error) {
			return (*SplunkHECConnectorsAPIService)(&c.Common).ListSplunkHecConnectorOperations("resource-id").Execute()
		}},
		{"setSplunkHecConnectorOperations", "PUT", "/connectors/splunk-hec/resource-id/operations", "operations", "opentelemetry", "/operations/opentelemetry/assigned-id", func(c *client.APIClient, ids []string) (interface{}, *http.Response, error) {
			return (*SplunkHECConnectorsAPIService)(&c.Common).SetSplunkHecConnectorOperations("resource-id").RequestBody(ids).Execute()
		}},
	}
	for _, tc := range cases {
		for _, state := range []string{"enriched", "legacy", "empty"} {
			t.Run(tc.name+"/"+state, func(t *testing.T) {
				ids := []string{"assigned-id"}
				if state == "empty" {
					ids = []string{}
				}
				payload := map[string]interface{}{"items": ids}
				if state != "legacy" {
					refs := []interface{}{}
					if state == "enriched" {
						links := map[string]interface{}{}
						if tc.resourcePath != "" {
							links["self"] = map[string]string{"href": "https://api.thousandeyes.com/v7" + tc.resourcePath}
						}
						refs = append(refs, map[string]interface{}{"id": "assigned-id", "type": tc.kind, "_links": links})
					}
					payload[tc.field] = refs
				}
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method != tc.method || r.URL.Path != tc.path {
						t.Errorf("unexpected route: %s %s", r.Method, r.URL.Path)
					}
					body, err := io.ReadAll(r.Body)
					if err != nil {
						t.Error(err)
					}
					if tc.method == "PUT" {
						var sent []string
						if err := json.Unmarshal(body, &sent); err != nil || !reflect.DeepEqual(sent, ids) {
							t.Errorf("raw ID array changed: %s", body)
						}
					}
					w.Header().Set("Content-Type", "application/hal+json")
					_ = json.NewEncoder(w).Encode(payload)
				}))
				defer server.Close()
				cfg := client.NewConfiguration().WithServerUrl(server.URL).WithAuthToken("test-token")
				cfg.HTTPClient = server.Client()
				result, response, err := tc.call(client.NewAPIClient(cfg), ids)
				if response != nil {
					response.Body.Close()
				}
				if err != nil {
					t.Fatal(err)
				}
				var actualIDs []string
				switch v := result.(type) {
				case *ConnectorAssignments:
					actualIDs = v.GetItems()
					if state == "enriched" && v.GetConnectors()[0].GetType() != tc.kind {
						t.Fatal("connector type lost")
					}
				case *OperationAssignments:
					actualIDs = v.GetItems()
					if state == "enriched" && v.GetOperations()[0].GetType() != tc.kind {
						t.Fatal("operation type lost")
					}
				default:
					t.Fatalf("unexpected model %T", result)
				}
				if !reflect.DeepEqual(actualIDs, ids) {
					t.Fatalf("legacy IDs lost: %v", actualIDs)
				}
				wire, err := json.Marshal(result)
				if err != nil {
					t.Fatal(err)
				}
				var roundtrip map[string]interface{}
				if err = json.Unmarshal(wire, &roundtrip); err != nil {
					t.Fatal(err)
				}
				if state == "enriched" {
					want, _ := json.Marshal(payload[tc.field])
					got, _ := json.Marshal(roundtrip[tc.field])
					if string(want) != string(got) {
						t.Fatalf("references/links lost: %s", wire)
					}
				} else if state == "empty" {
					switch v := result.(type) {
					case *ConnectorAssignments:
						if len(v.GetConnectors()) != 0 {
							t.Fatal("expected no connectors")
						}
					case *OperationAssignments:
						if len(v.GetOperations()) != 0 {
							t.Fatal("expected no operations")
						}
					}
				}
			})
		}
	}
}
