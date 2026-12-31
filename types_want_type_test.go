package want_spec

import "testing"

func TestShouldRecordThingSkipsValues(t *testing.T) {
	yes := true
	for _, c := range []struct {
		p    ParameterDef
		want bool
	}{
		{ParameterDef{SubType: "station"}, true},
		{ParameterDef{SubType: "time"}, false},
		{ParameterDef{SubType: "datetime"}, false},
		{ParameterDef{SubType: "percentage"}, false},
		{ParameterDef{SubType: "time", RecordThing: &yes}, true},
	} {
		if got := c.p.ShouldRecordThing(); got != c.want {
			t.Errorf("%s: %v", c.p.SubType, got)
		}
	}
}
