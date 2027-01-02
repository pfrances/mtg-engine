package engine

import (
	"mtg-engine/engine/internal/permanents"
	"mtg-engine/engine/internal/special"
	"mtg-engine/model"
)

// ErrNoPermissionToPlay is returned when a player tries to play a card as a land from where it is, and no rule lets them (116.2a, 305.1): by default
// only the hand's lands, which a static ability or a resolution may add to ([model.CastRules]).
var ErrNoPermissionToPlay = special.ErrNoPermissionToPlay

// ErrNotALand is returned when a player tries to play a card that isn't a land as a land (305.1).
var ErrNotALand = special.ErrNotALand

// ErrCantPlayLandNow is returned when a player with priority tries to play a land outside a main phase of their turn or while the stack isn't empty (305.1, 505.6b);
// without priority, the refusal is [ErrNoPriority].
var ErrCantPlayLandNow = special.ErrCantPlayLandNow

// ErrLandAlreadyPlayed is returned when a player tries to play a land after playing as many as they can this turn: one, unless effects increase the number (305.2, 305.2b).
var ErrLandAlreadyPlayed = special.ErrLandAlreadyPlayed

// PlayLand has the player play a land card, which the rules let them play from the zone it is in, as the card itself (305.1, 116.2a)
// and returns the permanent it becomes. It is [Game.PlayLandAs] with the front face.
func (g *Game) PlayLand(p model.PlayerID, id model.ObjectID) (model.ObjectID, error) {
	return g.PlayLandAs(p, id, model.FormNormal)
}

// PlayLandAs is [Game.PlayLand] for the face of the card the player chooses to play (712.9), as the form it has it in ([model.FormNormal] for the front face): the card enters the battlefield with that face up.
// A card that is a land and another type is played as a land only (305.9).
// It is [Game.Perform] of the play of a land, without the [Action] that lists it.
func (g *Game) PlayLandAs(p model.PlayerID, id model.ObjectID, face model.Form) (model.ObjectID, error) {
	permanent := g.world.Objects.IDs() // the first object that the act makes
	if err := g.act(playingLand{player: p, card: id, face: face}); err != nil {
		return 0, err
	}
	return permanent, nil
}

// Permanents returns the permanents the player controls, in the order they entered the battlefield; none that is phased out (702.26b), which [Game.Object] reads on the battlefield.
func (g *Game) Permanents(p model.PlayerID) []model.ObjectID {
	return permanents.ControlledBy(&g.world, p)
}
