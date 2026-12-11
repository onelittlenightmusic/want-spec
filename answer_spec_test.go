package want_spec

import (
	"encoding/json"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestWantSpecAnswerRoundTrips(t *testing.T) {
	var j WantSpec
	if err := json.Unmarshal([]byte(`{"params":{},"answer":{"want":["a","b"],"outside":["a"]}}`), &j); err != nil {
		t.Fatal(err)
	}
	if j.Answer == nil || len(*j.Answer.Want) != 2 || (*j.Answer.Outside)[0] != "a" || len(j.UnknownFields) != 0 {
		t.Fatalf("json %+v unknown %v", j.Answer, j.UnknownFields)
	}
	var y WantSpec
	if err := yaml.Unmarshal([]byte("params: {}\nanswer:\n  want: []\n"), &y); err != nil {
		t.Fatal(err)
	}
	if y.Answer == nil || y.Answer.Want == nil || len(*y.Answer.Want) != 0 || y.Answer.Outside != nil || len(y.UnknownFields) != 0 {
		t.Fatalf("yaml %+v unknown %v", y.Answer, y.UnknownFields)
	}
	out, _ := json.Marshal(j)
	var back WantSpec
	_ = json.Unmarshal(out, &back)
	if back.Answer == nil || len(*back.Answer.Want) != 2 {
		t.Fatalf("round trip %s", out)
	}
}
