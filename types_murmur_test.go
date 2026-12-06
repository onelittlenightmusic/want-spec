package want_spec

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestReadingOfLabelsAndField(t *testing.T) {
	d := &WantTypeDefinition{Metadata: WantTypeMetadata{Labels: map[string]string{
		LegacyPhotoReadingLabel: "A score\n card.",
		LegacyPhotoFieldsLabel:  "score | スコア, 打数 | The total.\nbroken line\ncourse | コース | The course.",
		LegacyPhotoMatchLabel:   "played_at",
	}}}
	r := d.ReadingOf()
	if r == nil || r.About != "A score card." || r.Match != "played_at" || len(r.Fields) != 2 {
		t.Fatalf("from labels: %+v", r)
	}
	if r.Fields[0].Name != "score" || len(r.Fields[0].Words) != 2 || !r.Reads(ReadingFromPhoto) || r.Reads(ReadingFromText) {
		t.Fatalf("fields: %+v", r.Fields)
	}
	// Its own reading comes first.
	d.Reading = &ReadingDef{From: []string{ReadingFromText}, Fields: []ReadingField{{Name: "to", Rule: "Where."}}}
	if r := d.ReadingOf(); r != d.Reading || !r.Reads(ReadingFromText) || r.Reads(ReadingFromPhoto) {
		t.Fatalf("own reading: %+v", r)
	}
	if (&WantTypeDefinition{}).ReadingOf() != nil {
		t.Fatal("a type with neither reads nothing")
	}
}

func TestMurmurYAML(t *testing.T) {
	src := `
apiVersion: mywant.io/v1
kind: Murmur
metadata:
  labels: {reason: outside}
spec:
  from: {kind: Outside, name: iPhone の共有}
  to: {kind: Want, id: w1}
  timings: [photo]
  reading:
    from: photo
    lines: ["Player 1 | 87（+15）"]
    meta: {taken_at: "2026-12-06 07:58"}
    answer: "score: 87（+15）"
`
	var m Murmur
	if err := yaml.Unmarshal([]byte(src), &m); err != nil {
		t.Fatal(err)
	}
	if err := CheckKind(m.APIVersion, m.Kind, MurmurKind); err != nil {
		t.Fatal(err)
	}
	if m.Spec.From.Kind != MurmurPartyOutside || m.Spec.To == nil || m.Spec.To.ID != "w1" ||
		m.Spec.Reading == nil || m.Spec.Reading.Meta[ReadingMetaTakenAt] != "2026-12-06 07:58" {
		t.Fatalf("read: %+v", m)
	}
	out, err := yaml.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	var again Murmur
	if err := yaml.Unmarshal(out, &again); err != nil || again.Spec.Reading.Answer != m.Spec.Reading.Answer {
		t.Fatalf("round trip: %v %+v", err, again)
	}
}
