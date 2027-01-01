package want_spec

import (
	"fmt"
	"time"
)

// Character is someone on the board — a person, played from a device, or one
// acting as a robot (label robot=true): moved by the backend, answered by the
// robot's model with its tools. What they see is theirs (their Story, what
// they remember hearing), and so is when it is worth telling: a character has
// timings, as a want type does, read off the character's own state.
//
//	apiVersion: mywant.io/v1
//	kind: Character
//	metadata:
//	  id: chr-a8092b7d
//	  name: aaa
//	  labels: {robot: "true"}
//	spec:
//	  avatar: 🦊
//	  color: "#0ea5e9"
//	  timings:
//	    - name: errand-different
//	      description: お使いで想定と違った
//	      if: errand_different
//	      notify: true
//
//	GET  /api/v1/characters/{id}?format=yaml   Character
//	POST /api/v1/characters/apply              Character (YAML or JSON) → the character as kept
//
// See spec/character-spec.yaml.
type Character struct {
	APIVersion string            `yaml:"apiVersion" json:"apiVersion"`
	Kind       string            `yaml:"kind" json:"kind"`
	Metadata   CharacterMetadata `yaml:"metadata" json:"metadata"`
	Spec       CharacterSpec     `yaml:"spec" json:"spec"`
	// Status is the server's: read, never taken from a document given to it.
	Status *CharacterStatus `yaml:"status,omitempty" json:"status,omitempty"`
}

// CharacterKind is a Character document's kind.
const CharacterKind = "Character"

// CharacterMetadata is who a character is: their identity (ID, made once),
// what they are called (Name) and their labels.
type CharacterMetadata struct {
	ID     string            `yaml:"id,omitempty" json:"id,omitempty"`
	Name   string            `yaml:"name" json:"name"`
	Labels map[string]string `yaml:"labels,omitempty" json:"labels,omitempty"`
}

// CharacterSpec is how a character looks, and when what happens to them is
// worth telling.
type CharacterSpec struct {
	// Avatar is the emoji they are drawn as.
	Avatar string `yaml:"avatar,omitempty" json:"avatar,omitempty"`
	// Color is theirs, #rrggbb.
	Color string `yaml:"color,omitempty" json:"color,omitempty"`
	// Shape is the outline they stand in ("circle", "star", …).
	Shape string `yaml:"shape,omitempty" json:"shape,omitempty"`
	// About is who they are, in their own words — what their mouth's
	// capability "about" answers with, first.
	About string `yaml:"about,omitempty" json:"about,omitempty"`
	// Timings: the moments worth telling of, as a want type's are — If,
	// OnChange, OnIncrease, OnDecrease read off the character's state
	// (CharacterState*), Murmur (said in their bubble) and Notify (a notice
	// from them). One named as a standard timing (CharacterStandardTimings)
	// takes its place; the rest of the standard ones hold as they are.
	Timings []TimingDef `yaml:"timings,omitempty" json:"timings,omitempty"`
	// Watch is what they look after, and come to tell a person of.
	Watch *CharacterWatch `yaml:"watch,omitempty" json:"watch,omitempty"`
	// Hear is what reaches them of what the wants on the board say — heard,
	// remembered, and answered when the want has something to do for the
	// person (its capabilities, not the hear). Left out: every want within
	// the board's neighborhood (DefaultCharacterHear).
	Hear []CharacterHear `yaml:"hear,omitempty" json:"hear,omitempty"`
	// Ride: how a person rides with them — the vehicle drawn (RideVehicle*).
	// Left out, on their shoulders (piggyback).
	Ride *CharacterRide `yaml:"ride,omitempty" json:"ride,omitempty"`
	// Mind is what answers what is said to them; none, a person.
	Mind *CharacterMind `yaml:"mind,omitempty" json:"mind,omitempty"`
	// AvatarImage is their own picture (a data: URL), drawn for Avatar.
	AvatarImage string `yaml:"avatarImage,omitempty" json:"avatarImage,omitempty"`
	// MoveSpeed is how fast their steps are drawn; Speed, how far they go.
	MoveSpeed int     `yaml:"moveSpeed,omitempty" json:"moveSpeed,omitempty"`
	Speed     float64 `yaml:"speed,omitempty" json:"speed,omitempty"`
	// Display is how they like the app to look and sound.
	Display *CharacterDisplay `yaml:"display,omitempty" json:"display,omitempty"`
	// AuraDefaults: their marks, by what each is on.
	AuraDefaults map[string]CharacterMark `yaml:"auraDefaults,omitempty" json:"auraDefaults,omitempty"`
}

// CharacterStatus is what the server keeps of a character.
type CharacterStatus struct {
	// CreatedAt is when they were made (RFC3339).
	CreatedAt string `yaml:"createdAt,omitempty" json:"createdAt,omitempty"`
	// AssignedDeviceIDs: the devices they are played from.
	AssignedDeviceIDs []string `yaml:"assignedDeviceIds,omitempty" json:"assignedDeviceIds,omitempty"`
	// AuraCardWantID is the want that stands for them.
	AuraCardWantID string `yaml:"auraCardWantId,omitempty" json:"auraCardWantId,omitempty"`
	// Asks: the wants they asked for, and the places those named. In the
	// file they are kept in alone; the API does not say them.
	Asks []CharacterAsk `yaml:"asks,omitempty" json:"asks,omitempty"`
}

// CharacterAsk is one want a character asked for.
type CharacterAsk struct {
	Want   string              `yaml:"want" json:"want"`
	Type   string              `yaml:"type" json:"type"`
	At     time.Time           `yaml:"at" json:"at"`
	Places []CharacterAskPlace `yaml:"places" json:"places"`
}

// CharacterAskPlace is one place a want named: its parameter, the value and
// the value's kind.
type CharacterAskPlace struct {
	Param string `yaml:"param" json:"param"`
	Value string `yaml:"value" json:"value"`
	Kind  string `yaml:"kind" json:"kind"`
}

// CharacterMind is an agent (a capability labelled mind) and what it is
// started with.
type CharacterMind struct {
	Agent  string         `yaml:"agent" json:"agent"`
	Params map[string]any `yaml:"params,omitempty" json:"params,omitempty"`
}

// CharacterDisplay is one person's look-and-feel choices; one left out is not
// chosen.
type CharacterDisplay struct {
	HeaderPosition string         `yaml:"headerPosition,omitempty" json:"headerPosition,omitempty"`
	ColorMode      string         `yaml:"colorMode,omitempty" json:"colorMode,omitempty"`
	CardHeight     string         `yaml:"cardHeight,omitempty" json:"cardHeight,omitempty"`
	SystemFontSize string         `yaml:"systemFontSize,omitempty" json:"systemFontSize,omitempty"`
	SoundEnabled   *bool          `yaml:"soundEnabled,omitempty" json:"soundEnabled,omitempty"`
	CardOpacity    *float64       `yaml:"cardOpacity,omitempty" json:"cardOpacity,omitempty"`
	IconFont       string         `yaml:"iconFont,omitempty" json:"iconFont,omitempty"`
	Language       string         `yaml:"language,omitempty" json:"language,omitempty"`
	CanvasBgColor  string         `yaml:"canvasBgColor,omitempty" json:"canvasBgColor,omitempty"`
	CanvasBgURL    string         `yaml:"canvasBgUrl,omitempty" json:"canvasBgUrl,omitempty"`
	Ext            map[string]any `yaml:"ext,omitempty" json:"ext,omitempty"`
}

// CharacterMark is a character's mark on a target: a value for it (Mode set),
// or that the one it has is good (endorse).
type CharacterMark struct {
	Target CharacterMarkTarget `yaml:"target" json:"target"`
	Value  any                 `yaml:"value" json:"value"`
	Mode   string              `yaml:"mode,omitempty" json:"mode,omitempty"`
	By     string              `yaml:"by,omitempty" json:"by,omitempty"`
}

// CharacterMarkTarget is what a mark is on.
type CharacterMarkTarget struct {
	Kind string `yaml:"kind" json:"kind"`
	Name string `yaml:"name" json:"name"`
	Path string `yaml:"path" json:"path"`
}

// The label a character acting as a robot carries ("true").
const CharacterLabelRobot = "robot"

// A character's state: the fields a character's timings read. Each is read
// when something happens to them — they hear something, come back from an
// errand, move.
const (
	// CharacterStateMood is how they feel: joy, eager, calm, waiting,
	// worried, sad — the mood of what moved them most lately.
	CharacterStateMood = "mood"
	// CharacterStateIntensity is how strongly, 0 to 1.
	CharacterStateIntensity = "intensity"
	// CharacterStateMoodUneasy is true when they are worried or sad.
	CharacterStateMoodUneasy = "mood_uneasy"
	// CharacterStatePlace is the name of what they stand on.
	CharacterStatePlace = "place"
	// CharacterStateHeard is the newest thing they remember hearing.
	CharacterStateHeard = "heard"
	// CharacterStateErrandVerdict is how the errand they are back from went:
	// same, different, unknown, or first (nothing was expected). Read only
	// as they come back.
	CharacterStateErrandVerdict = "errand_verdict"
	// CharacterStateErrandDifferent is true as they come back from an errand
	// that found something other than they expected.
	CharacterStateErrandDifferent = "errand_different"
	// CharacterStateErrandReport is what they said of it.
	CharacterStateErrandReport = "errand_report"
)

// CharacterStandardTimings are every character's unless their spec names one
// the same: an errand that found other than expected, told; a mood turned
// uneasy, said in their bubble.
func CharacterStandardTimings() []TimingDef {
	return []TimingDef{
		{
			Name: "errand-different", Description: "お使いで想定と違った", Icon: "map-pin-off",
			If: CharacterStateErrandDifferent, Notify: true, Irregular: true,
		},
		{
			Name: "uneasy", Description: "気になることができた", Icon: "cloud-rain",
			If: CharacterStateMoodUneasy, OnChange: CharacterStateMood, Murmur: true,
		},
	}
}

// CharacterTimings are a character's timings: the standard ones, each
// replaced by one of theirs of the same name, then the rest of theirs.
func CharacterTimings(own []TimingDef) []TimingDef {
	named := map[string]TimingDef{}
	for _, t := range own {
		named[t.Name] = t
	}
	var out []TimingDef
	for _, t := range CharacterStandardTimings() {
		if mine, ok := named[t.Name]; ok {
			out = append(out, mine)
			delete(named, t.Name)
			continue
		}
		out = append(out, t)
	}
	for _, t := range own {
		if _, ok := named[t.Name]; ok {
			out = append(out, t)
		}
	}
	return out
}

// CharacterHear is one thing a character hears: what a want of Type (or any,
// CharacterHearAny) says at Timings (none: any), from how far (Range).
type CharacterHear struct {
	// Type is the want type heard; CharacterHearAny, any.
	Type string `yaml:"type" json:"type"`
	// Timings: the murmurs' timings heard; none, every one.
	Timings []string `yaml:"timings,omitempty" json:"timings,omitempty"`
	// Range: HearRangeNear (the default) — within the board's neighborhood
	// of where they stand; HearRangeAny — wherever the want is.
	Range string `yaml:"range,omitempty" json:"range,omitempty"`
	// Nearest: with Range any, how many of the type nearest them (as a
	// want's hear); 0, one.
	Nearest int `yaml:"nearest,omitempty" json:"nearest,omitempty"`
}

const (
	// CharacterHearAny: a hear of any want type.
	CharacterHearAny = "any"
	// HearRangeNear: within the board's neighborhood (its near_cells).
	HearRangeNear = "near"
	// HearRangeAny: wherever the want is.
	HearRangeAny = "any"
)

// DefaultCharacterHear is what a character hears when its Hear is left out:
// every want within the neighborhood.
func DefaultCharacterHear() []CharacterHear {
	return []CharacterHear{{Type: CharacterHearAny, Range: HearRangeNear}}
}

// Near says whether h is heard within the neighborhood (its Range near or
// left out).
func (h CharacterHear) Near() bool { return h.Range == "" || h.Range == HearRangeNear }

// Of says whether h hears a want of wantType.
func (h CharacterHear) Of(wantType string) bool {
	return h.Type == CharacterHearAny || h.Type == wantType
}

// Check says what is wrong with h, if anything.
func (h CharacterHear) Check() error {
	if h.Type == "" {
		return fmt.Errorf("hear: type is required (a want type, or %q)", CharacterHearAny)
	}
	if h.Range != "" && h.Range != HearRangeNear && h.Range != HearRangeAny {
		return fmt.Errorf("hear: range %q is not %q or %q", h.Range, HearRangeNear, HearRangeAny)
	}
	return nil
}
