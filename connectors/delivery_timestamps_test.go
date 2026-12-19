package connectors

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

type deliveryTimestamps interface {
	GetLastSuccessOk() (*time.Time, bool)
	GetLastFailureOk() (*time.Time, bool)
}

func TestDeliveryTimestamps(t *testing.T) {
	variants := [][3]string{{"metric", "v1", "test-result"}, {"metric", "v2", "test-result"}, {"log", "v2", "activity-log"}, {"trace", "v2", "har"}}
	states := []string{"", `,"lastSuccess":null,"lastFailure":null`, `,"lastSuccess":"2026-12-14T12:34:56Z","lastFailure":"2026-12-14T11:22:33Z"`, `,"lastSuccess":"2026-12-14T12:34:56.789Z","lastFailure":"2026-12-14T11:22:33.456Z"`, `,"lastSuccess":"2026-12-14T13:34:56.789+01:00","lastFailure":"2026-12-14T06:22:33.456-05:00"`}
	for _, variant := range variants {
		for i, state := range states {
			t.Run(fmt.Sprintf("%s-%s-%d", variant[0], variant[1], i), func(t *testing.T) {
				payload := []byte(fmt.Sprintf(`{"name":"timestamps","enabled":false,"signal":%q,"dataModelVersion":%q,"input":{"sources":[%q]}%s}`, variant[0], variant[1], variant[2], state))
				var value OpenTelemetryOperation
				if err := json.Unmarshal(payload, &value); err != nil {
					t.Fatal(err)
				}
				leaf := value.GetActualInstance().(interface{ GetActualInstance() interface{} }).GetActualInstance().(deliveryTimestamps)
				getters := map[string]func() (*time.Time, bool){"lastSuccess": leaf.GetLastSuccessOk, "lastFailure": leaf.GetLastFailureOk}
				var expected, actual map[string]interface{}
				if err := json.Unmarshal(payload, &expected); err != nil {
					t.Fatal(err)
				}
				encoded, err := json.Marshal(value)
				if err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(encoded, &actual); err != nil {
					t.Fatal(err)
				}
				if actual["enabled"] != false {
					t.Fatal("false lost")
				}
				for field, get := range getters {
					want, present := expected[field]
					got, set := get()
					if set != present {
						t.Fatalf("%s presence differs", field)
					}
					if want == nil {
						if got != nil {
							t.Fatal("expected nil")
						}
						continue
					}
					instant, err := time.Parse(time.RFC3339Nano, want.(string))
					if err != nil {
						t.Fatal(err)
					}
					if got == nil || !got.Equal(instant) {
						t.Fatal("timestamp decode mismatch")
					}
					wire, ok := actual[field].(string)
					if !ok {
						t.Fatal("timestamp not string")
					}
					sent, err := time.Parse(time.RFC3339Nano, wire)
					if err != nil || !sent.Equal(instant) {
						t.Fatal("timestamp encode mismatch")
					}
				}
			})
		}
	}
}
