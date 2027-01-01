package want_spec

// StateLabel is the set of valid label values for a StateDef.
type StateLabel string

const (
	StateLabelGoal     StateLabel = "goal"
	StateLabelCurrent  StateLabel = "current"
	StateLabelPlan     StateLabel = "plan"
	StateLabelInternal StateLabel = "internal"
)

// WantTypeDefinition represents a complete want type definition
type WantTypeDefinition struct {
	// apiVersion mywant.io/v1, kind WantType (resource.go). A type's file may
	// say them at its top, its fields beside them, or — as files have long
	// been written — hold the definition under wantType:.
	APIVersion          string                 `json:"apiVersion,omitempty" yaml:"apiVersion,omitempty"`
	Kind                string                 `json:"kind,omitempty" yaml:"kind,omitempty"`
	Metadata            WantTypeMetadata       `json:"metadata" yaml:"metadata"`
	Parameters          []ParameterDef         `json:"parameters" yaml:"parameters"`
	State               []StateDef             `json:"state" yaml:"state"`
	Connectivity        ConnectivityDef        `json:"connectivity" yaml:"connectivity"`
	Connect             *RequireSpec           `json:"connect,omitempty" yaml:"connect,omitempty"`
	Require             *RequireSpec           `json:"require,omitempty" yaml:"require,omitempty"`
	UsageLimit          *UsageLimitSpec        `json:"usageLimit,omitempty" yaml:"usageLimit,omitempty"`
	Requires            []string               `json:"requires,omitempty" yaml:"requires,omitempty"`
	MonitorCapabilities []MonitorCapabilityDef `json:"monitorCapabilities,omitempty" yaml:"monitorCapabilities,omitempty"`
	Capabilities        []WantCapabilityDef    `json:"capabilities,omitempty" yaml:"capabilities,omitempty"`
	FinalResultField    string                 `json:"finalResultField,omitempty" yaml:"finalResultField,omitempty"`
	GlobalOverrideFrom  string                 `json:"globalOverrideFrom,omitempty" yaml:"globalOverrideFrom,omitempty"`
	Agents              []AgentDef             `json:"agents" yaml:"agents"`
	InlineAgents        []InlineAgentDef       `json:"inlineAgents,omitempty" yaml:"inlineAgents,omitempty"`
	FinalizeWhen        *FinalizeWhen          `json:"finalizeWhen,omitempty" yaml:"finalizeWhen,omitempty"`
	// RequestAsNew: a restart of a want of this type is a new request — what
	// it had answered is to the request before, so it is not achieved again
	// until it answers this one (a transit search fixes its departure when
	// asked). Starting the server again is not a request.
	RequestAsNew bool              `json:"requestAsNew,omitempty" yaml:"requestAsNew,omitempty"`
	AchievedWhen *ConditionDef     `json:"achievedWhen,omitempty" yaml:"achievedWhen,omitempty"`
	OnInitialize *LifecycleHookDef `json:"onInitialize,omitempty" yaml:"onInitialize,omitempty"`
	OnDelete     *LifecycleHookDef `json:"onDelete,omitempty" yaml:"onDelete,omitempty"`
	OnAchieved   *LifecycleHookDef `json:"onAchieved,omitempty" yaml:"onAchieved,omitempty"`
	Constraints  []ConstraintDef   `json:"constraints" yaml:"constraints"`
	Examples     []ExampleDef      `json:"examples" yaml:"examples"`
	RelatedTypes []string          `json:"relatedTypes" yaml:"relatedTypes"`
	SeeAlso      []string          `json:"seeAlso" yaml:"seeAlso"`
	GoType       string            `json:"goType,omitempty" yaml:"goType,omitempty"`
	// Timings: the moments of the type's answer worth telling of — each a
	// want chooses, for murmuring (its tile's "!") and for notifying (a push).
	Timings []TimingDef `json:"timings,omitempty" yaml:"timings,omitempty"`
	// Hearing: what a want of this type does with a murmur it heard (spec.hear)
	// — told to the person choosing what it hears. None: it answers in a word.
	Hearing *HearingDef `json:"hearing,omitempty" yaml:"hearing,omitempty"`
	// Voice: what a want of this type says when someone stands on it, written
	// as words rather than a voice script — the type's own lines, and lines
	// for where it stands. A voice script beside the type says it instead;
	// left out, the engine's own words (where it stands, else hello).
	Voice *TypeVoiceDef `json:"voice,omitempty" yaml:"voice,omitempty"`
	// Reading: what a want of this type reads from a photo (or words) handed
	// to it — shared from outside, or joined to its answer (types_reading.go).
	// A type with none reads nothing; its photo-* labels still say it
	// (ReadingOf).
	Reading *ReadingDef `json:"reading,omitempty" yaml:"reading,omitempty"`
	// Asks: how a person asks for a want of this type, in words, and what it
	// is to be made with — what reads requests (the robot, Laya) learns from
	// them and is tested on them. Not Examples, which show a want's YAML.
	Asks []AskDef `json:"asks,omitempty" yaml:"asks,omitempty"`
}

// AskDef is one way a want of the type is asked for: what is said (Say), when
// (At, for a request whose answer turns on the time — 「10分後に…」 said at
// 19:33 is 19:43), and the parameters it is to be made with (Params, the
// right answer; a parameter left out is one the request does not say).
//
// <alias> in Say is the type's name said as any of its aliases (its label
// aliases): 「中野の<alias>」 is 「中野の天気」 and 「中野のweather」. A
// parameter given as <home> is to be the asker's home at that part of the
// day — a place not said, filled with where they go then ({at: "<home>"}
// for 「<alias>」).
type AskDef struct {
	Say    string         `json:"say" yaml:"say"`
	At     string         `json:"at,omitempty" yaml:"at,omitempty"`
	Params map[string]any `json:"params,omitempty" yaml:"params,omitempty"`
	// Variants: the same ask said other ways — the same meaning, at, and
	// params. What reads requests learns from these; Say is what it is
	// tested on, so it is tested on words it has not learnt.
	Variants []string `json:"variants,omitempty" yaml:"variants,omitempty"`
}

// How a want answers what it heard.
const (
	HearingSay     = "say"     // a word back (its voice, or its Progress)
	HearingPropose = "propose" // proposes things, done only on the person's yes
	HearingAct     = "act"     // acts at once, unasked (only on itself)
)

// HearingDef is what a type does with a murmur it heard: Kind (HearingSay,
// HearingPropose, HearingAct) and Description, said as what it does
// (「盤面で花火を上げる」).
type HearingDef struct {
	Kind        string `json:"kind,omitempty" yaml:"kind,omitempty"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

// TypeVoiceDef is a type's words for the one standing on its want. Locale:
// the language they are written in (en, ja), translated from it into the
// language each reader reads the board in. Lines: what it says (one picked,
// and kept until the want changes). Status: what it says instead while it
// stands somewhere — keyed by the want's status (waiting_user_action, failed,
// achieved …); a status not given is said in the engine's words for it, and
// where it has none (reaching, achieved), with Lines.
type TypeVoiceDef struct {
	Locale string              `json:"locale,omitempty" yaml:"locale,omitempty"`
	Lines  []string            `json:"lines,omitempty" yaml:"lines,omitempty"`
	Status map[string][]string `json:"status,omitempty" yaml:"status,omitempty"`
}

// TimingDef is one moment worth telling of, among a type's answers. The want
// says it came from its Progress (Want.Timing, a script's {"_timing": name});
// one naming If (a field that must be truthy), OnChange (a field that must
// differ from its value at the last answer), OnIncrease or OnDecrease (a field
// that must have grown or shrunk since the last answer — a number, or a
// list's length: an item added) is also read off every answer kept to the
// history; those named all hold. Murmur and Notify say whether a want that chose none of its
// own murmurs and notifies at it.
type TimingDef struct {
	Name        string `json:"name" yaml:"name"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
	// Icon names the moment's glyph (a lucide icon name, as a type's
	// type-icon label does) — drawn wherever the timing is shown.
	Icon       string `json:"icon,omitempty" yaml:"icon,omitempty"`
	If         string `json:"if,omitempty" yaml:"if,omitempty"`
	OnChange   string `json:"onChange,omitempty" yaml:"onChange,omitempty"`
	OnIncrease string `json:"onIncrease,omitempty" yaml:"onIncrease,omitempty"`
	OnDecrease string `json:"onDecrease,omitempty" yaml:"onDecrease,omitempty"`
	Murmur     bool   `json:"murmur,omitempty" yaml:"murmur,omitempty"`
	Notify     bool   `json:"notify,omitempty" yaml:"notify,omitempty"`
	// Irregular: the moment is out of the ordinary — a train late, a
	// reservation changed or taken away, a backup failed — not the answer
	// coming round as it does. What is routine a want that hears it answers
	// (spec.hear); an irregular moment is the robot's to look at, and to
	// propose what to do about it.
	Irregular bool `json:"irregular,omitempty" yaml:"irregular,omitempty"`
	// Requires: what the moment needs done — reschedule (the time planned
	// again), notify (the person told), rebook (taken again), retry (done
	// again), or a word of the type's own. Met by a capability that attends
	// to it (WantCapabilityDef.Attends), of whatever type: the moment names
	// no type that answers it.
	Requires []string `json:"requires,omitempty" yaml:"requires,omitempty"`
}

// WantTypeMetadata contains want type identity and classification
type WantTypeMetadata struct {
	Name        string            `json:"name" yaml:"name"`
	Title       string            `json:"title" yaml:"title"`
	Description string            `json:"description" yaml:"description"`
	Version     string            `json:"version" yaml:"version"`
	Category    string            `json:"category" yaml:"category"`
	Pattern     string            `json:"pattern" yaml:"pattern"`
	SystemType  bool              `json:"system_type,omitempty" yaml:"system_type,omitempty"`
	Labels      map[string]string `json:"labels,omitempty" yaml:"labels,omitempty"`
}

// ParameterDef defines a parameter for want type configuration
type ParameterDef struct {
	Name                       string          `json:"name" yaml:"name"`
	Description                string          `json:"description" yaml:"description"`
	Type                       string          `json:"type" yaml:"type"`
	Label                      string          `json:"label,omitempty" yaml:"label,omitempty"`
	Default                    any             `json:"default,omitempty" yaml:"default,omitempty"`
	DefaultGlobalParameter     string          `json:"defaultGlobalParameter,omitempty" yaml:"defaultGlobalParameter,omitempty"`
	DefaultGlobalParameterFrom string          `json:"defaultGlobalParameterFrom,omitempty" yaml:"defaultGlobalParameterFrom,omitempty"`
	Required                   bool            `json:"required" yaml:"required"`
	Validation                 ValidationRules `json:"validation,omitempty" yaml:"validation,omitempty"`
	Example                    any             `json:"example,omitempty" yaml:"example,omitempty"`
	// SubType declares a semantic category for recording things and autocomplete.
	// Examples: "location", "city", "date", "time", "port"
	SubType string `json:"subType,omitempty" yaml:"subType,omitempty"`
	// Accepts widens what may be PUT here without changing what a value entered
	// here IS. SubType is one answer to two questions — what this field takes,
	// and what a value typed into it gets remembered as — and they are not
	// always the same question. A route's `from` takes a station, a named place,
	// a coordinate or an address, and a name typed into it is still a station.
	//
	// SubType is always accepted and need not be repeated here. Empty means the
	// field takes its SubType and nothing else, which is what every parameter
	// written before this meant.
	Accepts []string `json:"accepts,omitempty" yaml:"accepts,omitempty"`
	// RecordThing controls whether user-entered values are remembered as things.
	// Defaults to true when SubType is set — except a value that names nothing
	// (a time, a date, a number: ValueSubType). Set to false for sensitive values
	// (e.g. secrets), true to remember such values all the same.
	RecordThing *bool `json:"recordThing,omitempty" yaml:"recordThing,omitempty"`
	// RecordMemo is what RecordThing was called before things were called
	// things. A want type YAML in the wild still says `recordMemo`, and it means
	// the same, so it is read — and never written back. Use ShouldRecordThing.
	//
	// Deprecated: set RecordThing.
	RecordMemo *bool `json:"recordMemo,omitempty" yaml:"recordMemo,omitempty"`
	// Title is what the parameter is called on screen, when its name — an
	// identifier, ASCII by rule — is not what anybody would call it. A web
	// want's field saved from a Japanese page is `field_1` by name and
	// 「ポスト本文」 by title.
	Title string `json:"title,omitempty" yaml:"title,omitempty"`
	// BackgroundImage is a picture of what this parameter stands for, drawn
	// behind its card: a URL, or a data: URL. A web want's parameters are the
	// objects saved on its page, and each is shown as it looked there.
	BackgroundImage string `json:"backgroundImage,omitempty" yaml:"backgroundImage,omitempty"`
	// Context is the kind of the person's context — what they are about now,
	// read from their last requests — that fills this parameter when a request
	// leaves it out: one of ContextKinds (place.destination, time.date, …). A
	// route's `to` is place.destination, so 「歩いて行くと？」 said after
	// 「国分寺までの乗り換え」 is the walk to 国分寺. A value said always wins;
	// empty, not filled.
	Context string `json:"context,omitempty" yaml:"context,omitempty"`
	// Group is the group the parameter is shown in with others: parameters of
	// one group are drawn together, and a faint rule is drawn between groups.
	// A route's from and to are one group (route), its time and whether that is
	// the arrival or the departure another (when). Empty: the GUI groups it by
	// its subType (places together, times together, the rest together).
	Group string `json:"group,omitempty" yaml:"group,omitempty"`
}

// ContextKind is one kind of what a person is about now (ParameterDef.Context):
// <category>.<kind>, the categories where, when, with whom, about what and
// how they like it.
type ContextKind struct {
	Name string `json:"name" yaml:"name"`
	// Category is the part before the dot: place, time, people, interest, preference.
	Category    string `json:"category" yaml:"category"`
	Description string `json:"description" yaml:"description"`
	// Example is a value as it is kept.
	Example string `json:"example,omitempty" yaml:"example,omitempty"`
}

// ContextKinds are every kind a parameter's Context may name, by category.
var ContextKinds = []ContextKind{
	// place — where
	{Name: "place.destination", Category: "place", Description: "the place they are going to", Example: "国分寺"},
	{Name: "place.origin", Category: "place", Description: "the place they are leaving from", Example: "中野坂上"},
	{Name: "place.area", Category: "place", Description: "the town, city or country they are asking about (not going to)", Example: "吉祥寺"},
	// time — when
	{Name: "time.date", Category: "time", Description: "the day it is for, as YYYY-MM-DD", Example: "2026-11-26"},
	{Name: "time.at", Category: "time", Description: "the time something is planned for, as HH:MM", Example: "19:00"},
	{Name: "time.arrive_by", Category: "time", Description: "the time they must be there by, as HH:MM", Example: "10:00"},
	{Name: "time.depart_at", Category: "time", Description: "the time they will leave, as HH:MM", Example: "09:15"},
	{Name: "time.duration", Category: "time", Description: "how long, as 5m, 1h30m", Example: "30m"},
	// people — with whom
	{Name: "people.party_size", Category: "people", Description: "how many people, as a number", Example: "4"},
	{Name: "people.who", Category: "people", Description: "who they are with or meeting", Example: "田中さん"},
	// interest — about what
	{Name: "interest.topic", Category: "interest", Description: "what they are doing, in a word or two", Example: "移動"},
	{Name: "interest.subject", Category: "interest", Description: "the team, event, artist or thing they are following, by name", Example: "阪神"},
	// preference — how they like it
	{Name: "preference.mode", Category: "preference", Description: "how they get there: walking, cycling, driving or transit", Example: "walking"},
	{Name: "preference.budget", Category: "preference", Description: "how much they will spend, as a number", Example: "5000"},
	{Name: "preference.cuisine", Category: "preference", Description: "the food they want", Example: "ラーメン"},
}

// ContextKindByName is the kind named, false when there is none.
func ContextKindByName(name string) (ContextKind, bool) {
	for _, k := range ContextKinds {
		if k.Name == name {
			return k, true
		}
	}
	return ContextKind{}, false
}

// AcceptedSubTypes is everything this parameter takes: its own SubType first,
// then whatever Accepts adds. Callers matching a value against a parameter walk
// this rather than SubType, so a parameter that widened what it takes does not
// have to be special-cased anywhere.
func (p ParameterDef) AcceptedSubTypes() []string {
	if p.SubType == "" && len(p.Accepts) == 0 {
		return nil
	}
	out := make([]string, 0, len(p.Accepts)+1)
	seen := map[string]bool{}
	for _, s := range append([]string{p.SubType}, p.Accepts...) {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

// ShouldRecordThing reports whether a value entered for this parameter is
// remembered. The new spelling wins; the old one is honoured; silence means yes,
// because a parameter that declares a SubType is asking to be remembered.
func (p ParameterDef) ShouldRecordThing() bool {
	if p.RecordThing != nil {
		return *p.RecordThing
	}
	if p.RecordMemo != nil {
		return *p.RecordMemo
	}
	return !ValueSubType(p.SubType)
}

// valueSubTypes are the kinds of value that name nothing: a time, a day, a
// number. "07:00" on a bed's alarm is not a place or a song one comes back
// to, and remembered as a thing it only fills the things with numbers.
// They are not recorded unless a parameter says recordThing: true.
var valueSubTypes = map[string]bool{
	"time": true, "date": true, "datetime": true, "date_and_time": true,
	"duration": true, "timer": true,
	"number": true, "int": true, "float": true, "percent": true, "percentage": true,
	"location_coordinate": true,
}

// ValueSubType: a subtype whose values name nothing (a time, a date, a
// number) — not remembered as things by default.
func ValueSubType(subType string) bool { return valueSubTypes[subType] }

// ValidationRules defines validation constraints for parameters
type ValidationRules struct {
	Min     *float64 `json:"min,omitempty" yaml:"min,omitempty"`
	Max     *float64 `json:"max,omitempty" yaml:"max,omitempty"`
	Pattern string   `json:"pattern,omitempty" yaml:"pattern,omitempty"`
	Enum    []any    `json:"enum,omitempty" yaml:"enum,omitempty"`
}

// StateDef defines a state key for a want type
type StateDef struct {
	Name         string     `json:"name" yaml:"name"`
	Description  string     `json:"description" yaml:"description"`
	Type         string     `json:"type" yaml:"type"`
	SubType      string     `json:"subType,omitempty" yaml:"subType,omitempty"`
	Label        StateLabel `json:"label,omitempty" yaml:"label,omitempty"`
	Persistent   bool       `json:"persistent" yaml:"persistent"`
	InitialValue any        `json:"initialValue,omitempty" yaml:"initialValue,omitempty"`
	Example      any        `json:"example,omitempty" yaml:"example,omitempty"`
	OnFetchData  string     `json:"onFetchData,omitempty" yaml:"onFetchData,omitempty"`
	FetchFrom    string     `json:"fetchFrom,omitempty" yaml:"fetchFrom,omitempty"`
	Exposable    bool       `json:"exposable,omitempty" yaml:"exposable,omitempty"`
	// Importable marks the mirror of Exposable: a slot this want type wants
	// filled from somewhere else, rather than a value it offers. Exposable said
	// what a want can give; nothing said what it is asking for, so a want with
	// an obvious input had no way to advertise it and the matcher had to guess
	// from names and types alone.
	Importable bool `json:"importable,omitempty" yaml:"importable,omitempty"`
	Volatile   bool `json:"volatile,omitempty" yaml:"volatile,omitempty"`
	// Result marks what the want puts out: the value it hands on to the next.
	// A result is exposed without being asked (as want:<name>/<field>), and on
	// the board the road from it carries a box holding its value — a variable,
	// a value waiting or taken. Not a label: a result may be current or goal.
	Result bool `json:"result,omitempty" yaml:"result,omitempty"`
}

// ConnectivityDef defines input/output patterns for a want type
type ConnectivityDef struct {
	Inputs  []ChannelDef `json:"inputs" yaml:"inputs"`
	Outputs []ChannelDef `json:"outputs" yaml:"outputs"`
}

// ChannelDef defines an input or output channel
type ChannelDef struct {
	Name        string `json:"name" yaml:"name"`
	Type        string `json:"type" yaml:"type"`
	DataType    string `json:"data_type,omitempty" yaml:"data_type,omitempty"`
	Description string `json:"description" yaml:"description"`
	Required    bool   `json:"required,omitempty" yaml:"required,omitempty"`
	Multiple    bool   `json:"multiple,omitempty" yaml:"multiple,omitempty"`
}

// ConnectionSpec represents a single connection definition
type ConnectionSpec struct {
	Name        string `json:"name" yaml:"name"`
	Type        string `json:"type" yaml:"type"`
	DataType    string `json:"data_type,omitempty" yaml:"data_type,omitempty"`
	Description string `json:"description" yaml:"description"`
	Required    bool   `json:"required" yaml:"required"`
	Multiple    bool   `json:"multiple" yaml:"multiple"`
}

// RequireSpec defines structured connectivity requirements
type RequireSpec struct {
	Type      string           `json:"type" yaml:"type"`
	Providers []ConnectionSpec `json:"providers,omitempty" yaml:"providers,omitempty"`
	Users     []ConnectionSpec `json:"users,omitempty" yaml:"users,omitempty"`
}

// UsageLimitSpec defines want usage limits in YAML format
type UsageLimitSpec struct {
	Providers struct {
		Min int `json:"min" yaml:"min"`
		Max int `json:"max" yaml:"max"`
	} `json:"providers" yaml:"providers"`
	Users struct {
		Min int `json:"min" yaml:"min"`
		Max int `json:"max" yaml:"max"`
	} `json:"users" yaml:"users"`
	Description string `json:"description" yaml:"description"`
}

// MonitorCapabilityDef describes a MonitorAgent capability
type MonitorCapabilityDef struct {
	Capability      string `json:"capability" yaml:"capability"`
	IntervalSeconds int    `json:"intervalSeconds,omitempty" yaml:"intervalSeconds,omitempty"`
}

// WantCapabilityDef is one thing a want of a type can answer beyond its own
// result: said in words for the robot to choose by (Description), and done by
// the server — the data named in Reads gathered and handed with Prompt to the
// model that words the answer, or Skill run. Not an agent's capability
// (Requires, MonitorCapabilities): those are what a want needs, these what it
// offers.
type WantCapabilityDef struct {
	Name        string `json:"name" yaml:"name"`
	Description string `json:"description" yaml:"description"`
	// Icon is what it is asked about, as an icon — a timing icon's name
	// (lucide, kebab-case: "music", "calendar", "flag").
	Icon string `json:"icon,omitempty" yaml:"icon,omitempty"`
	// Reads: answers | answer_photos | state.
	Reads  []string `json:"reads,omitempty" yaml:"reads,omitempty"`
	Prompt string   `json:"prompt,omitempty" yaml:"prompt,omitempty"`
	// Skill is a Machine-Readable Skill, relative to the type's directory.
	Skill string `json:"skill,omitempty" yaml:"skill,omitempty"`
	// Attends: what this meets of an irregular moment's needs (a timing's
	// Requires: reschedule, notify, rebook, retry …) — of any type's. One
	// nobody hears, the robot proposes asking a want of this type for it.
	Attends []string `json:"attends,omitempty" yaml:"attends,omitempty"`
	// Returns: answered as data, not in words — the list (or the one item)
	// in a state field, each item with its key and its labels. What another
	// want asks of this one (its inquiry), read as it stands: no model, the
	// want not run again, nothing changed.
	Returns *CapabilityReturns `json:"returns,omitempty" yaml:"returns,omitempty"`
	// Suggest: when the want offers this to whoever stays on it (a visitor,
	// spec.answer.visitor) — read off its answer as it is now, never a
	// model's judgement. The first of the type's capabilities whose suggest
	// holds is the one offered.
	Suggest *CapabilitySuggest `json:"suggest,omitempty" yaml:"suggest,omitempty"`
	// By: who besides the person may use it for them — a character, on a
	// trigger's actions (CharacterTrigger.Actions: use). Left out, nobody.
	By *CapabilityBy `json:"by,omitempty" yaml:"by,omitempty"`
	// Auto: what is shown when a character uses it for the person — the
	// custom's to say (its card, what is lit, what is said, the page opened).
	Auto *CapabilityAuto `json:"auto,omitempty" yaml:"auto,omitempty"`
	// Tell: when this is worth telling a person who did not ask. Judged for a
	// character that looks after it (CharacterWatch.Triggers), and told by them.
	Tell *CapabilityTell `json:"tell,omitempty" yaml:"tell,omitempty"`
}

// CapabilitySuggest is when a capability is offered to a visitor, and the
// fact it is offered on. Taken, the capability is done: a standard one with
// an action of the server's own, one answered when asked (asked of the
// robot for them), or, as it says, a page opened (Open), another want
// walked to (Walk), the want's card opened (Show). Each named condition holds, or it is not offered:
// If, a field of the answer that is truthy; After / Before, a time field of
// the answer (RFC3339, or HH:MM on the answer's day) that now is past / not
// yet past; Within, with Before, how soon it must come (a Go duration:
// "60m"). Fact: what is said about it, with {field} for the answer's fields
// ("前の答えは{departure}発"); the words are made from it, and say no number
// it does not hold.
type CapabilitySuggest struct {
	If     string `json:"if,omitempty" yaml:"if,omitempty"`
	After  string `json:"after,omitempty" yaml:"after,omitempty"`
	Before string `json:"before,omitempty" yaml:"before,omitempty"`
	Within string `json:"within,omitempty" yaml:"within,omitempty"`
	Fact   string `json:"fact" yaml:"fact"`
	// Done: what is said once it is done, with {field} for the fields of
	// the answer it came to ("調べ直したよ。{departure}発だよ") — so the
	// same answer found again still shows it was done. Left out, the
	// engine's own words.
	Done string `json:"done,omitempty" yaml:"done,omitempty"`
	// Open: for a capability that opens a place on a page (goto), the
	// fields of the answer it is in — the page (URL) and the values its way
	// is filled with (GotoValues). Left out: url and goto_values.
	Open *SuggestOpen `json:"open,omitempty" yaml:"open,omitempty"`
	// Walk: a want type to walk them to (the nearest want of it on the
	// board) — the place the offer is about is another want's.
	Walk string `json:"walk,omitempty" yaml:"walk,omitempty"`
	// Show: the want's own card opened, where what it offers is shown.
	Show bool `json:"show,omitempty" yaml:"show,omitempty"`
}

// SuggestOpen names the fields of an answer a place on a page is in.
type SuggestOpen struct {
	URL        string `json:"url,omitempty" yaml:"url,omitempty"`
	GotoValues string `json:"goto_values,omitempty" yaml:"goto_values,omitempty"`
}

// CapabilityReturns is what a capability answers as data: the items in the
// state field From, each known by Key and said by Labels.
type CapabilityReturns struct {
	// From is the state field the items are in: a list, or one item.
	From string `json:"from" yaml:"from"`
	// Key is the field an item is known by, answer to answer. Empty: the
	// engine's own (its id, key, where and when, url).
	Key string `json:"key,omitempty" yaml:"key,omitempty"`
	// Labels: what an item is in set words — time (RFC3339), place, title,
	// url, end (RFC3339) — each the field that holds it, or words with
	// {field} in them ("ゴルフ {store} {room}": an empty field left out of
	// them, every one empty the label left out). Left out, the engine reads
	// time and place off the item's own fields.
	Labels map[string]string `json:"labels,omitempty" yaml:"labels,omitempty"`
}

// AgentDef defines agent integration for a want type
type AgentDef struct {
	Name        string `json:"name" yaml:"name"`
	Role        string `json:"role" yaml:"role"`
	Description string `json:"description" yaml:"description"`
	Example     string `json:"example,omitempty" yaml:"example,omitempty"`
}

// InlineAgentDef defines an executable agent with inline script
type InlineAgentDef struct {
	Name       string `json:"name" yaml:"name"`
	Type       string `json:"type" yaml:"type"`
	Runtime    string `json:"runtime" yaml:"runtime"`
	Script     string `json:"script,omitempty" yaml:"script,omitempty"`
	ScriptFile string `json:"scriptFile,omitempty" yaml:"scriptFile,omitempty"`
	Interval   int    `json:"interval,omitempty" yaml:"interval,omitempty"`
}

// ConditionDef defines a single declarative state condition
type ConditionDef struct {
	Field    string `json:"field" yaml:"field"`
	Operator string `json:"operator" yaml:"operator"`
	Value    any    `json:"value" yaml:"value"`
}

// FinalizeWhen groups the conditions that determine how a ScriptableWant terminates
type FinalizeWhen struct {
	Achieved *ConditionDef `json:"achieved,omitempty" yaml:"achieved,omitempty"`
	Failed   *ConditionDef `json:"failed,omitempty" yaml:"failed,omitempty"`
}

// LifecycleHookDef defines actions executed at a want lifecycle event
type LifecycleHookDef struct {
	Params        map[string]string `json:"params,omitempty" yaml:"params,omitempty"`
	Current       map[string]any    `json:"current,omitempty" yaml:"current,omitempty"`
	Plan          map[string]any    `json:"plan,omitempty" yaml:"plan,omitempty"`
	Goal          map[string]any    `json:"goal,omitempty" yaml:"goal,omitempty"`
	MergeParent   map[string]any    `json:"mergeParent,omitempty" yaml:"mergeParent,omitempty"`
	ExecuteAgents bool              `json:"executeAgents,omitempty" yaml:"executeAgents,omitempty"`
}

// ConstraintDef defines business logic constraints
type ConstraintDef struct {
	Description string `json:"description" yaml:"description"`
	Validation  string `json:"validation" yaml:"validation"`
}

// ExampleDef defines an example usage of a want type
type ExampleDef struct {
	Name             string         `json:"name" yaml:"name"`
	Description      string         `json:"description" yaml:"description"`
	Want             map[string]any `json:"want" yaml:"want"`
	ExpectedBehavior string         `json:"expectedBehavior" yaml:"expectedBehavior"`
}

// WantTypeWrapper is the top-level YAML structure for wantType-only files
type WantTypeWrapper struct {
	WantType WantTypeDefinition `yaml:"wantType"`
}

// ConnectivityMetadata defines want connectivity requirements and constraints
type ConnectivityMetadata struct {
	RequiredInputs  int    `json:"required_inputs"`
	RequiredOutputs int    `json:"required_outputs"`
	MaxInputs       int    `json:"max_inputs"`
	MaxOutputs      int    `json:"max_outputs"`
	WantType        string `json:"want_type"`
	Description     string `json:"description"`
}
