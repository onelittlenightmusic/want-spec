package want_spec

import (
	"strings"
	"testing"
)

func TestWatchCheck(t *testing.T) {
	good := CharacterWatch{Triggers: []CharacterTrigger{{WantType: "w", Capability: "c"}}}
	if err := good.Check(); err != nil || good.Most() != 3 || !good.Triggers[0].On() {
		t.Fatalf("%v %+v", err, good)
	}
	if from, to := good.Between(); from != 7 || to != 22 {
		t.Fatalf("%d-%d", from, to)
	}
	err := CharacterWatch{Hours: "22-7", PerDay: -1, Triggers: []CharacterTrigger{{WantType: "w"}}}.Check()
	for _, says := range []string{"22-7", "perDay", "triggers[0].capability"} {
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%s: %v", says, err)
		}
	}
}

func TestTellCheck(t *testing.T) {
	if err := (CapabilityTell{At: "at", Say: "{when}", Within: "24h"}).Check(); err != nil {
		t.Fatal(err)
	}
	err := CapabilityTell{Within: "1day", Fresh: "1h", Unless: &TellUnless{WantType: "w"}}.Check()
	for _, says := range []string{"at is", "say is", "1day", "checkedAt", "unless has no"} {
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%s: %v", says, err)
		}
	}
}
