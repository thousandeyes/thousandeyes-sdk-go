package connectors

import (
	"encoding/json"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// Exercise typed construction and real request/response serialization through both
// discriminators. In particular, enabled=false must survive replacement PUT.
func TestOpenTelemetryContractVariants(t *testing.T) {
	cases := []struct {
		name  string
		value OpenTelemetryOperation
		leaf  interface{}
	}{
		{"MetricV1", buildMetricV1Contract(), &OpenTelemetryMetricV1Operation{}},
		{"MetricV2", buildMetricV2Contract(), &OpenTelemetryMetricV2Operation{}},
		{"LogV2", buildLogV2Contract(), &OpenTelemetryLogV2Operation{}},
		{"TraceV2", buildTraceV2Contract(), &OpenTelemetryTraceV2Operation{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(tc.value)
			if err != nil {
				t.Fatal(err)
			}
			var sent map[string]interface{}
			if err = json.Unmarshal(raw, &sent); err != nil {
				t.Fatal(err)
			}
			if sent["enabled"] != false {
				t.Fatalf("false lost: %s", raw)
			}
			filters := sent["processors"].(map[string]interface{})["filter"].(map[string]interface{})
			if _, ok := filters["attributes"]; !ok {
				t.Fatalf("missing attributes: %s", raw)
			}
			for _, key := range []string{"testTypesFilter", "metricsFilter", "attributesFilter"} {
				if _, ok := filters[key]; ok {
					t.Fatalf("old filter key %s: %s", key, raw)
				}
			}
			if tc.name != "LogV2" {
				if _, ok := filters["testTypes"]; !ok {
					t.Fatalf("missing testTypes: %s", raw)
				}
			}
			if tc.name == "MetricV1" || tc.name == "MetricV2" {
				if _, ok := filters["metrics"]; !ok {
					t.Fatalf("missing metrics: %s", raw)
				}
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "PUT" || r.URL.Path != "/operations/opentelemetry/operation-id" || r.URL.Query().Get("aid") != "1234" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				b, e := io.ReadAll(r.Body)
				if e != nil {
					t.Error(e)
				}
				var actual map[string]interface{}
				if e = json.Unmarshal(b, &actual); e != nil {
					t.Error(e)
				}
				if !reflect.DeepEqual(actual, sent) {
					t.Errorf("wire body changed: %s", b)
				}
				w.Header().Set("Content-Type", "application/hal+json")
				_, _ = w.Write(raw)
			}))
			defer server.Close()
			cfg := client.NewConfiguration().WithServerUrl(server.URL).WithAuthToken("test-token")
			cfg.HTTPClient = server.Client()
			c := client.NewAPIClient(cfg)
			api := (*OpenTelemetryOperationsAPIService)(&c.Common)
			result, response, err := api.UpdateOpenTelemetryOperation("operation-id").OpenTelemetryOperation(tc.value).Aid("1234").Execute()
			if response != nil {
				defer response.Body.Close()
			}
			if err != nil {
				t.Fatal(err)
			}
			actual := result.GetActualInstance()
			switch signal := actual.(type) {
			case *OpenTelemetryMetricOperation:
				actual = signal.GetActualInstance()
			case *OpenTelemetryLogOperation:
				actual = signal.GetActualInstance()
			case *OpenTelemetryTraceOperation:
				actual = signal.GetActualInstance()
			default:
				t.Fatalf("expected a signal wrapper, got %T", actual)
			}
			if reflect.TypeOf(actual) != reflect.TypeOf(tc.leaf) {
				t.Fatalf("decoded %T, want %T", actual, tc.leaf)
			}
		})
	}
}

func TestOpenTelemetryCatalogSizes(t *testing.T) {
	// The custom generator adds an unknown fallback, in addition to the upstream catalog.
	counts := map[string]struct{ got, want int }{
		"v1 metrics": {len(AllowedV1MetricFilterNameEnumValues), 34}, "v2 metrics": {len(AllowedV2MetricFilterNameEnumValues), 78},
		"v1 attributes": {len(AllowedV1MetricAttributeFilterNameEnumValues), 54}, "v2 attributes": {len(AllowedV2MetricAttributeFilterNameEnumValues), 87},
		"log attributes": {len(AllowedV2LogAttributeFilterNameEnumValues), 8}, "trace attributes": {len(AllowedV2TraceAttributeFilterNameEnumValues), 39},
	}
	for name, c := range counts {
		if c.got != c.want {
			t.Errorf("%s: %d != %d", name, c.got, c.want)
		}
	}
}

func buildMetricV1Contract() OpenTelemetryOperation {
	f := NewOpenTelemetryMetricV1Filter()
	f.SetAttributes(*NewOpenTelemetryMetricV1AttributesFilter())
	a := f.GetAttributes()
	a.SetExclude([]V1MetricAttributeFilterName{V1METRICATTRIBUTEFILTERNAME_AGENT_NAME})
	f.SetAttributes(a)

	m := NewOpenTelemetryMetricV1MetricsFilter()
	m.SetExclude([]V1MetricFilterName{V1METRICFILTERNAME_HTTP_METRICS_AVAILABILITY})
	f.SetMetrics(*m)
	types := NewOpenTelemetryTestTypesFilter()
	types.SetInclude([]TestType{TESTTYPE_HTTP_SERVER})
	f.SetTestTypes(*types)
	processors := NewOpenTelemetryMetricV1Processors()
	processors.SetFilter(*f)
	leaf := NewOpenTelemetryMetricV1Operation("contract", false, "metric", "v1", *NewOpenTelemetryMetricV1Input([]OpenTelemetryMetricV1Source{OPENTELEMETRYMETRICV1SOURCE_TEST_RESULT}))
	leaf.SetProcessors(*processors)
	metric := OpenTelemetryMetricV1OperationAsOpenTelemetryMetricOperation(leaf)
	return OpenTelemetryMetricOperationAsOpenTelemetryOperation(&metric)
}
func buildMetricV2Contract() OpenTelemetryOperation {
	f := NewOpenTelemetryMetricV2Filter()
	f.SetAttributes(*NewOpenTelemetryMetricV2AttributesFilter())
	a := f.GetAttributes()
	a.SetExclude([]V2MetricAttributeFilterName{V2METRICATTRIBUTEFILTERNAME_SERVER_ADDRESS})
	f.SetAttributes(a)

	m := NewOpenTelemetryMetricV2MetricsFilter()
	m.SetExclude([]V2MetricFilterName{V2METRICFILTERNAME_HTTP_SERVER_REQUEST_DURATION})
	f.SetMetrics(*m)
	types := NewOpenTelemetryTestTypesFilter()
	types.SetInclude([]TestType{TESTTYPE_HTTP_SERVER})
	f.SetTestTypes(*types)
	processors := NewOpenTelemetryMetricV2Processors()
	processors.SetFilter(*f)
	leaf := NewOpenTelemetryMetricV2Operation("contract", false, "metric", "v2", *NewOpenTelemetryMetricV2Input([]OpenTelemetryMetricV2Source{OPENTELEMETRYMETRICV2SOURCE_TEST_RESULT}))
	leaf.SetProcessors(*processors)
	metric := OpenTelemetryMetricV2OperationAsOpenTelemetryMetricOperation(leaf)
	return OpenTelemetryMetricOperationAsOpenTelemetryOperation(&metric)
}
func buildLogV2Contract() OpenTelemetryOperation {
	f := NewOpenTelemetryLogV2Filter()
	f.SetAttributes(*NewOpenTelemetryLogV2AttributesFilter())
	a := f.GetAttributes()
	a.SetExclude([]V2LogAttributeFilterName{V2LOGATTRIBUTEFILTERNAME_USER_EMAIL})
	f.SetAttributes(a)

	processors := NewOpenTelemetryLogV2Processors()
	processors.SetFilter(*f)
	leaf := NewOpenTelemetryLogV2Operation("contract", false, "log", "v2", *NewOpenTelemetryLogV2Input([]OpenTelemetryLogV2Source{OPENTELEMETRYLOGV2SOURCE_ACTIVITY_LOG}))
	leaf.SetProcessors(*processors)
	wrapped := OpenTelemetryLogV2OperationAsOpenTelemetryLogOperation(leaf)
	return OpenTelemetryLogOperationAsOpenTelemetryOperation(&wrapped)
}
func buildTraceV2Contract() OpenTelemetryOperation {
	f := NewOpenTelemetryTraceV2Filter()
	f.SetAttributes(*NewOpenTelemetryTraceV2AttributesFilter())
	a := f.GetAttributes()
	a.SetExclude([]V2TraceAttributeFilterName{V2TRACEATTRIBUTEFILTERNAME_CLOUD_PROVIDER})
	f.SetAttributes(a)

	types := NewOpenTelemetryTestTypesFilter()
	types.SetInclude([]TestType{TESTTYPE_HTTP_SERVER})
	f.SetTestTypes(*types)
	processors := NewOpenTelemetryTraceV2Processors()
	processors.SetFilter(*f)
	leaf := NewOpenTelemetryTraceV2Operation("contract", false, "trace", "v2", *NewOpenTelemetryTraceV2Input([]OpenTelemetryTraceV2Source{OPENTELEMETRYTRACEV2SOURCE_HAR}))
	leaf.SetProcessors(*processors)
	wrapped := OpenTelemetryTraceV2OperationAsOpenTelemetryTraceOperation(leaf)
	return OpenTelemetryTraceOperationAsOpenTelemetryOperation(&wrapped)
}

func TestOpenTelemetryOptionalReplacementSettings(t *testing.T) {
	for _, raw := range []string{
		`{"name":"x","enabled":false,"signal":"metric","dataModelVersion":"v2","input":{"sources":["test-result"]}}`,
		`{"name":"x","enabled":false,"signal":"metric","dataModelVersion":"v2","input":{"sources":["test-result"],"selectors":null},"processors":null}`,
		`{"name":"x","enabled":false,"signal":"metric","dataModelVersion":"v2","input":{"sources":["test-result"],"selectors":{}},"processors":{"filter":{"testTypes":{"include":[]},"metrics":{"exclude":[]},"attributes":{"exclude":[]}}}}`,
	} {
		var value OpenTelemetryOperation
		if err := json.Unmarshal([]byte(raw), &value); err != nil {
			t.Fatal(err)
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		if !json.Valid(encoded) {
			t.Fatalf("invalid wire payload: %s", encoded)
		}
		var result map[string]interface{}
		_ = json.Unmarshal(encoded, &result)
		if result["enabled"] != false {
			t.Fatal("false omitted")
		}
		if f, ok := result["processors"].(map[string]interface{}); ok && f["filter"] != nil {
			lists := f["filter"].(map[string]interface{})
			for _, key := range []string{"testTypes", "metrics", "attributes"} {
				name := "exclude"
				if key == "testTypes" {
					name = "include"
				}
				xs, ok := lists[key].(map[string]interface{})[name].([]interface{})
				if !ok || len(xs) != 0 {
					t.Fatalf("explicit [] lost: %s", encoded)
				}
			}
		}
	}
}

func TestOpenTelemetryMixedListAndAuthentication(t *testing.T) {
	values := []OpenTelemetryOperation{buildMetricV1Contract(), buildMetricV2Contract(), buildLogV2Contract(), buildTraceV2Contract()}
	raw, err := json.Marshal(OpenTelemetryOperations{Items: values})
	if err != nil {
		t.Fatal(err)
	}
	var list OpenTelemetryOperations
	if err = json.Unmarshal(raw, &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 4 {
		t.Fatalf("list length %d", len(list.Items))
	}
	for i, v := range list.Items {
		if reflect.TypeOf(v.GetActualInstance()) != reflect.TypeOf(values[i].GetActualInstance()) {
			t.Fatalf("variant %d lost", i)
		}
	}
	for _, s := range []string{
		`{"type":"basic","username":"u","password":"p"}`,
		`{"type":"bearer-token","token":"t"}`,
		`{"type":"oauth-client-credentials","oauthClientId":"i","oauthClientSecret":"s","oauthTokenUrl":"https://auth.example.com/token","scope":"one two"}`,
	} {
		var auth OpenTelemetryConnectorAuthentication
		if err = json.Unmarshal([]byte(s), &auth); err != nil {
			t.Fatal(err)
		}
		if auth.GetActualInstance() == nil {
			t.Fatal("authentication discriminator lost")
		}
	}
}
