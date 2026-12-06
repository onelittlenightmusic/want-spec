package want_spec

import "strings"

// Reading: what a want's type reads from what is handed to it — a photo, a
// screenshot, words.
//
// Where it is read: the words of a photo and what its file says (taken_at,
// place) on the device that has it — the photo itself never leaves it. What
// the words mean depends on what the photo is of, which the want it goes to
// knows: its type's ReadingDef says what such a photo is (About) and which
// fields to read from it, and how (Fields). The engine writes the prompt for
// a model from those rules (POST /wants/{id}/reading-prompt), the device runs
// its model on it, and the engine keeps only the values that are in the words.
// The same rules read a photo joined to a want's answer (a score card to the
// SmartGolf reservation it was played on) and a photo shared to the want.

// ReadingDef is what a want type reads from what is handed to it.
//
//	reading:
//	  about: A SmartGolf score card: the course, when it was played, …
//	  from: [photo]
//	  match: played_at
//	  fields:
//	    - name: score
//	      words: [スコア, 打数]
//	      rule: The player's total …
type ReadingDef struct {
	// About is what such a photo (or words) is, for the model.
	About string `json:"about,omitempty" yaml:"about,omitempty"`
	// From is what it reads: ReadingFromPhoto, ReadingFromText,
	// ReadingFromURL. None: photos.
	From []string `json:"from,omitempty" yaml:"from,omitempty"`
	// Match is the field whose time joins a photo to the answer it goes with
	// (played_at: the reservation it was played on).
	Match string `json:"match,omitempty" yaml:"match,omitempty"`
	// Fields are what is read from it.
	Fields []ReadingField `json:"fields,omitempty" yaml:"fields,omitempty"`
}

// What a type may read.
const (
	ReadingFromPhoto = "photo"
	ReadingFromText  = "text"
	ReadingFromURL   = "url"
)

// ReadingField is one field read.
type ReadingField struct {
	// Name is the field's, e.g. "score"; kept on a photo as photo-<name>.
	Name string `json:"name" yaml:"name"`
	// Words are what a question asks for it by — スコア, 打数, score.
	Words []string `json:"words,omitempty" yaml:"words,omitempty"`
	// Rule is how it is read from the words, for the model.
	Rule string `json:"rule" yaml:"rule"`
}

// Reads says whether the type reads this kind of thing (a ReadingFrom*).
func (d *ReadingDef) Reads(from string) bool {
	if d == nil || len(d.Fields) == 0 {
		return false
	}
	if len(d.From) == 0 {
		return from == ReadingFromPhoto
	}
	for _, f := range d.From {
		if f == from {
			return true
		}
	}
	return false
}

// The labels a type's reading was written in before ReadingDef — still read
// when it has no reading of its own.
const (
	// photo-reading: About.
	LegacyPhotoReadingLabel = "photo-reading"
	// photo-fields: Fields, one a line, "name | word, word | rule".
	LegacyPhotoFieldsLabel = "photo-fields"
	// photo-match: Match.
	LegacyPhotoMatchLabel = "photo-match"
)

// ReadingOf is what a type reads: its reading, else what its labels said
// (photo-reading, photo-fields, photo-match); nil when it reads nothing.
func (d *WantTypeDefinition) ReadingOf() *ReadingDef {
	if d == nil {
		return nil
	}
	if d.Reading != nil && len(d.Reading.Fields) > 0 {
		return d.Reading
	}
	labels := d.Metadata.Labels
	fields := ParseReadingFields(labels[LegacyPhotoFieldsLabel])
	if len(fields) == 0 {
		return nil
	}
	return &ReadingDef{
		About:  strings.Join(strings.Fields(labels[LegacyPhotoReadingLabel]), " "),
		From:   []string{ReadingFromPhoto},
		Match:  strings.TrimSpace(labels[LegacyPhotoMatchLabel]),
		Fields: fields,
	}
}

// ParseReadingFields reads the photo-fields label: one field a line,
// "name | word, word | rule". Lines that do not have all three are skipped.
func ParseReadingFields(spec string) []ReadingField {
	var out []ReadingField
	for _, line := range strings.Split(spec, "\n") {
		parts := strings.SplitN(line, "|", 3)
		if len(parts) != 3 {
			continue
		}
		f := ReadingField{Name: strings.TrimSpace(parts[0]), Rule: strings.Join(strings.Fields(parts[2]), " ")}
		for _, w := range strings.Split(parts[1], ",") {
			if w = strings.TrimSpace(w); w != "" {
				f.Words = append(f.Words, w)
			}
		}
		if f.Name != "" && f.Rule != "" {
			out = append(out, f)
		}
	}
	return out
}

// Reading is what was read from a photo (or words): its words, what its
// file says, and the fields its want's type read from them.
type Reading struct {
	// From is what was read: ReadingFromPhoto, ReadingFromText, ReadingFromURL.
	From string `json:"from,omitempty" yaml:"from,omitempty"`
	// Lines are the words, in reading order — a row of a photo one line, its
	// cells joined by " | ".
	Lines []string `json:"lines,omitempty" yaml:"lines,omitempty"`
	// Meta is what a photo's file says: ReadingMetaTakenAt, ReadingMetaPlace,
	// ReadingMetaCamera, ReadingMetaSize.
	Meta map[string]string `json:"meta,omitempty" yaml:"meta,omitempty"`
	// Fields are the values read by the type's rules (ReadingDef.Fields) —
	// only ones in the words.
	Fields map[string]string `json:"fields,omitempty" yaml:"fields,omitempty"`
	// Answer is the device's model's answer to the reading prompt, sent for
	// the engine to read Fields from (and check); not kept.
	Answer string `json:"answer,omitempty" yaml:"answer,omitempty"`
}

// What a photo's file says.
const (
	ReadingMetaTakenAt = "taken_at" // "2026-09-22 14:57"
	ReadingMetaPlace   = "place"    // "lat,lon"
	ReadingMetaCamera  = "camera"
	ReadingMetaSize    = "size" // "4032x3024"
)

// ReadingPromptRequest is the body of POST /wants/{id}/reading-prompt: the
// words read from a photo (or words) to be handed to that want.
type ReadingPromptRequest struct {
	From  string   `json:"from,omitempty" yaml:"from,omitempty"`
	Lines []string `json:"lines" yaml:"lines"`
}

// ReadingPrompt is POST /wants/{id}/reading-prompt: what to ask a model of
// the words, and the fields it is to answer — none when the want's type reads
// nothing from such a thing.
type ReadingPrompt struct {
	Prompt string   `json:"prompt,omitempty" yaml:"prompt,omitempty"`
	Fields []string `json:"fields" yaml:"fields"`
}

// The labels a thing's picture is read into: its words and what its file
// says (read on a device, or by the engine), and each field its want's type
// read (ThingPhotoFieldPrefix + name).
const (
	ThingPictureTextLabel    = "picture-text"
	ThingPictureTakenAtLabel = "picture-taken-at"
	ThingPicturePlaceLabel   = "picture-place"
	ThingPictureCameraLabel  = "picture-camera"
	ThingPictureSizeLabel    = "picture-size"
	ThingPhotoFieldPrefix    = "photo-"
)
