package want_spec

import "testing"

func TestTellIfHolds(t *testing.T) {
	state := map[string]any{"weekly_pct": 83.0, "pct_text": "79%", "subject": "【ANA】チェックインのご案内", "done": false, "status": "Approved"}
	field := func(k string) any { return state[k] }
	for expr, want := range map[string]bool{
		"weekly_pct >= 80":         true,
		"weekly_pct < 80":          false,
		"pct_text >= 80":           false,
		"subject ~ チェックイン|搭乗":      true,
		"subject ~ ^搭乗":            false,
		"!done":                    true,
		"done":                     false,
		"status == Approved":       true,
		"status != Approved":       false,
		"missing != x":             true,
		"!missing":                 true,
		"!done && subject ~ ANA":   true,
		"!done && weekly_pct > 90": false,
		"weekly_pct >= eighty":     false, // not read: holds nothing
	} {
		if got := TellIfHolds(expr, field); got != want {
			t.Errorf("%q: %v, want %v", expr, got, want)
		}
	}
}

func TestTellCheckAtLeftOut(t *testing.T) {
	if err := (CapabilityTell{Say: "x", If: "!done"}).Check(); err == nil {
		t.Error("no once, no at: not said wrong")
	}
	if err := (CapabilityTell{Say: "x", If: "!done", Once: "{day}"}).Check(); err != nil {
		t.Error(err)
	}
	if err := (CapabilityTell{Say: "x", At: "a", If: "n >= x"}).Check(); err == nil {
		t.Error("a bad if not said wrong")
	}
}
