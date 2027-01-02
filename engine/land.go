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
// and returns the permanent it becomes. A card that is a land and another type is played as a land only (305.9).
// It is [Game.Perform] of the play of the front face, without the [Action] that lists it; [Game.Perform] plays another face the player chooses (712.9).
func (g *Game) PlayLand(p model.PlayerID, id model.ObjectID) (model.ObjectID, error) {
	permanent := g.world.Objects.IDs() // the first object that the act makes
	if err := g.act(performing{player: p, kind: ActionKindPlayLand, object: id}); err != nil {
		return 0, err
	}
	return permanent, nil
}

// Permanents returns the permanents the player controls, in the order they entered the battlefield; none that is phased out (702.26b), which [Game.Object] reads on the battlefield.
func (g *Game) Permanents(p model.PlayerID) []model.ObjectID {
	return permanents.ControlledBy(&g.world, p)
}
