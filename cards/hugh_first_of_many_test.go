package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// hughStart has player 0, in their main phase, with Hugh on the battlefield, Sol Ring and Opt in hand, and Islands and a Mountain to pay with.
func hughStart() engine.Start {
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Sol Ring", "Opt"}}, {Life: 20}},
	}
	s.Battlefield = []engine.Permanent{{Card: "Hugh, First of Many"}, {Card: "Mountain"}}
	for range 7 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Island"})
	}
	return s
}

func TestHughFirstOfMany_AnArtifactSpellIsReplicated(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, hughStart())
	if err := g.CastSpell(0, mustInHand(t, g, "Sol Ring"), engine.CastChoices{Times: 2}); err != nil {
		t.Fatalf("CastSpell(Sol Ring, 2 times) returned unexpected error: %v", err)
	}
	if got, want := tappedPermanents(g), 7; got != want {
		t.Errorf("casting Sol Ring replicated twice tapped %d lands, want %d, {1} and {2}{U} twice", got, want)
	}
	mustResolveStack(t, g)

	var rings, tokens int
	for _, id := range g.Permanents(0) {
		if o, ok := g.Object(id); ok && o.Name == "Sol Ring" {
			rings++
			if o.Token {
				tokens++
			}
		}
	}
	if rings != 3 || tokens != 2 {
		t.Errorf("%d Sol Rings, %d of them tokens, want 3 and 2", rings, tokens)
	}
}

func TestHughFirstOfMany_OnlyArtifactSpells(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, hughStart())
	err := g.CastSpell(0, mustInHand(t, g, "Opt"), engine.CastChoices{Times: 1})
	if !errors.Is(err, engine.ErrIllegalTimes) {
		t.Errorf("CastSpell(Opt, 1 time) returned %v, want ErrIllegalTimes", err)
	}
}
