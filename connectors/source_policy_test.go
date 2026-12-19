package connectors

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestOpenTelemetrySourcePolicy(t *testing.T) {
	for _, c := range [][2]string{{"metric", "v1"}, {"metric", "v2"}, {"trace", "v2"}, {"log", "v2"}} {
		sources := "[]"
		want := 0
		if c[0] == "log" {
			sources = `["activity-log"]`
			want = 1
		}
		wire := fmt.Sprintf(`{"name":"probe","enabled":false,"signal":%q,"dataModelVersion":%q,"input":{"sources":%s}}`, c[0], c[1], sources)
		var o OpenTelemetryOperation
		if e := json.Unmarshal([]byte(wire), &o); e != nil {
			t.Fatal(e)
		}
		b, e := json.Marshal(o)
		if e != nil {
			t.Fatal(e)
		}
		var m map[string]interface{}
		json.Unmarshal(b, &m)
		if len(m["input"].(map[string]interface{})["sources"].([]interface{})) != want {
			t.Fatal(string(b))
		}
	}
	var n V2MetricFilterName
	if e := json.Unmarshal([]byte(`"webrtc.observation.count"`), &n); e != nil || string(n) != "webrtc.observation.count" {
		t.Fatal(n, e)
	}
	var a V2MetricAttributeFilterName
	if e := json.Unmarshal([]byte(`"tls.cipher"`), &a); e != nil || string(a) != "tls.cipher" {
		t.Fatal(a, e)
	}
}
