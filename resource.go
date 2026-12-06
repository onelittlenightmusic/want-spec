package want_spec

import "fmt"

// Every document MyWant keeps or hands over says what it is, as a Kubernetes
// object does: its apiVersion (ResourceAPIVersion, "mywant.io/v1") and its
// kind. A document read without them is taken for the kind it was asked as
// (a want posted to /wants is a Want); one that names another kind is not
// that kind, and is refused (CheckKind).
//
// The kinds, each with its own fields beside these two:
//
//	Want           metadata, spec, status (the engine's: WantStatus)
//	WantType       metadata, parameters, state, … (a type's definition)
//	Recipe         metadata, wants, parameters, …
//	Thing          id, subtype, value, …
//	Agent          name, type, capabilities, …
//	Capability     name, gives, …
//	Constellation  id, name, memberKind, members, …
//	Character      metadata, spec
//	CharacterSkill metadata, spec
//	Plan           metadata, spec
//	Act            metadata, spec, status
//	Murmur         metadata, spec, status (something said on the board)
//
// A list of them is {apiVersion, kind: <Kind>List, items: [...]} (ListKind).
const (
	WantKind          = "Want"
	WantTypeKind      = "WantType"
	RecipeKind        = "Recipe"
	ThingKind         = "Thing"
	AgentKind         = "Agent"
	CapabilityKind    = "Capability"
	ConstellationKind = "Constellation"
	MurmurKind        = "Murmur"
)

// TypeMeta is what a document says it is: apiVersion and kind.
type TypeMeta struct {
	APIVersion string `yaml:"apiVersion,omitempty" json:"apiVersion,omitempty"`
	Kind       string `yaml:"kind,omitempty" json:"kind,omitempty"`
}

// TypeMetaOf is the TypeMeta of a document of this kind.
func TypeMetaOf(kind string) TypeMeta {
	return TypeMeta{APIVersion: ResourceAPIVersion, Kind: kind}
}

// ListKind is the kind of a list of documents of this kind ("WantList").
func ListKind(kind string) string { return kind + "List" }

// CheckKind says whether a document read as `want` is one: apiVersion and
// kind each either left out or what they should be.
func CheckKind(apiVersion, kind, want string) error {
	if apiVersion != "" && apiVersion != ResourceAPIVersion {
		return fmt.Errorf("apiVersion %q is not %q", apiVersion, ResourceAPIVersion)
	}
	if kind != "" && kind != want {
		return fmt.Errorf("kind %q is not %q", kind, want)
	}
	return nil
}
