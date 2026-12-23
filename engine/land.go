package engine

import (
	"errors"

	"mtg-engine/model"
)

// ErrNoPermissionToPlay is returned when a player tries to play a card as a land from where it is, and no rule lets them (116.2a, 305.1): by default
// only the hand's lands, which a static ability or a resolution may add to ([model.CastRules]).
var ErrNoPermissionToPlay = errors.New("no rule allows playing this card from where it is")

// ErrNotALand is returned when a player tries to play a card that isn't a land as a land (305.1).
var ErrNotALand = errors.New("not a land card")

// ErrCantPlayLandNow is returned when a player tries to play a land outside a main phase of their turn, without priority or while the stack isn't empty (305.1, 505.6b).
var ErrCantPlayLandNow = errors.New("can't play a land now")

// ErrLandAlreadyPlayed is returned when a player tries to play a land after playing as many as they can this turn: one, unless effects increase the number (305.2, 305.2b).
var ErrLandAlreadyPlayed = errors.New("already played as many lands as possible this turn")

// PlayLand has the player play a land card, which the rules let them play from the zone it is in, as the card itself (305.1, 116.2a)
// and returns the permanent it becomes. It is [Game.PlayLandAs] with the front face.
func (g *Game) PlayLand(p model.PlayerID, id model.ObjectID) (model.ObjectID, error) {
	return g.PlayLandAs(p, id, model.FormNormal)
}

// PlayLandAs is [Game.PlayLand] for the face of the card the player chooses to play (712.9), as the form it has it in ([model.FormNormal] for the front face): the card enters the battlefield with that face up.
// A card that is a land and another type is played as a land only (305.9).
func (g *Game) PlayLandAs(p model.PlayerID, id model.ObjectID, face model.Form) (model.ObjectID, error) {
	permanent := g.objects.IDs() // the first object that the act makes
	if err := g.act(func(g *Game) error { return g.activation.playLand((*activationPort)(g), p, id, face) }); err != nil {
		return 0, err
	}
	return permanent, nil
}

// Permanents returns the permanents the player controls, in the order they entered the battlefield; none that is phased out (702.26b), which [Game.Object] reads on the battlefield.
func (g *Game) Permanents(p model.PlayerID) []model.ObjectID {
	return g.permanents.ControlledBy((*permanentsPort)(g), p)
}

// IsTapped reports whether the permanent is tapped; ok is false for an object that isn't on the battlefield, a phased-out permanent included,
// whose status [Game.Object] reads.
func (g *Game) IsTapped(id model.ObjectID) (tapped, ok bool) {
	return g.permanents.IsTapped((*permanentsPort)(g), id)
}

// Damage returns the damage marked on the object (120.3e); an object that has ceased to exist keeps what it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Damage(id model.ObjectID) int {
	if !g.objects.Known(id) {
		return 0
	}
	return g.objects.Object(id).Damage()
}
