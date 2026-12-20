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

// What a want offers whoever stays on it: spec.answer.visitor, and when a
// capability is offered (its suggest).
func TestVisitorAndSuggestRoundTrip(t *testing.T) {
	var y WantSpec
	if err := yaml.Unmarshal([]byte("params: {}\nanswer:\n  visitor: [restart]\n"), &y); err != nil {
		t.Fatal(err)
	}
	if y.Answer == nil || y.Answer.Visitor == nil || (*y.Answer.Visitor)[0] != "restart" || len(y.UnknownFields) != 0 {
		t.Fatalf("visitor %+v unknown %v", y.Answer, y.UnknownFields)
	}
	var c WantCapabilityDef
	src := "name: restart\ndescription: 調べ直す\nsuggest:\n  after: departure\n  fact: 前の答えは{departure}発\n  done: '{departure}発だよ'\n  open: {url: first_url, goto_values: first_goto_values}\n  walk: slots\n  show: true\n"
	if err := yaml.Unmarshal([]byte(src), &c); err != nil {
		t.Fatal(err)
	}
	if c.Suggest == nil || c.Suggest.After != "departure" || c.Suggest.Fact != "前の答えは{departure}発" || c.Suggest.Done != "{departure}発だよ" || c.Suggest.Open == nil || c.Suggest.Open.URL != "first_url" || c.Suggest.Walk != "slots" || !c.Suggest.Show {
		t.Fatalf("suggest %+v", c.Suggest)
	}
	out, _ := json.Marshal(c)
	var back WantCapabilityDef
	_ = json.Unmarshal(out, &back)
	if back.Suggest == nil || back.Suggest.After != "departure" {
		t.Fatalf("round trip %s", out)
	}
}
