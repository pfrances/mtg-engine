package cards_test

import (
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestStarshipEnterpriseGetsFourChargeCountersAsALandEnters checks "Landfall — Whenever a land you control enters, put four charge counters on Starship Enterprise.".
func TestStarshipEnterpriseGetsFourChargeCountersAsALandEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, landfallStart("Starship Enterprise"))

	mustPlayFirstAndResolve(t, g)

	if got := mustPermanentNamed(t, g, 0, "Starship Enterprise").Counters.Of(model.CounterKindCharge); got != 4 {
		t.Errorf("Starship Enterprise has %d charge counters, want 4", got)
	}
}

// TestStarshipEnterpriseDrawsAsManyCardsAsItDealsCombatDamage checks "Whenever Starship Enterprise deals combat damage to a player, draw that many cards.", and
// "16+ | Flying": at 16 charge counters it is a 4/6 creature (702.184).
func TestStarshipEnterpriseDrawsAsManyCardsAsItDealsCombatDamage(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: []string{"Forest", "Forest", "Forest", "Forest", "Forest"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Starship Enterprise", Counters: model.CountersOf(model.CounterKindCharge, 16)}},
	})

	mustAttackWithFirstAndResolve(t, g)
	mustPassTo(t, g, g.Turn(), model.StepPostcombatMain)
	mustResolveStack(t, g)

	if got := g.Life(1); got != 16 {
		t.Errorf("Life(1) = %d, want 16", got)
	}
	if got := len(g.Hand(0)); got != 4 {
		t.Errorf("Hand(0) has %d cards, want 4", got)
	}
}

// TestStarshipEnterpriseDrawsNothingBelowSixteenChargeCounters checks that the combat damage ability is printed in the "16+" striation, so the Starship has it
// only from 16 charge counters (722.2, 722.2a). No catalog card makes an artifact a creature, so the test's own Probe Animator does.
func TestStarshipEnterpriseDrawsNothingBelowSixteenChargeCounters(t *testing.T) {
	t.Parallel()

	animator := model.Permanent(model.CopiableValues{
		Name: "Probe Animator", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact)}},
			Mods:    []model.Mod{model.AddTypes{Types: model.NewTypeSet(model.CardTypeCreature)}, model.SetPT{PT: model.Fixed(model.PT{Power: 3, Toughness: 3})}},
		}}},
	})
	catalog, err := engine.NewCatalog(append(cards.All(), animator)...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	g, err := engine.NewGameAt(engine.Config{
		Format: model.FormatNoCommander, Catalog: catalog,
		Checks: engine.Checks{Replay: true, Cards: true, Choices: true, RecomputeEvery: 1, Report: func(err error) { t.Error(err) }},
	}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: []string{"Forest", "Forest", "Forest"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Starship Enterprise"}, {Card: "Probe Animator"}},
	})
	if err != nil {
		t.Fatalf("NewGameAt() returned unexpected error: %v", err)
	}

	mustAttackWithFirstAndResolve(t, g)
	mustPassTo(t, g, g.Turn(), model.StepPostcombatMain)
	mustResolveStack(t, g)

	if got := g.Life(1); got != 17 {
		t.Errorf("Life(1) = %d, want 17", got)
	}
	if got := len(g.Hand(0)); got != 0 {
		t.Errorf("Hand(0) has %d cards, want 0", got)
	}
}
