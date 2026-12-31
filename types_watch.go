package want_spec

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// CharacterWatch is what a character looks after: what of which wants
// sets it off, and when it may come and tell a person. What is worth telling is not
// the character's to say but the want type's (a capability's Tell).
type CharacterWatch struct {
	// Beside is the want type it stands beside when it has stood nowhere yet.
	Beside string `yaml:"beside,omitempty" json:"beside,omitempty"`
	// Hours it comes between, "7-22" (this, when left out).
	Hours string `yaml:"hours,omitempty" json:"hours,omitempty"`
	// PerDay is how many things a day at most it tells one person (3, when
	// left out).
	PerDay int `yaml:"perDay,omitempty" json:"perDay,omitempty"`
	// Triggers: what has it set off by itself to tell a person, in order; the
	// first that holds is told.
	Triggers []CharacterTrigger `yaml:"triggers,omitempty" json:"triggers,omitempty"`
}

// CharacterTrigger names a capability, with a Tell, of a want type: when that
// is worth telling, the character sets off to tell it.
type CharacterTrigger struct {
	WantType   string `yaml:"wantType" json:"wantType"`
	Capability string `yaml:"capability" json:"capability"`
	// Enabled: false, it sets nobody off. Left out, it does.
	Enabled *bool `yaml:"enabled,omitempty" json:"enabled,omitempty"`
	// Actions: what it does when what it told is answered (ride, takeTo, use).
	Actions *TriggerActions `yaml:"actions,omitempty" json:"actions,omitempty"`
	// With: more tells ("weather#today"), told along with this one — those
	// of them that hold then, in order (a morning's news at once).
	With []string `yaml:"with,omitempty" json:"with,omitempty"`
	// Pick: how the want of a type its tells read is chosen, when there are
	// several (by type: {transit_search: usual}). PickUsual: the one the
	// person comes to most at this part of the day (their commute of a
	// morning among many routes). Left out: theirs, else the last.
	Pick map[string]string `yaml:"pick,omitempty" json:"pick,omitempty"`
}

// PickUsual: of several wants of a type, the one the person comes to most
// at this part of the day.
const PickUsual = "usual"

// On says whether it is enabled.
func (a CharacterTrigger) On() bool { return a.Enabled == nil || *a.Enabled }

const (
	characterWatchFrom, characterWatchTo = 7, 22
	characterWatchPerDay                 = 3
)

// Between is the hours it comes in: from the first, before the second.
func (w CharacterWatch) Between() (from, to int) {
	if _, err := fmt.Sscanf(w.Hours, "%d-%d", &from, &to); err != nil {
		return characterWatchFrom, characterWatchTo
	}
	return from, to
}

// Most is how many things a day at most it tells one person.
func (w CharacterWatch) Most() int {
	if w.PerDay > 0 {
		return w.PerDay
	}
	return characterWatchPerDay
}

// Check says what is wrong with it, every fault at once.
func (w CharacterWatch) Check() error {
	var f faults
	if w.Hours != "" {
		var from, to int
		if n, _ := fmt.Sscanf(w.Hours, "%d-%d", &from, &to); n != 2 || fmt.Sprintf("%d-%d", from, to) != w.Hours || from < 0 || to > 24 || from >= to {
			f.add("hours: %q is not like 7-22", w.Hours)
		}
	}
	if w.PerDay < 0 {
		f.add("perDay: %d is less than none", w.PerDay)
	}
	asked := map[string]bool{}
	for i, a := range w.Triggers {
		f.need(fmt.Sprintf("triggers[%d].wantType", i), a.WantType)
		f.need(fmt.Sprintf("triggers[%d].capability", i), a.Capability)
		for j, k := range a.With {
			if t, c, ok := strings.Cut(k, "#"); !ok || t == "" || c == "" {
				f.add("triggers[%d].with[%d]: %q is not like weather#today", i, j, k)
			}
		}
		if k := a.WantType + "#" + a.Capability; asked[k] {
			f.add("triggers[%d]: %s is there already", i, k)
		} else {
			asked[k] = true
		}
	}
	return errors.Join(f...)
}

// CapabilityTell is something at a time, read off the want's state — or,
// Each, off the items of its last answer, the earliest that holds — and when
// it is worth telling. By rule, no model; no want is run for it.
//
// Lengths of time are Go's ("24h", "90m"). Say, Next, Once and At take a
// field in braces ("{store}"), and Say, Next and Once also, of what is told,
// {when} (今日16:00), {day} (2026-12-27), {at} (RFC3339) and {asof}
// (（09:10の時点）; nothing when seen within the hour).
type CapabilityTell struct {
	Each bool `yaml:"each,omitempty" json:"each,omitempty"`
	// Items: with Each, the field of the answer whose items are read
	// ("emails"); left out, the answer itself.
	Items string `yaml:"items,omitempty" json:"items,omitempty"`
	// If: what must hold of it — a field, or comparisons (tell_if.go:
	// "weekly_pct >= 80", "subject ~ チェックイン", "!done", joined by &&).
	If string `yaml:"if,omitempty" json:"if,omitempty"`
	// At: when it is — a field, or fields in braces ("{date} {time}"). Left
	// out, it is now: told while If holds (Once then says how often).
	At string `yaml:"at,omitempty" json:"at,omitempty"`
	// From, Within: told when At is this far off at least, at most.
	From   string `yaml:"from,omitempty" json:"from,omitempty"`
	Within string `yaml:"within,omitempty" json:"within,omitempty"`
	// CheckedAt: the field saying when it was looked at (Each: when the answer
	// came). Fresh: not told when that is longer ago.
	CheckedAt string `yaml:"checkedAt,omitempty" json:"checkedAt,omitempty"`
	Fresh     string `yaml:"fresh,omitempty" json:"fresh,omitempty"`

	Like   *TellHabit  `yaml:"like,omitempty" json:"like,omitempty"`
	// Usual: told only in the part of the day (朝, 昼, 夕方, 夜) the person
	// most comes to a want of this type, read off the hourly statistics.
	Usual *TellUsual `yaml:"usual,omitempty" json:"usual,omitempty"`
	Unless *TellUnless `yaml:"unless,omitempty" json:"unless,omitempty"`

	// Say is told; Next, instead of it, to who has read Say in the notice.
	Say  string `yaml:"say" json:"say"`
	Next string `yaml:"next,omitempty" json:"next,omitempty"`
	// Open: the button that goes to the want; Later, the one that does not.
	Open  string `yaml:"open,omitempty" json:"open,omitempty"`
	Later string `yaml:"later,omitempty" json:"later,omitempty"`
	// Once: told once for each of these ("{at}" when left out).
	Once string `yaml:"once,omitempty" json:"once,omitempty"`
}

// TellHabit keeps to what the person usually does, read off every answer kept
// by a want of the type WantType: At, when each was.
type TellHabit struct {
	WantType string `yaml:"wantType" json:"wantType"`
	At       string `yaml:"at" json:"at"`
	// Same: a field that must be what it was most often ("store").
	Same string `yaml:"same,omitempty" json:"same,omitempty"`
	// Hour: within this of an hour they did it at. DayKind: on a weekday if
	// that was one, on a weekend if that was.
	Hour    string `yaml:"hour,omitempty" json:"hour,omitempty"`
	DayKind bool   `yaml:"dayKind,omitempty" json:"dayKind,omitempty"`
}

// TellUsual: the part of the day now is the one the person most comes to a
// want of the type in, and they have come then Least times at least (the last
// months counted).
type TellUsual struct {
	Least int `yaml:"least,omitempty" json:"least,omitempty"`
}

// Most is how many times at least (10, when left out).
func (u TellUsual) Most() int {
	if u.Least > 0 {
		return u.Least
	}
	return 10
}

// TellUnless holds a thing back while something stands already: a want of the
// type WantType whose If holds, its At still to come. Known: held back too when it
// was looked at (CheckedAt) longer ago than this, or never.
type TellUnless struct {
	WantType  string `yaml:"wantType" json:"wantType"`
	If        string `yaml:"if,omitempty" json:"if,omitempty"`
	At        string `yaml:"at,omitempty" json:"at,omitempty"`
	CheckedAt string `yaml:"checkedAt,omitempty" json:"checkedAt,omitempty"`
	Known     string `yaml:"known,omitempty" json:"known,omitempty"`
}

// Check says what is wrong with it, every fault at once.
func (t CapabilityTell) Check() error {
	var f faults
	f.need("say", t.Say)
	if t.Items != "" && !t.Each {
		f.add("items: read only with each")
	}
	if t.At == "" {
		if t.Once == "" {
			f.add("%s", errNoOnce)
		}
		if t.From != "" || t.Within != "" {
			f.add("from, within: a time to be off from; at is left out")
		}
	}
	if t.If != "" {
		if _, err := parseTellIf(t.If); err != nil {
			f.add("%s", err)
		}
	}
	f.span("from", t.From)
	f.span("within", t.Within)
	f.span("fresh", t.Fresh)
	if t.Fresh != "" && !t.Each {
		f.need("checkedAt (fresh goes by it)", t.CheckedAt)
	}
	if l := t.Like; l != nil {
		f.need("like.wantType", l.WantType)
		f.need("like.at", l.At)
		f.span("like.hour", l.Hour)
	}
	if u := t.Unless; u != nil {
		f.need("unless.wantType", u.WantType)
		f.span("unless.known", u.Known)
		if u.If == "" && u.At == "" && u.Known == "" {
			f.add("unless has no if, at or known")
		}
		if u.Known != "" {
			f.need("unless.checkedAt (known goes by it)", u.CheckedAt)
		}
	}
	return errors.Join(f...)
}

type faults []error

func (f *faults) add(format string, a ...any) { *f = append(*f, fmt.Errorf(format, a...)) }

func (f *faults) need(where, v string) {
	if strings.TrimSpace(v) == "" {
		f.add("%s is required", where)
	}
}

func (f *faults) span(where, v string) {
	if d, err := time.ParseDuration(v); v != "" && (err != nil || d < 0) {
		f.add("%s: %q is not a length of time (24h, 90m)", where, v)
	}
}
