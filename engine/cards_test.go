package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestCheckDefinitionRejectsAnEffectThatDoesntFitItsTargets checks that a card definition is malformed when one of its effects uses a target its ability doesn't have,
// or one of a kind that doesn't fit what the effect does with it: an object for one it exiles, destroys or counters, whose controller or power it uses,
// a player for one it affects; or when its amount reads the permanent it modifies ("its controller") and it modifies none.
func TestCheckDefinitionRejectsAnEffectThatDoesntFitItsTargets(t *testing.T) {
	t.Parallel()

	permanent := engine.TargetSpec{Kind: engine.TargetKindPermanent}
	spell := engine.TargetSpec{Kind: engine.TargetKindSpell}
	player := engine.TargetSpec{Kind: engine.TargetKindPlayer}
	tests := []struct {
		name    string
		targets []engine.TargetSpec
		effect  engine.Effect
		wantErr bool
	}{
		{name: "exile_a_permanent", targets: []engine.TargetSpec{permanent}, effect: engine.Effect{Kind: engine.EffectKindExile}},
		{name: "counter_the_second_target", targets: []engine.TargetSpec{player, spell}, effect: engine.Effect{Kind: engine.EffectKindCounter, Target: 1}},
		{name: "power_of_a_permanent", targets: []engine.TargetSpec{permanent}, effect: engine.Effect{Kind: engine.EffectKindGainLife, Amount: engine.PowerOfTarget(0)}},
		{name: "target_player_draws", targets: []engine.TargetSpec{player}, effect: engine.Effect{Kind: engine.EffectKindDraw, Players: engine.PlayersTarget, Amount: engine.Fixed(1)}},
		{name: "no_target_to_exile", effect: engine.Effect{Kind: engine.EffectKindExile}, wantErr: true},
		{name: "destroy_beyond_the_targets", targets: []engine.TargetSpec{permanent}, effect: engine.Effect{Kind: engine.EffectKindDestroy, Target: 1}, wantErr: true},
		{name: "exile_a_player", targets: []engine.TargetSpec{player}, effect: engine.Effect{Kind: engine.EffectKindExile}, wantErr: true},
		{name: "counter_a_player", targets: []engine.TargetSpec{player}, effect: engine.Effect{Kind: engine.EffectKindCounter}, wantErr: true},
		{name: "power_beyond_the_targets", effect: engine.Effect{Kind: engine.EffectKindGainLife, Amount: engine.PowerOfTarget(0)}, wantErr: true},
		{name: "power_of_a_player", targets: []engine.TargetSpec{player}, effect: engine.Effect{Kind: engine.EffectKindGainLife, Amount: engine.PowerOfTarget(0)}, wantErr: true},
		{
			name: "controller_of_a_player", targets: []engine.TargetSpec{player},
			effect: engine.Effect{Kind: engine.EffectKindGainLife, Players: engine.PlayersTargetController, Amount: engine.Fixed(1)}, wantErr: true,
		},
		{
			name:   "its_controller_for_life_lost",
			effect: engine.Effect{Kind: engine.EffectKindLoseLife, Players: engine.PlayersEachOpponent, Amount: engine.PoisonCountersOfItsController()}, wantErr: true,
		},
		{
			name: "its_controller_for_a_modified_target", targets: []engine.TargetSpec{permanent},
			effect: engine.Effect{Kind: engine.EffectKindModifyPT, Amount: engine.PoisonCountersOfItsController(), PT: engine.PTChange{Power: -1, Toughness: -1}},
		},
		{
			name: "target_permanent_draws", targets: []engine.TargetSpec{permanent},
			effect: engine.Effect{Kind: engine.EffectKindDraw, Players: engine.PlayersTarget, Amount: engine.Fixed(1)}, wantErr: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			def := &engine.CardDef{Name: "Test Spell", Types: engine.NewTypeSet(engine.CardTypeInstant), Abilities: []engine.Ability{{Targets: tc.targets, Effects: []engine.Effect{tc.effect}}}}

			if err := engine.CheckDefinition(def); (err != nil) != tc.wantErr {
				t.Errorf("CheckDefinition(%+v) = %v, want error presence = %t", tc.effect, err, tc.wantErr)
			}
		})
	}
}

// TestCheckDefinitionRejectsACostThatDoesntFitWhatItIsTheCostOf checks that a card definition is malformed when a cost has life to pay other than a fixed number or X,
// or when a spell's additional cost acts on the permanent whose ability it would be: a spell is none (118.8).
func TestCheckDefinitionRejectsACostThatDoesntFitWhatItIsTheCostOf(t *testing.T) {
	t.Parallel()

	instant := engine.NewTypeSet(engine.CardTypeInstant)
	draw := []engine.Effect{{Kind: engine.EffectKindDraw, Amount: engine.Fixed(1)}}
	tests := []struct {
		name    string
		def     engine.CardDef
		wantErr bool
	}{
		{name: "spell_pays_x_life", def: engine.CardDef{Types: instant, AdditionalCost: engine.Cost{Life: engine.ValueOfX()}}},
		{name: "spell_pays_2_life", def: engine.CardDef{Types: instant, AdditionalCost: engine.Cost{Life: engine.Fixed(2)}}},
		{name: "spell_taps_itself", def: engine.CardDef{Types: instant, AdditionalCost: engine.Cost{Tap: true}}, wantErr: true},
		{name: "spell_sacrifices_itself", def: engine.CardDef{Types: instant, AdditionalCost: engine.Cost{SacrificeSelf: true}}, wantErr: true},
		{
			name: "spell_removes_its_counters", wantErr: true,
			def: engine.CardDef{Types: instant, AdditionalCost: engine.Cost{RemoveCounters: engine.CounterCost{Kind: engine.CounterKindPlusOnePlusOne, N: 1}}},
		},
		{
			name: "spell_pays_life_by_a_count", wantErr: true,
			def: engine.CardDef{Types: instant, AdditionalCost: engine.Cost{Life: engine.CountOf(engine.ObjectFilter{})}},
		},
		{
			name: "ability_pays_x_life",
			def:  engine.CardDef{Types: engine.NewTypeSet(engine.CardTypeArtifact), Abilities: []engine.Ability{{Activated: true, Cost: engine.Cost{Life: engine.ValueOfX()}, Effects: draw}}},
		},
		{
			name: "ability_pays_life_by_its_controller", wantErr: true,
			def: engine.CardDef{
				Types:     engine.NewTypeSet(engine.CardTypeArtifact),
				Abilities: []engine.Ability{{Activated: true, Cost: engine.Cost{Life: engine.PoisonCountersOfItsController()}, Effects: draw}},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			def := tc.def
			def.Name = "Test Card"

			if err := engine.CheckDefinition(&def); (err != nil) != tc.wantErr {
				t.Errorf("CheckDefinition(%+v) = %v, want error presence = %t", def, err, tc.wantErr)
			}
		})
	}
}

// TestCheckDefinitionRejectsAChangeToPowerAndToughnessNotInItsCanonicalForm checks that a card definition is malformed when an effect modifying power and toughness
// has a fixed amount other than 1: a fixed change is written whole with the amount 1, "gets -4/-4" being Fixed(1) with -4/-4,
// so an effect without an amount, which would change nothing, isn't one.
func TestCheckDefinitionRejectsAChangeToPowerAndToughnessNotInItsCanonicalForm(t *testing.T) {
	t.Parallel()

	permanent := []engine.TargetSpec{{Kind: engine.TargetKindPermanent}}
	minusFour := engine.PTChange{Power: -4, Toughness: -4}
	minusOne := engine.PTChange{Power: -1, Toughness: -1}
	tests := []struct {
		name    string
		targets []engine.TargetSpec
		effect  engine.Effect
		wantErr bool
	}{
		{name: "fixed_change_whole", targets: permanent, effect: engine.Effect{Kind: engine.EffectKindModifyPT, Amount: engine.Fixed(1), PT: minusFour}},
		{name: "x_times_the_change", effect: engine.Effect{Kind: engine.EffectKindModifyEachPT, Amount: engine.ValueOfX(), PT: minusOne}},
		{name: "no_amount", targets: permanent, effect: engine.Effect{Kind: engine.EffectKindModifyPT, PT: minusFour}, wantErr: true},
		{name: "each_without_an_amount", effect: engine.Effect{Kind: engine.EffectKindModifyEachPT, PT: minusOne}, wantErr: true},
		{name: "fixed_amount_of_4", targets: permanent, effect: engine.Effect{Kind: engine.EffectKindModifyPT, Amount: engine.Fixed(4), PT: minusOne}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			def := &engine.CardDef{Name: "Test Spell", Types: engine.NewTypeSet(engine.CardTypeInstant), Abilities: []engine.Ability{{Targets: tc.targets, Effects: []engine.Effect{tc.effect}}}}

			if err := engine.CheckDefinition(def); (err != nil) != tc.wantErr {
				t.Errorf("CheckDefinition(%+v) = %v, want error presence = %t", tc.effect, err, tc.wantErr)
			}
		})
	}
}

// TestTestCardsAreChecked checks that a card a test puts into the game without the catalog is checked as the catalog's are,
// so that no test runs a card no catalog would hold.
func TestTestCardsAreChecked(t *testing.T) {
	t.Parallel()

	put := map[string]func(*engine.Game, engine.PlayerID, *engine.CardDef) engine.ObjectID{
		"hand":         engine.PutCardInHand,
		"battlefield":  engine.PutCardOntoBattlefield,
		"command_zone": engine.PutCommanderInCommandZone,
	}
	for name, put := range put {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGame(t, 2)
			malformed := &engine.CardDef{Name: "Test Spell", Types: engine.NewTypeSet(engine.CardTypeInstant), Abilities: []engine.Ability{{
				Effects: []engine.Effect{{Kind: engine.EffectKindExile}},
			}}}
			defer func() {
				if recover() == nil {
					t.Error("putting a malformed card into the game didn't panic, want a panic")
				}
			}()
			put(g, 0, malformed)
		})
	}
}
