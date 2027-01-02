package cards_test

import (
	"errors"
	"slices"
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
	if err := g.CastSpell(0, mustInHand(t, g, "Sol Ring"), engine.CastChoices{Times: []int{2}}); err != nil {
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

func TestHughFirstOfMany_ASpellWithMultikickerIsReplicatedToo(t *testing.T) {
	t.Parallel()

	s := hughStart()
	s.Players[0].Hand = []string{"Everflowing Chalice"}
	g := mustGameAt(t, s)
	if err := g.CastSpell(0, mustInHand(t, g, "Everflowing Chalice"), engine.CastChoices{Times: []int{1, 2}}); err != nil {
		t.Fatalf("CastSpell(Everflowing Chalice, kicked once, replicated twice) returned unexpected error: %v", err)
	}
	if got, want := tappedPermanents(g), 8; got != want {
		t.Errorf("tapped %d lands, want %d, multikicker {2} once and {2}{U} twice", got, want)
	}
	mustResolveStack(t, g)

	var counters []int
	for _, id := range g.Permanents(0) {
		if o, ok := g.Object(id); ok && o.Name == "Everflowing Chalice" {
			counters = append(counters, o.Counters.Of(model.CounterKindCharge))
		}
	}
	if want := []int{1, 1, 1}; !slices.Equal(counters, want) {
		t.Errorf("charge counters of the Chalices = %v, want %v: each copy is kicked as the spell is", counters, want)
	}
}

func TestHughFirstOfMany_ASpellWithXIsReplicated(t *testing.T) {
	t.Parallel()

	s := hughStart()
	s.Players[0].Hand = []string{"Walking Ballista"}
	g := mustGameAt(t, s)
	if err := g.CastSpell(0, mustInHand(t, g, "Walking Ballista"), engine.CastChoices{X: 2, Times: []int{1}}); err != nil {
		t.Fatalf("CastSpell(Walking Ballista, X 2, replicated once) returned unexpected error: %v", err)
	}
	if got, want := tappedPermanents(g), 7; got != want {
		t.Errorf("tapped %d lands, want %d, {2}{2} and {2}{U} once", got, want)
	}
	mustPass(t, g, 0)
	mustPass(t, g, 1)

	var values []int
	for _, id := range g.Stack() {
		if o, ok := g.Object(id); ok {
			values = append(values, o.ManaValue)
		}
	}
	if want := []int{4, 4}; !slices.Equal(values, want) {
		t.Errorf("mana values of the spells on the stack = %v, want %v: the copy has the spell's X (707.10)", values, want)
	}
}

func TestHughFirstOfMany_OnlyArtifactSpells(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, hughStart())
	err := g.CastSpell(0, mustInHand(t, g, "Opt"), engine.CastChoices{Times: []int{1}})
	if !errors.Is(err, engine.ErrIllegalTimes) {
		t.Errorf("CastSpell(Opt, 1 time) returned %v, want ErrIllegalTimes", err)
	}
}
