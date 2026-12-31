package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// spellStart is a start of player 0's main phase with the spell in their hand and the lands on the battlefield, before the permanents given.
func spellStart(spell string, lands []string, permanents ...engine.Permanent) engine.Start {
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{spell}, Library: engine.NewLibrary("Forest", "Island")}, {Life: 20}},
	}
	for _, land := range lands {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: land})
	}
	s.Battlefield = append(s.Battlefield, permanents...)
	return s
}

// opponents is the permanents of the names that player 1 controls.
func opponents(names ...string) []engine.Permanent {
	out := make([]engine.Permanent, len(names))
	for i, name := range names {
		out[i] = engine.Permanent{Card: name, Owner: 1, EnteredUnder: 1}
	}
	return out
}

// mustCastAt has player 0 cast the first card of their hand with the target, and resolves it.
func mustCastAt(t *testing.T, g *engine.Game, target model.ObjectID, modes ...int) {
	t.Helper()

	choices := engine.CastChoices{Modes: modes, Targets: [][]model.Target{{model.TargetObject(target)}}}
	if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
		t.Fatalf("CastSpell(0, %s, %+v) returned unexpected error: %v", mustObject(t, g, g.Hand(0)[0]).Name, choices, err)
	}
	mustResolveStack(t, g)
}

// threePlayers is a start of player 0's main phase in a game of three players, with the permanents on the battlefield.
func threePlayers(permanents ...engine.Permanent) engine.Start {
	s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Battlefield: permanents}
	for range 3 {
		s.Players = append(s.Players, engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Island", "Island", "Island")})
	}
	return s
}

// permanentsNamed returns the permanents of the names that player 0 controls.
func permanentsNamed(names ...string) []engine.Permanent {
	out := make([]engine.Permanent, len(names))
	for i, name := range names {
		out[i] = engine.Permanent{Card: name}
	}
	return out
}

// lifeOfEach returns the players' life totals.
func lifeOfEach(g *engine.Game) []int {
	var out []int
	for p := range model.PlayerID(g.PlayerCount()) {
		player, _ := g.Player(p)
		out = append(out, player.Life)
	}
	return out
}

// mustAttackPlayerOne has player 0 attack player 1 with the creature, from their precombat main phase, and everything it triggers resolve.
func mustAttackPlayerOne(t *testing.T, g *engine.Game, attacker model.ObjectID) {
	t.Helper()

	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: attacker, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0, %s) returned unexpected error: %v", mustObject(t, g, attacker).Name, err)
	}
	mustResolveStack(t, g)
}

// powerToughness returns the power and toughness of the permanent of the name that player 0 controls.
func powerToughness(t *testing.T, g *engine.Game, name string) [2]int {
	t.Helper()

	o := mustPermanentNamed(t, g, 0, name)
	return [2]int{o.Power, o.Toughness}
}

// mustOpponentCastAt has player 1, who has priority, cast the first card of their hand with the target, and resolves it.
func mustOpponentCastAt(t *testing.T, g *engine.Game, target model.ObjectID, modes ...int) {
	t.Helper()

	choices := engine.CastChoices{Modes: modes, Targets: [][]model.Target{{model.TargetObject(target)}}}
	if err := g.CastSpell(1, g.Hand(1)[0], choices); err != nil {
		t.Fatalf("CastSpell(1, %s, %+v) returned unexpected error: %v", mustObject(t, g, g.Hand(1)[0]).Name, choices, err)
	}
	mustResolveStack(t, g)
}

// giftStart is [spellStart] with a library for player 1, to draw a gift from.
func giftStart(spell string, lands []string, permanents ...engine.Permanent) engine.Start {
	s := spellStart(spell, lands, permanents...)
	s.Players[1].Library = engine.NewLibrary("Island")
	return s
}
