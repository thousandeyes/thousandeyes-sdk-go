package connectors

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestSignalAndVersionSpecificSelectors(t *testing.T) {
	tests := []struct {
		value  interface{}
		fields []string
	}{
		{OpenTelemetryMetricV1Selectors{}, []string{"networkAppSyntheticsTests", "endpointExperienceTests"}},
		{OpenTelemetryMetricV2Selectors{}, []string{"networkAppSyntheticsTests", "endpointExperienceTests", "endpointAgents"}},
		{OpenTelemetryTraceV2Selectors{}, []string{"networkAppSyntheticsTests"}},
	}
	for _, tc := range tests {
		typ := reflect.TypeOf(tc.value)
		var fields []string
		for i := 0; i < typ.NumField(); i++ {
			fields = append(fields, typ.Field(i).Tag.Get("json"))
		}
		for i, want := range tc.fields {
			if i >= len(fields) || fields[i] != want+",omitempty" {
				t.Fatalf("%s fields: %v", typ, fields)
			}
		}
		if len(fields) != len(tc.fields) {
			t.Fatalf("%s exposes extra fields: %v", typ, fields)
		}
	}
	if _, exists := reflect.TypeOf(OpenTelemetryLogV2Input{}).FieldByName("Selectors"); exists {
		t.Fatal("log input must not expose selectors")
	}
	selected := NewOpenTelemetryTestSelectors()
	selected.SetTestIds([]string{})
	selected.SetTagIds([]string{"67890"})
	v1 := NewOpenTelemetryMetricV1Selectors()
	v1.SetNetworkAppSyntheticsTests(*selected)
	v1.SetEndpointExperienceTestsNil()
	i1 := NewOpenTelemetryMetricV1Input([]OpenTelemetryMetricV1Source{OPENTELEMETRYMETRICV1SOURCE_TEST_RESULT})
	i1.SetSelectors(*v1)
	v2 := NewOpenTelemetryMetricV2Selectors()
	v2.SetEndpointAgents(*NewOpenTelemetryEndpointAgentSelectors())
	i2 := NewOpenTelemetryMetricV2Input([]OpenTelemetryMetricV2Source{OPENTELEMETRYMETRICV2SOURCE_LOCAL_NETWORK})
	i2.SetSelectors(*v2)
	trace := NewOpenTelemetryTraceV2Selectors()
	trace.SetNetworkAppSyntheticsTests(*selected)
	it := NewOpenTelemetryTraceV2Input([]OpenTelemetryTraceV2Source{OPENTELEMETRYTRACEV2SOURCE_HAR})
	it.SetSelectors(*trace)
	for _, input := range []interface{}{i1, i2, it} {
		raw, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		decoded := reflect.New(reflect.TypeOf(input).Elem()).Interface()
		if err := json.Unmarshal(raw, decoded); err != nil {
			t.Fatal(err)
		}
		again, err := json.Marshal(decoded)
		if err != nil || string(raw) != string(again) {
			t.Fatalf("selector round trip changed: %s -> %s (%v)", raw, again, err)
		}
	}
	raw, _ := json.Marshal(i1)
	var payload map[string]interface{}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	selectors := payload["selectors"].(map[string]interface{})
	if selectors["endpointExperienceTests"] != nil {
		t.Fatal("explicit null group lost")
	}
	if len(selectors["networkAppSyntheticsTests"].(map[string]interface{})["testIds"].([]interface{})) != 0 {
		t.Fatal("empty list lost")
	}
}
