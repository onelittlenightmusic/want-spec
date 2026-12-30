package want_spec

import (
	"encoding/json"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestTriggerActionsYAML(t *testing.T) {
	var tr CharacterTrigger
	src := "wantType: smartgolf_list_available\ncapability: usual_slot\nactions:\n  yes:\n    - ride\n    - takeTo: want\n    - use: goto\n"
	if err := yaml.Unmarshal([]byte(src), &tr); err != nil {
		t.Fatal(err)
	}
	y := tr.Actions.Yes
	if len(y) != 3 || y[0].Do != TriggerDoRide || y[1].Do != TriggerDoTakeTo || y[1].Arg != "want" || y[2].Arg != "goto" {
		t.Fatalf("%+v", y)
	}
	out, _ := yaml.Marshal(tr)
	var back CharacterTrigger
	if err := yaml.Unmarshal(out, &back); err != nil || len(back.Actions.Yes) != 3 || back.Actions.Yes[2].Arg != "goto" {
		t.Fatalf("round trip %s %v", out, err)
	}
	j, _ := json.Marshal(tr)
	var fromJSON CharacterTrigger
	if err := json.Unmarshal(j, &fromJSON); err != nil || fromJSON.Actions.Yes[1].Do != TriggerDoTakeTo {
		t.Fatalf("json %s %v", j, err)
	}
}
