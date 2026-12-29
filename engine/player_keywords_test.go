package engine_test

// Leyline of Sanctity: "You have hexproof." True Believer: "You have shroud." (613.10, 702.11c, 702.18a)

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule702_11c_LeylineOfSanctityKeepsItsControllerFromBeingTargetedByTheirOpponents checks 702.11c, 613.10, 115.1: player 1, who controls Leyline of Sanctity,
// can't be the target of Hope Charm cast by player 0, which can target every other player, and can be the target of their own.
func TestRule702_11c_LeylineOfSanctityKeepsItsControllerFromBeingTargetedByTheirOpponents(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Leyline of Sanctity")

	if got, want := mustPlayerCandidates(t, g, 0), []model.PlayerID{0, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("the players player 0's Hope Charm can target = %v, want %v", got, want)
	}
	if err := castHopeCharmAt(g, 0, 1); !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastSpell(0, Hope Charm at player 1) returned %v, want %v", err, engine.ErrIllegalTarget)
	}
	if got, want := mustPlayerCandidates(t, g, 1), []model.PlayerID{0, 1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("the players player 1's Hope Charm can target = %v, want %v", got, want)
	}
}

// TestRule702_18a_TrueBelieverKeepsItsControllerFromBeingTargetedByAnyone checks 702.18a, 613.10, 115.1: player 1, who controls True Believer, can't be the target of Hope Charm,
// whether player 0 casts it or they do.
func TestRule702_18a_TrueBelieverKeepsItsControllerFromBeingTargetedByAnyone(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "True Believer")

	for _, p := range []model.PlayerID{0, 1} {
		if got := mustPlayerCandidates(t, g, p); slices.Contains(got, 1) {
			t.Errorf("the players player %d's Hope Charm can target = %v, want player 1 left out", p, got)
		}
	}
	if err := castHopeCharmAt(g, 0, 1); !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastSpell(0, Hope Charm at player 1) returned %v, want %v", err, engine.ErrIllegalTarget)
	}
}

// mustPlayerCandidates returns the players Hope Charm's second mode, "Target player gains 2 life", can target when player p casts it.
func mustPlayerCandidates(t *testing.T, g *engine.Game, p model.PlayerID) []model.PlayerID {
	t.Helper()

	id := engine.PutInHand(g, p, "Hope Charm")[0]
	o := g.CastOptions(p, id, engine.CastChoices{})
	i := slices.IndexFunc(o.Modes, func(m choices.ModeOption) bool { return m.Mode == 1 })
	if i < 0 || len(o.Modes[i].Targets) != 1 {
		t.Fatalf("CastOptions(%d, Hope Charm) = %+v, want the second mode, with one target", p, o)
	}
	var players []model.PlayerID
	for _, c := range o.Modes[i].Targets[0].Candidates {
		if c.Object == 0 {
			players = append(players, c.Player)
		}
	}
	return players
}

// castHopeCharmAt has player p cast Hope Charm with its second mode, targeting the player, and returns the error CastSpell returns.
func castHopeCharmAt(g *engine.Game, p, target model.PlayerID) error {
	id := engine.PutInHand(g, p, "Hope Charm")[0]
	engine.AddMana(g, p, model.ColorWhite)
	return g.CastSpell(p, id, engine.CastChoices{Modes: []int{1}, Targets: oneEach(model.TargetPlayer(target))})
}
