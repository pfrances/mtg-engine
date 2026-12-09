package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestRule611_2c_ArchangelAvacynGivesIndestructibleToTheCreaturesItsControllerControlsWhenItEnters checks 611.2c, 702.12a: when Archangel Avacyn enters, the creatures its controller
// controls then, itself included, are indestructible until end of turn, and the set doesn't change: another player's creature, and a creature that enters afterward, aren't.
func TestRule611_2c_ArchangelAvacynGivesIndestructibleToTheCreaturesItsControllerControlsWhenItEnters(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustCastWith(t, g, 0, "Archangel Avacyn", engine.CastChoices{}, engine.ColorWhite, engine.ColorWhite, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless)
	mustResolveStack(t, g) // the spell, then its enters trigger
	mine := g.Permanents(0)
	avacyn := mine[slices.IndexFunc(mine, func(id engine.ObjectID) bool { return g.Name(id) == "Archangel Avacyn" })]
	later := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	wantKeyword(t, g, bears, engine.KeywordIndestructible, true, "Grizzly Bears of the controller that was there")
	wantKeyword(t, g, avacyn, engine.KeywordIndestructible, true, "Archangel Avacyn")
	wantKeyword(t, g, giant, engine.KeywordIndestructible, false, "Hill Giant of another player")
	wantKeyword(t, g, later, engine.KeywordIndestructible, false, "Grizzly Bears that entered afterward")
}
