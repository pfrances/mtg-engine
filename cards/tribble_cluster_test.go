package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTribbleClusterGrowsAsItsControllersCombatBegins checks "At the beginning of combat on your turn, put a +1/+1 counter on this creature." and
// "When this creature dies, create X 1/1 white Tribble creature tokens ..., where X is this creature's power.": its power as it last was (608.2h).
func TestTribbleClusterGrowsAsItsControllersCombatBegins(t *testing.T) {
	t.Parallel()

	s := searchStart("Beast Within")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Tribble Cluster"})
	g := mustGameAt(t, s)
	cluster := g.Permanents(0)[len(g.Permanents(0))-1]

	mustResolveStack(t, g)
	if got := mustPermanentNamed(t, g, 0, "Tribble Cluster").Counters; !got.IsZero() {
		t.Fatalf("Tribble Cluster has counters %v before combat, want none", got)
	}
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	mustResolveStack(t, g)
	if got := mustPermanentNamed(t, g, 0, "Tribble Cluster").Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Fatalf("Tribble Cluster has %d +1/+1 counters, want 1", got)
	}
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(cluster)}}}); err != nil {
		t.Fatalf("CastSpell(0, Beast Within) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Permanents(0)), []string{"Forest", "Forest", "Forest", "Beast Token", "Tribble Token", "Tribble Token"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}
}

// TestTribbleTokenCantBlock checks "create X 1/1 white Tribble creature tokens with \"This token can't block,\"".
func TestTribbleTokenCantBlock(t *testing.T) {
	t.Parallel()

	s := searchStart("Beast Within")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Tribble Cluster", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, s)
	bears := g.Permanents(0)[len(g.Permanents(0))-1]
	cluster := g.Permanents(1)[0]

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(cluster)}}}); err != nil {
		t.Fatalf("CastSpell(0, Beast Within) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	token := mustPermanentNamed(t, g, 1, "Tribble Token")
	if token.Power != 1 || token.Toughness != 1 || !token.Colors.Has(model.ColorWhite) || !token.Subtypes.Has("Tribble") {
		t.Errorf("Tribble Token = %d/%d, colors %v, subtypes %v, want a 1/1 white Tribble", token.Power, token.Toughness, token.Colors, token.Subtypes)
	}
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Grizzly Bears) returned unexpected error: %v", err)
	}
	passRound(t, g)

	blocker := g.Permanents(1)[len(g.Permanents(1))-1]
	if err := g.DeclareBlockers(1, []model.Block{{Blocker: blocker, Attacker: bears}}); !errors.Is(err, engine.ErrCantBlock) {
		t.Errorf("DeclareBlockers(1, %s) returned error %v, want %v", mustObject(t, g, blocker).Name, err, engine.ErrCantBlock)
	}
}
