package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const captainAmerica = "Captain America, Living Legend"

// TestCaptainAmericaUntapsACreatureOnlyTheFirstTimeItBecomesTappedEachTurn checks "Whenever a creature you control becomes tapped during your turn, if it's the first
// time that creature has become tapped this turn, untap it.".
func TestCaptainAmericaUntapsACreatureOnlyTheFirstTimeItBecomesTappedEachTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: captainAmerica}, {Card: "Llanowar Elves"}},
	})
	elves := mustPermanentNamed(t, g, 0, "Llanowar Elves").ID

	mustTapForMana(t, g, 0, elves)
	mustResolveStack(t, g)

	if mustObject(t, g, elves).Tapped {
		t.Fatal("Llanowar Elves is tapped after it became tapped the first time this turn, want untapped")
	}

	mustTapForMana(t, g, 0, elves)
	mustResolveStack(t, g)

	if !mustObject(t, g, elves).Tapped {
		t.Error("Llanowar Elves is untapped after it became tapped a second time this turn, want tapped")
	}
}

// TestCaptainAmericaUntapsNoOtherCreatureThanOneOfYoursDuringYourTurn checks "a creature you control" and "during your turn".
func TestCaptainAmericaUntapsNoOtherCreatureThanOneOfYoursDuringYourTurn(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		active model.PlayerID
		tapper model.PlayerID // whose Llanowar Elves becomes tapped
	}{
		"on_an_opponents_turn":  {active: 1, tapper: 0},
		"an_opponents_creature": {active: 0, tapper: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Active: tc.active, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
				Battlefield: []engine.Permanent{
					{Card: captainAmerica},
					{Card: "Llanowar Elves", Owner: tc.tapper, EnteredUnder: tc.tapper},
				},
			})
			elves := g.Permanents(tc.tapper)[len(g.Permanents(tc.tapper))-1]
			mustPass(t, g, g.WaitsOn().Player) // the player who isn't the active one taps

			mustTapForMana(t, g, tc.tapper, elves)
			mustResolveStack(t, g)

			if !mustObject(t, g, elves).Tapped {
				t.Error("Llanowar Elves is untapped, want tapped")
			}
		})
	}
}

// TestCaptainAmericaIgnoresATappingThatWasReversed checks 734.1: player 0 taps Llanowar Elves as they cast Chromatic Lantern, then stops before the cost is paid, so the
// Elves never became tapped, and the next time it does is the first this turn.
func TestCaptainAmericaIgnoresATappingThatWasReversed(t *testing.T) {
	t.Parallel()

	var elves model.ObjectID
	g := mustGameChoosingAt(t, payingOnlyWith{&elves}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Chromatic Lantern"}}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: captainAmerica}, {Card: "Llanowar Elves"}, {Card: "Forest"}, {Card: "Forest"},
		},
	})
	elves = mustPermanentNamed(t, g, 0, "Llanowar Elves").ID
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err == nil {
		t.Fatal("CastSpell(0, Chromatic Lantern) with {1} of {3} paid returned no error")
	}

	mustTapForMana(t, g, 0, elves)
	mustResolveStack(t, g)

	if mustObject(t, g, elves).Tapped {
		t.Error("Llanowar Elves is tapped, want untapped: the tapping that was reversed never happened")
	}
}

// payingOnlyWith activates the mana abilities of the permanent alone as a cost is paid, and stops there.
type payingOnlyWith struct{ permanent *model.ObjectID }

func (p payingOnlyWith) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionActivateMana {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	i := slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Object == *p.permanent })
	if i < 0 {
		return []int{}, true
	}
	return []int{i}, true
}

func mustTapForMana(t *testing.T, g *engine.Game, p model.PlayerID, id model.ObjectID) {
	t.Helper()

	if err := g.TapForMana(p, id, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(%d, %d) returned unexpected error: %v", p, id, err)
	}
}
