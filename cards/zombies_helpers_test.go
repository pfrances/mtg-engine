package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// ptOf returns the power and toughness of player p's permanent of the name.
func ptOf(t *testing.T, g *engine.Game, p model.PlayerID, name string) [2]int {
	t.Helper()

	o := mustPermanentNamed(t, g, p, name)
	return [2]int{o.Power, o.Toughness}
}

// mustActivate has player 0 activate the ability of their permanent of the name, with the choices.
func mustActivate(t *testing.T, g *engine.Game, name string, ability int, choices engine.CastChoices) {
	t.Helper()

	if err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, name).ID, ability, choices); err != nil {
		t.Fatalf("ActivateAbility(0, %s, %d) returned unexpected error: %v", name, ability, err)
	}
}

// targetingObject is the choices of an activation or a spell whose one target is the object.
func targetingObject(id model.ObjectID) engine.CastChoices {
	var choices engine.CastChoices
	choices.Targets = [][]model.Target{{model.TargetObject(id)}}
	return choices
}

// swamps returns n Swamps of player 0's.
func swamps(n int) []engine.Permanent {
	return permanentsNamed(slices.Repeat([]string{"Swamp"}, n)...)
}

// routStart is a start of player 0's main phase in which they hold Rout, the mana to cast it among the permanents.
func routStart(permanents ...engine.Permanent) engine.Start {
	return mainPhase([]string{"Rout"}, append(permanentsNamed("Plains", "Plains", "Plains", "Plains", "Plains"), permanents...)...)
}

// severedLegionToken is a token of player 0's, a Zombie.
func severedLegionToken() engine.Permanent {
	return engine.Permanent{Card: "Severed Legion", Token: true}
}

// assimilated is a game in which player 0 has just assimilated the creature card from the top of the opponent's library with Gift of Perfection: theirs no more,
// a Borg with no other creature type (701.72b). They hold Rout, and may cast it.
func assimilated(t *testing.T, card string) *engine.Game {
	t.Helper()

	s := routStart(permanentsNamed("Island", "Plains", "Plains", "Plains", "Plains", "Plains")...) // the Gift takes {4}{U}, Rout {3}{W}{W}
	s.Players[0].Hand = append(s.Players[0].Hand, "Gift of Perfection")
	s.Players[1].Library = engine.NewLibrary(card, "Forest")
	g := mustGameAt(t, s)
	mustCastAndResolve(t, g, "Gift of Perfection")
	return g
}
