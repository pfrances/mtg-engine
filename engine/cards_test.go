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
