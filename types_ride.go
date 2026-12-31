package want_spec

import (
	"encoding/json"
	"fmt"

	"gopkg.in/yaml.v3"
)

// CharacterRide is how a person rides with a character.
type CharacterRide struct {
	// Vehicle: RideVehiclePiggyback (left out), RideVehicleSled,
	// RideVehicleCar or RideVehicleGolfCart.
	Vehicle string `yaml:"vehicle,omitempty" json:"vehicle,omitempty"`
}

// The vehicles a person rides with a character in.
const (
	RideVehiclePiggyback = "piggyback"
	RideVehicleSled      = "sled"
	RideVehicleCar       = "car"
	RideVehicleGolfCart  = "golf_cart"
)

// RideVehicles are the vehicles known.
var RideVehicles = []string{RideVehiclePiggyback, RideVehicleSled, RideVehicleCar, RideVehicleGolfCart}

// TriggerActions: what a character does when what it told is answered —
// for each answer, its actions in order. One not taken up (Ride declined)
// stops the rest.
type TriggerActions struct {
	Yes   []TriggerAction `yaml:"yes,omitempty" json:"yes,omitempty"`
	Later []TriggerAction `yaml:"later,omitempty" json:"later,omitempty"`
}

// TriggerAction is one action: Do (TriggerDo*) and what it is done to.
// Written "- ride", "- takeTo: want", "- use: goto", "- ask: 「{item.text}」をやって", "- tour".
type TriggerAction struct {
	Do  string `json:"do"`
	Arg string `json:"arg,omitempty"`
}

// The actions a trigger's answer may do.
const (
	// TriggerDoRide: asks the person to ride with it; declined, it stops.
	TriggerDoRide = "ride"
	// TriggerDoTakeTo: takes them to the want it told of ("want").
	TriggerDoTakeTo = "takeTo"
	// TriggerDoUse: uses a capability of that want for them — one whose By
	// lets a character.
	TriggerDoUse = "use"
	// TriggerDoAsk: says to its own mind the words (Arg, {item.<field>} of
	// what it told of filled in), as the person would — for it to do it.
	TriggerDoAsk = "ask"
	// TriggerDoTour: takes them, riding, to each want what it told came from
	// (a trigger's with, in order), saying each one's words there; let down
	// at the last.
	TriggerDoTour = "tour"
)

// UnmarshalYAML takes "ride" or {takeTo: want}.
func (a *TriggerAction) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		a.Do = n.Value
		return nil
	case yaml.MappingNode:
		if len(n.Content) == 2 {
			a.Do, a.Arg = n.Content[0].Value, n.Content[1].Value
			return nil
		}
		var full struct {
			Do  string `yaml:"do"`
			Arg string `yaml:"arg"`
		}
		if err := n.Decode(&full); err != nil {
			return err
		}
		a.Do, a.Arg = full.Do, full.Arg
		return nil
	}
	return fmt.Errorf("an action is a name or {name: what}")
}

// MarshalYAML writes it back as it is written.
func (a TriggerAction) MarshalYAML() (any, error) {
	if a.Arg == "" {
		return a.Do, nil
	}
	return map[string]string{a.Do: a.Arg}, nil
}

// UnmarshalJSON takes "ride", {"takeTo": "want"} or {"do", "arg"}.
func (a *TriggerAction) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		a.Do = s
		return nil
	}
	var m map[string]string
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	if d, ok := m["do"]; ok {
		a.Do, a.Arg = d, m["arg"]
		return nil
	}
	for k, v := range m {
		a.Do, a.Arg = k, v
	}
	return nil
}

// CapabilityBy is who besides the person may use a capability for them.
type CapabilityBy struct {
	// Character: a character may, on a trigger's actions.
	Character bool `json:"character,omitempty" yaml:"character,omitempty"`
	// Needs: what must hold first ("ride": the person rides with it).
	Needs []string `json:"needs,omitempty" yaml:"needs,omitempty"`
	// Leaves: what is left to the person ("confirm": the last button).
	Leaves []string `json:"leaves,omitempty" yaml:"leaves,omitempty"`
}

// CapabilityAuto is what is shown when a character uses a capability.
// {item} is the answer item it told of (its key); {item.<field>}, a field of it.
type CapabilityAuto struct {
	// Card: "maximize" — the want's card opened full.
	Card string `json:"card,omitempty" yaml:"card,omitempty"`
	// Highlight: the item lit on its card ("{item}").
	Highlight string `json:"highlight,omitempty" yaml:"highlight,omitempty"`
	// Say: what the character says.
	Say string `json:"say,omitempty" yaml:"say,omitempty"`
	// Open: the page opened, as choosing the item does — its url and the
	// values its way is filled with, fields of the item.
	Open *SuggestOpen `json:"open,omitempty" yaml:"open,omitempty"`
	// Set: fields of the want's state written when it is used, as its own
	// buttons write them ({spotify_action: play}); {item.<field>} filled in.
	Set map[string]string `json:"set,omitempty" yaml:"set,omitempty"`
	// GuideBy: who guides on the page — "rider" (the character it rides
	// with); left out, the robot.
	GuideBy string `json:"guideBy,omitempty" yaml:"guideBy,omitempty"`
}

// AutoGuideByRider: the page is guided by the character the person rides with.
const AutoGuideByRider = "rider"
