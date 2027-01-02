package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestGloryToTheEmpireCreatesAWarriorForEachOpponentAndGivesCreaturesMelee(t *testing.T) {
	t.Parallel()

	s := gloryStart()
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, s)
	tokens := mustCastGlory(t, g)
	if len(tokens) != 2 {
		t.Fatalf("Klingon Warrior tokens = %d, want 2", len(tokens))
	}
	colonist := g.Permanents(0)[0]
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	passRound(t, g)
	// the tokens have haste, as the Colonist has been around
	attacks := []model.Attack{{Attacker: tokens[0], Defender: 1}, {Attacker: colonist, Defender: 2}}
	if err := g.DeclareAttackers(0, attacks); err != nil {
		t.Fatalf("DeclareAttackers(0, %+v) returned unexpected error: %v", attacks, err)
	}
	mustResolveStack(t, g)

	if p, q := mustObject(t, g, tokens[0]).Power, mustObject(t, g, tokens[0]).Toughness; p != 4 || q != 3 {
		t.Errorf("attacking token = %d/%d, want 4/3", p, q)
	}
	// two instances of melee, each triggering (702.121b)
	if p, q := mustObject(t, g, colonist).Power, mustObject(t, g, colonist).Toughness; p != 4 || q != 5 {
		t.Errorf("Ferocious Colonist = %d/%d, want 4/5", p, q)
	}
	if p, q := mustObject(t, g, tokens[1]).Power, mustObject(t, g, tokens[1]).Toughness; p != 2 || q != 1 {
		t.Errorf("token that didn't attack = %d/%d, want 2/1", p, q)
	}
	if o, ok := g.Object(g.Permanents(1)[0]); !ok || o.Keywords.Has(model.KeywordMelee) {
		t.Errorf("an opponent's creature has melee = %t, want false", ok && o.Keywords.Has(model.KeywordMelee))
	}
}

// gloryStart is player 0 to cast Glory to the Empire! in a three-player game, with a Ferocious Colonist on the battlefield.
func gloryStart() engine.Start {
	s := battlefrontStart("Ferocious Colonist")
	s.Players[0].Hand = []string{"Glory to the Empire!"}
	s.Battlefield = s.Battlefield[:1]
	for range 6 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Mountain"})
	}
	return s
}

// mustCastGlory has player 0 tap their Mountains and cast Glory to the Empire!, and everything resolve, and returns its two tokens.
func mustCastGlory(t *testing.T, g *engine.Game) (tokens []model.ObjectID) {
	t.Helper()

	for _, id := range g.Permanents(0) {
		if mustObject(t, g, id).Name == "Mountain" {
			if err := g.TapForMana(0, id, engine.ManaChoice{}); err != nil {
				t.Fatalf("TapForMana(0, Mountain) returned unexpected error: %v", err)
			}
		}
	}
	mustCastFromHandAndResolve(t, g)
	for _, id := range g.Permanents(0) {
		if mustObject(t, g, id).Name == "Klingon Warrior Token" {
			tokens = append(tokens, id)
		}
	}
	return tokens
}
