package want_spec

import (
	"encoding/json"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestCheckKindTakesWhatIsLeftOutAndRefusesAnotherKind(t *testing.T) {
	if err := CheckKind("", "", WantKind); err != nil {
		t.Fatalf("a document saying nothing was refused: %v", err)
	}
	if err := CheckKind(ResourceAPIVersion, WantKind, WantKind); err != nil {
		t.Fatalf("a Want was refused as a Want: %v", err)
	}
	if CheckKind("", ThingKind, WantKind) == nil {
		t.Fatal("a Thing was taken for a Want")
	}
	if CheckKind("MyWant/v1", WantKind, WantKind) == nil {
		t.Fatal("another apiVersion was taken")
	}
	if ListKind(WantKind) != "WantList" {
		t.Fatalf("ListKind = %q", ListKind(WantKind))
	}
}

func TestAWantSaysWhatItIsAndItsStatusIsAnObject(t *testing.T) {
	tm := TypeMetaOf(WantKind)
	w := Want{APIVersion: tm.APIVersion, Kind: tm.Kind,
		Metadata: Metadata{Name: "n", Type: "note"},
		Status:   &WantStatus{Phase: "reaching", State: map[string]any{"content": "x"}}}
	b, _ := json.Marshal(w)
	for _, want := range []string{`"apiVersion":"mywant.io/v1"`, `"kind":"Want"`, `"status":{"phase":"reaching","state":{"content":"x"}}`} {
		if !strings.Contains(string(b), want) {
			t.Fatalf("%s lacks %s", b, want)
		}
	}
	// What a client sends, with no status, has none.
	b, _ = json.Marshal(Want{Metadata: Metadata{Name: "n", Type: "note"}})
	if strings.Contains(string(b), `"status"`) || strings.Contains(string(b), `"kind"`) {
		t.Fatalf("an empty want wrote %s", b)
	}
}

func TestAStatusSentBackAsItsPhaseIsRead(t *testing.T) {
	var w Want
	if err := json.Unmarshal([]byte(`{"metadata":{"name":"n","type":"note"},"spec":{},"status":"reaching"}`), &w); err != nil {
		t.Fatalf("a want with its old status: %v", err)
	}
	if w.Status == nil || w.Status.Phase != "reaching" {
		t.Fatalf("status = %+v", w.Status)
	}
	if err := json.Unmarshal([]byte(`{"metadata":{"name":"n","type":"note"},"spec":{},"status":{"phase":"achieved","hash":"h"}}`), &w); err != nil || w.Status.Phase != "achieved" || w.Status.Hash != "h" {
		t.Fatalf("an object status: %v %+v", err, w.Status)
	}
}

func TestAWantTypeAndARecipeAreReadInEitherForm(t *testing.T) {
	for _, doc := range []string{
		"wantType:\n  metadata:\n    name: note\n",
		"apiVersion: mywant.io/v1\nkind: WantType\nmetadata:\n  name: note\n",
		"metadata:\n  name: note\n",
	} {
		var w WantTypeWrapper
		if err := yaml.Unmarshal([]byte(doc), &w); err != nil || w.WantType.Metadata.Name != "note" {
			t.Fatalf("%q: %v %+v", doc, err, w.WantType.Metadata)
		}
	}
	var w WantTypeWrapper
	if yaml.Unmarshal([]byte("kind: Recipe\nmetadata:\n  name: x\n"), &w) == nil {
		t.Fatal("a Recipe was read as a want type")
	}
	for _, doc := range []string{
		"recipe:\n  metadata:\n    name: trip\n",
		"apiVersion: mywant.io/v1\nkind: Recipe\nmetadata:\n  name: trip\n",
	} {
		var g GenericRecipe
		if err := yaml.Unmarshal([]byte(doc), &g); err != nil || g.Recipe.Metadata.Name != "trip" {
			t.Fatalf("%q: %v", doc, err)
		}
	}
	var g GenericRecipe
	if err := json.Unmarshal([]byte(`{"apiVersion":"mywant.io/v1","kind":"Recipe","metadata":{"name":"trip"}}`), &g); err != nil || g.Recipe.Metadata.Name != "trip" {
		t.Fatalf("json unwrapped: %v", err)
	}
	if err := json.Unmarshal([]byte(`{"recipe":{"metadata":{"name":"trip"}}}`), &g); err != nil || g.Recipe.Metadata.Name != "trip" {
		t.Fatalf("json wrapped: %v", err)
	}
}
