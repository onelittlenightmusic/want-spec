package want_spec

import (
	"testing"

	"gopkg.in/yaml.v3"
)

// A type's words are read from its YAML: its lines, and lines by status.
func TestWantTypeVoice(t *testing.T) {
	var d WantTypeDefinition
	src := "metadata: {name: clock}\nvoice:\n  locale: en\n  lines: [時計だよ]\n  status:\n    waiting_user_action: [日付を選んでね]\n"
	if err := yaml.Unmarshal([]byte(src), &d); err != nil {
		t.Fatal(err)
	}
	if d.Voice == nil || d.Voice.Locale != "en" || len(d.Voice.Lines) != 1 || d.Voice.Lines[0] != "時計だよ" ||
		d.Voice.Status["waiting_user_action"][0] != "日付を選んでね" {
		t.Fatalf("voice = %+v", d.Voice)
	}
	var none WantTypeDefinition
	_ = yaml.Unmarshal([]byte("metadata: {name: plain}\n"), &none)
	if none.Voice != nil {
		t.Errorf("left out, no voice: %+v", none.Voice)
	}
}
