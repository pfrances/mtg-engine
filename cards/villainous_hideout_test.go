package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestVillainousHideoutHasAVillainConniveAsASorcery checks "{3}, {T}: Target Villain you control connives. Activate only as a sorcery.".
func TestVillainousHideoutHasAVillainConniveAsASorcery(t *testing.T) {
	t.Parallel()

	start := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Grizzly Bears")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Villainous Hideout"}, {Card: "Kang, Temporal Tyrant"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}},
	}
	g := mustGameAt(t, start)
	hideout, kang := g.Permanents(0)[0], g.Permanents(0)[1]
	choices := engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(kang)}}}

	if err := g.ActivateAbility(0, hideout, 2, choices); err != nil {
		t.Fatalf("ActivateAbility(0, Villainous Hideout) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 0, "Kang, Temporal Tyrant").Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("+1/+1 counters on Kang = %d, want 1", got)
	}

	start.Step = model.StepBeginningOfCombat
	g = mustGameAt(t, start)
	if err := g.ActivateAbility(0, g.Permanents(0)[0], 2, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(g.Permanents(0)[1])}}}); err == nil {
		t.Error("ActivateAbility(0, Villainous Hideout) in combat returned no error, want one")
	}
}

// TestVillainousHideoutCantTargetAnOpponentsVillain checks "target Villain you control".
func TestVillainousHideoutCantTargetAnOpponentsVillain(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Villainous Hideout"}, {Card: "Kang, Temporal Tyrant", Owner: 1, EnteredUnder: 1}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"},
		},
	})
	kang := g.Permanents(1)[0]

	if err := g.ActivateAbility(0, g.Permanents(0)[0], 2, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(kang)}}}); err == nil {
		t.Error("ActivateAbility(0, Villainous Hideout) at the opponent's Villain returned no error, want one")
	}
}

// TestVillainousHideoutManaPaysForVillains checks "{T}: Add one mana of any color. Spend this mana only to cast a Villain spell or to activate an ability of a Villain source.":
// it casts Prowler and not Grizzly Bears.
func TestVillainousHideoutManaPaysForVillains(t *testing.T) {
	t.Parallel()

	for card, tc := range map[string]struct {
		lands []engine.Permanent // without the Hideout, none makes the colored mana the card lacks
		cast  bool
	}{
		"Prowler, Clawed Thief": {lands: []engine.Permanent{{Card: "Villainous Hideout"}, {Card: "Island"}, {Card: "Island"}}, cast: true}, // no black mana
		"Grizzly Bears":         {lands: []engine.Permanent{{Card: "Villainous Hideout"}, {Card: "Island"}}},                               // no green mana
	} {
		t.Run(card, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{card}}, {Life: 20}},
				Battlefield: tc.lands,
			})

			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); (err == nil) != tc.cast {
				t.Errorf("CastSpell(0, %s) returned error %v, want it cast = %t", card, err, tc.cast)
			}
		})
	}
}
