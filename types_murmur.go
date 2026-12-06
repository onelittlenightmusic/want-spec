package want_spec

// A murmur is something said on the board: a want's answer at one of its
// type's timings, a character's line, or what came from off the board — a
// link, words or a photo's reading shared from a phone. It is heard by the
// wants whose spec.hear names who said it (HearSpec), woken to answer; their
// answers are murmurs too (ReplyTo).
//
// A murmur is not a notice. A notice is told to the person — a badge, a push,
// read or rated by them; a murmur is said for the wants on the board to hear.
// A timing may do either or both (TimingDef Murmur, Notify): the two then
// name the same answer (Output), each its own thing.
//
// A murmur is what happened, and stays as it was said: its spec is not
// changed afterwards. What became of it — who heard it, and their answers —
// is its status.
//
//	GET  /api/v1/murmurs[?from=&to=&type=&timing=&since=&limit=&watch=true] → MurmurList
//	GET  /api/v1/murmurs/{id}                                             → Murmur
//	POST /api/v1/murmurs  Murmur (from Outside, to a want)                → Murmur, as kept
//	GET  /api/v1/wants/{id}/murmurs?as=speaker|hearer                      → MurmurList
//	POST /api/v1/wants/{id}/reading-prompt  ReadingPromptRequest          → ReadingPrompt
type Murmur struct {
	// apiVersion mywant.io/v1, kind Murmur (resource.go).
	APIVersion string         `json:"apiVersion,omitempty" yaml:"apiVersion,omitempty"`
	Kind       string         `json:"kind,omitempty" yaml:"kind,omitempty"`
	Metadata   MurmurMetadata `json:"metadata" yaml:"metadata"`
	Spec       MurmurSpec     `json:"spec" yaml:"spec"`
	Status     *MurmurStatus  `json:"status,omitempty" yaml:"status,omitempty"`
}

// MurmurMetadata is a murmur's id, when it was said, and its labels.
type MurmurMetadata struct {
	// ID is the engine's, given when it is said; left out of one sent.
	ID string `json:"id,omitempty" yaml:"id,omitempty"`
	// At is when it was said (RFC3339), the engine's.
	At string `json:"at,omitempty" yaml:"at,omitempty"`
	// Labels: what it is about and why it was said, in set words —
	// MurmurLabelTime, MurmurLabelPlace, MurmurLabelReason.
	Labels map[string]string `json:"labels,omitempty" yaml:"labels,omitempty"`
}

// The labels a murmur's metadata may carry.
const (
	// MurmurLabelTime: the time it is about (RFC3339) — a photo's taken_at,
	// a reservation's start.
	MurmurLabelTime = "time"
	// MurmurLabelPlace: the place it is about, a name or "lat,lon".
	MurmurLabelPlace = "place"
	// MurmurLabelReason: why it was said — MurmurReasonTiming,
	// MurmurReasonHeard (an answer to one heard), MurmurReasonOutside.
	MurmurLabelReason = "reason"
)

// The reasons a murmur is said.
const (
	MurmurReasonTiming  = "timing"
	MurmurReasonHeard   = "heard"
	MurmurReasonOutside = "outside"
)

// MurmurSpec is what was said, by whom, to whom.
type MurmurSpec struct {
	// From is who said it.
	From MurmurParty `json:"from" yaml:"from"`
	// To is the one it was said to — a want, for what is shared to it from
	// outside. None: said on the board, heard by whoever hears its speaker
	// (spec.hear, the nearest).
	To *MurmurParty `json:"to,omitempty" yaml:"to,omitempty"`
	// Timings are the moments it was said at: its speaker's type's timing
	// names (scored, final), or for one from outside what it holds
	// (OutsideTimingText, OutsideTimingURL, OutsideTimingPhoto).
	Timings []string `json:"timings,omitempty" yaml:"timings,omitempty"`
	// Text is what was said, in words.
	Text string `json:"text,omitempty" yaml:"text,omitempty"`
	// URL is a link it carries — one shared from outside.
	URL string `json:"url,omitempty" yaml:"url,omitempty"`
	// Output is the answer it told of, by its id in the want's history (the
	// same answer a notice of it names).
	Output *MurmurOutputRef `json:"output,omitempty" yaml:"output,omitempty"`
	// Fields are the answer's fields as told, or what came from outside
	// beside its words.
	Fields map[string]any `json:"fields,omitempty" yaml:"fields,omitempty"`
	// Change is what changed in the answer since the one before.
	Change []MurmurChange `json:"change,omitempty" yaml:"change,omitempty"`
	// Advice is what its type advised on it (take an umbrella).
	Advice []MurmurAdvice `json:"advice,omitempty" yaml:"advice,omitempty"`
	// Reading is what was read from a photo (or words) it carries — a photo
	// is never sent, only this.
	Reading *Reading `json:"reading,omitempty" yaml:"reading,omitempty"`
	// ReplyTo is the murmur this one answers, when it answers one heard.
	ReplyTo string `json:"replyTo,omitempty" yaml:"replyTo,omitempty"`
}

// MurmurParty is one who says or hears a murmur.
type MurmurParty struct {
	// Kind: MurmurPartyWant, MurmurPartyCharacter or MurmurPartyOutside.
	Kind string `json:"kind" yaml:"kind"`
	// ID is the want's or character's id; none for outside.
	ID string `json:"id,omitempty" yaml:"id,omitempty"`
	// Name is its name — for outside, where it came from ("iPhone の共有").
	Name string `json:"name,omitempty" yaml:"name,omitempty"`
	// Type is a want's type.
	Type string `json:"type,omitempty" yaml:"type,omitempty"`
}

// Who may say or hear a murmur.
const (
	MurmurPartyWant      = "Want"
	MurmurPartyCharacter = "Character"
	MurmurPartyOutside   = "Outside"
)

// HearOutside is spec.hear's type for what comes from off the board: a
// murmur from MurmurPartyOutside, said to the want.
const HearOutside = "any-outside"

// The timings of a murmur from outside — what it holds, so a want may hear
// only some (spec.hear {type: any-outside, timings: [photo]}).
const (
	OutsideTimingText  = "text"
	OutsideTimingURL   = "url"
	OutsideTimingPhoto = "photo"
)

// MurmurOutputRef names the answer a murmur told of.
type MurmurOutputRef struct {
	WantID string `json:"wantId" yaml:"wantId"`
	// ID is the answer's id in the want's history.
	ID string `json:"id" yaml:"id"`
}

// MurmurChange is one change in an answer: a field's value changed (From,
// To), or a list gained or lost items.
type MurmurChange struct {
	Kind  string             `json:"kind" yaml:"kind"`
	Field string             `json:"field" yaml:"field"`
	From  any                `json:"from,omitempty" yaml:"from,omitempty"`
	To    any                `json:"to,omitempty" yaml:"to,omitempty"`
	Items []MurmurChangeItem `json:"items,omitempty" yaml:"items,omitempty"`
}

// MurmurChangeItem is one item a list gained or lost: its key (the same for
// the same item, answer to answer) and the item.
type MurmurChangeItem struct {
	Key   string `json:"key" yaml:"key"`
	Value any    `json:"value" yaml:"value"`
}

// MurmurAdvice is one thing its type advised on the answer.
type MurmurAdvice struct {
	Kind string `json:"kind" yaml:"kind"`
	Item string `json:"item" yaml:"item"`
	Why  string `json:"why,omitempty" yaml:"why,omitempty"`
}

// MurmurStatus is what became of a murmur.
type MurmurStatus struct {
	// HeardBy are the wants that heard it, in the order they did.
	HeardBy []MurmurHearing `json:"heardBy,omitempty" yaml:"heardBy,omitempty"`
}

// MurmurHearing is one want that heard a murmur, and its answer.
type MurmurHearing struct {
	WantID   string `json:"wantId" yaml:"wantId"`
	WantName string `json:"wantName,omitempty" yaml:"wantName,omitempty"`
	At       string `json:"at" yaml:"at"`
	// ReplyID is its answer, a murmur of its own, when it said one.
	ReplyID string `json:"replyId,omitempty" yaml:"replyId,omitempty"`
}

// MurmurList is a list of murmurs, the newest first.
type MurmurList struct {
	APIVersion string   `json:"apiVersion,omitempty" yaml:"apiVersion,omitempty"`
	Kind       string   `json:"kind,omitempty" yaml:"kind,omitempty"`
	Items      []Murmur `json:"items" yaml:"items"`
}
