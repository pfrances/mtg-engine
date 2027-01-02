package engine

import (
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// PlayLandAs is [Game.PlayLand] for the face of the card the player chooses to play (712.9), which the tests state as the form it has it in: it is [Game.Perform]
// of that play, and returns the permanent the card becomes.
func (g *Game) PlayLandAs(p model.PlayerID, id model.ObjectID, face model.Form) (model.ObjectID, error) {
	permanent := g.world.Objects.IDs() // the first object that the act makes
	play := Action{Kind: ActionKindPlayLand, Object: id, Way: spellcast.Way{Form: face}}
	if err := g.Perform(p, play); err != nil {
		return 0, err
	}
	return permanent, nil
}
