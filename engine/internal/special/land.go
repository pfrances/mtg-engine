package special

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

var (
	// ErrNoPermissionToPlay is returned when a player tries to play a card as a land from where it is, and no rule lets them (116.2a, 305.1).
	ErrNoPermissionToPlay = errors.New("no rule allows playing this card from where it is")
	// ErrNotALand is returned when a player tries to play a card that isn't a land as a land (305.1).
	ErrNotALand = errors.New("not a land card")
	// ErrCantPlayLandNow is returned when a player tries to play a land when the timing forbids it (305.1, 505.6b).
	ErrCantPlayLandNow = errors.New("can't play a land now")
	// ErrLandAlreadyPlayed is returned when a player tries to play a land after playing as many as they can this turn (305.2, 305.2b).
	ErrLandAlreadyPlayed = errors.New("already played as many lands as possible this turn")
)

// PlayLand has player p play the face of the land card from the zone it is in as a special action (116.2a, 305.1, 712.9).
func PlayLand(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, face model.Form) error {
	if err := g.CheckInGame(p); err != nil {
		return fmt.Errorf("playing %s: %w", rules.Label(w, id), err)
	}
	if !g.HasPriority(p) || !w.CanActAtSorcerySpeed(p) {
		return fmt.Errorf("playing %s: %w", rules.Label(w, id), ErrCantPlayLandNow)
	}
	effects := rules.EffectsInForce(w)   // the one walk of the rules in force the call makes
	if !HasLandPlayLeft(w, effects, p) { // 305.2b
		return fmt.Errorf("playing %s: %w", rules.Label(w, id), ErrLandAlreadyPlayed)
	}
	if g.HiddenFrom(p, id) { // said before anything of the card, which would tell of it
		return fmt.Errorf("playing %s: %w", rules.Label(w, id), ErrNoPermissionToPlay)
	}
	if !isLandFace(w, g, id, face) {
		return fmt.Errorf("playing %s: %w", w.Name(id), ErrNotALand)
	}
	if !g.MayPlayLand(p, id, face, effects) {
		return fmt.Errorf("playing %s: %w", rules.Label(w, id), ErrNoPermissionToPlay)
	}
	putPlayedLand(w, g, p, id, face)
	g.RetainPriority() // 117.3c: playing a land is a special action (116.2a)
	return nil
}

// putPlayedLand has player p play that face of the card: it takes one of their land plays of the turn and enters with the face up it was played as (712.9).
func putPlayedLand(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, face model.Form) {
	w.Players.PlayedLand(p)
	from := w.Zone(id)
	left := g.Move(objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneBattlefield, Controller: p, Form: face}})
	w.Record(model.CardPlayed{Player: p, Card: left.Became, From: from}, g) // 701.18b
}

// PlayByInstruction has player p choose whether to play the card as a land, and with which face (712.9), as a resolving spell or ability has them do (608.2g), and
// reports whether they did. They can't if it isn't their turn (305.3) or they have no land play left (305.2b), nor with a permanent; they need no permission, as the
// instruction is one, and no player receives priority.
func PlayByInstruction(w *world.State, g Asks, p model.PlayerID, id model.ObjectID) bool {
	if w.Turn.Active() != p || w.Zone(id) == model.ZoneBattlefield || g.HiddenFrom(p, id) || !HasLandPlayLeft(w, rules.EffectsInForce(w), p) {
		return false
	}
	faces := slices.DeleteFunc(g.FormsFrom(id), func(face model.Form) bool { return !isLandFace(w, g, id, face) })
	if len(faces) == 0 {
		return false
	}
	options := make([]choices.Option, len(faces))
	for i, f := range faces {
		name := w.CharacteristicsIn(id, layers.ObjectState{Zone: w.Zone(id), Form: f, Controller: p}).Name
		options[i] = choices.Option{Kind: choices.OptionKindForm, Number: i, Form: f, Text: name}
	}
	chosen := g.Chosen(choices.Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionPlayLand}, Options: options, Most: 1})
	if len(chosen) == 0 {
		return false
	}
	putPlayedLand(w, g, p, id, options[chosen[0]].Form)
	return true
}

// normalLandPlays is the number of lands a player can play in a turn when no rule in force increases it (305.2).
const normalLandPlays = 1

// HasLandPlayLeft reports whether the number of lands player p can play this turn, one and those the rules about them among the effects add (305.2),
// is greater than the number they have already played this turn (305.2a, 305.2b).
func HasLandPlayLeft(w *world.State, effects []rules.Effect, p model.PlayerID) bool {
	n := normalLandPlays
	for _, r := range rules.Of[model.AdditionalLandPlays](w, effects) {
		if r.Mod.About(r.View, p) {
			n += r.Mod.N
		}
	}
	return n > w.Players.LandsPlayed(p)
}

// isLandFace reports whether the card has that face, [model.FormNormal] for the front, which is a land; the object's own zone and owner aside.
func isLandFace(w *world.State, g Asks, id model.ObjectID, face model.Form) bool {
	return slices.Contains(g.FormsFrom(id), face) && w.CharacteristicsIn(id, layers.ObjectState{Zone: w.Zone(id), Form: face, Controller: w.Controller(id)}).Types.Has(model.CardTypeLand)
}
