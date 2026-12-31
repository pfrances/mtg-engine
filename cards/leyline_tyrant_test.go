package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// burner pays the most it can of any amount of mana, and targets player 1.
type burner struct{ engine.DefaultChooser }

func (b burner) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, now bool) {
	switch {
	case c.Purpose.Action == model.ActionPayMana && c.Options[0].Kind == choices.OptionKindNumber:
		return []int{len(c.Options) - 1}, true
	case c.Purpose.Action == model.ActionTarget && slices.ContainsFunc(c.Options, targetsPlayer1):
		return []int{slices.IndexFunc(c.Options, targetsPlayer1)}, true
	}
	return b.DefaultChooser.Choose(v, c)
}

func targetsPlayer1(o choices.Option) bool {
	return o.Kind == choices.OptionKindPlayer && o.Player == 1
}

// TestLeylineTyrantDealsDamageEqualToTheRedManaPaidAsItDies checks "When this creature dies, you may pay any amount of {R}. When you do, it deals that much damage to any target." (603.12).
func TestLeylineTyrantDealsDamageEqualToTheRedManaPaidAsItDies(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		chooser engine.Chooser
		life    int
		tapped  int // the permanents player 0 has tapped, two of them for Terminate
	}{
		{name: "all_it_can", chooser: burner{}, life: 17, tapped: 5},
		{name: "declined", chooser: decliner{declined: []model.Action{model.ActionPayMana}}, life: 20, tapped: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, tc.chooser, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Terminate"}}, {Life: 20}},
				Battlefield: []engine.Permanent{
					{Card: "Leyline Tyrant"}, {Card: "Swamp"}, {Card: "Mountain"}, {Card: "Mountain"}, {Card: "Mountain"}, {Card: "Mountain"}, {Card: "Forest"},
				},
			})

			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(g.Permanents(0)[0])}}}); err != nil {
				t.Fatalf("CastSpell(0, Terminate) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := mustPlayer(t, g, 1).Life; got != tc.life {
				t.Errorf("Life(1) = %d, want %d", got, tc.life)
			}
			if got := tappedPermanents(g); got != tc.tapped {
				t.Errorf("player 0 has %d tapped permanents, want %d", got, tc.tapped)
			}
		})
	}
}

// TestLeylineTyrantsControllerDoesntLoseUnspentRedMana checks "You don't lose unspent red mana as steps and phases end.": the opponent's red mana empties (500.5).
func TestLeylineTyrantsControllerDoesntLoseUnspentRedMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Leyline Tyrant"}, {Card: "Mountain"}, {Card: "Mountain", Owner: 1, EnteredUnder: 1}},
	})
	if err := g.TapForMana(0, g.Permanents(0)[1], engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Mountain) returned unexpected error: %v", err)
	}
	g.PassPriority()
	if err := g.TapForMana(1, g.Permanents(1)[0], engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(1, Mountain) returned unexpected error: %v", err)
	}

	mustPassTo(t, g, 3, model.StepBeginningOfCombat)

	for p, want := range []int{1, 0} {
		if got := mustPlayer(t, g, model.PlayerID(p)).ManaPool[model.ColorRed]; got != want {
			t.Errorf("red mana in player %d's pool = %d, want %d", p, got, want)
		}
	}
}
