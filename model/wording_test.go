package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule603_1_ATriggerConditionReadsAsItsParts checks 603.1, 603.2c, 109.2, 700.7: a trigger condition built from who or what its event happens to,
// with its quantifier, and what happens, to whom, is described by the words of each part, as the Oracle lines of the cards quoted.
func TestRule603_1_ATriggerConditionReadsAsItsParts(t *testing.T) {
	t.Parallel()

	creature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	creatureYouControl := model.ObjectFilter{Types: creature.Types, Controller: model.ControllerYou}
	proliferate := model.Do(model.Ctx.Proliferate)
	tests := []struct {
		name    string
		ability model.TriggeredAbility
		want    string
	}{
		{ // Contaminant Grafter
			name:    "one_or_more_to_one_or_more_players",
			ability: model.Whenever(model.OneOrMore(creatureYouControl).DealCombatDamageTo(model.OneOrMorePlayers()), proliferate),
			want:    "whenever one or more creatures you control deal combat damage to one or more players",
		},
		{ // Elegy Acolyte
			name:    "one_or_more_to_a_player",
			ability: model.Whenever(model.OneOrMore(creatureYouControl).DealCombatDamageTo(model.APlayer()), proliferate),
			want:    "whenever one or more creatures you control deal combat damage to a player",
		},
		{ // Norn's Decree
			name:    "one_or_more_an_opponent_controls_to_you",
			ability: model.Whenever(model.OneOrMore(model.ObjectFilter{Types: creature.Types, Controller: model.ControllerOpponent}).DealCombatDamageTo(model.You()), proliferate),
			want:    "whenever one or more creatures an opponent controls deal combat damage to you",
		},
		{ // Fynn, the Fangbearer
			name: "a_creature_with_deathtouch",
			ability: model.Whenever(model.A(model.ObjectFilter{Types: creature.Types, Controller: model.ControllerYou, Keywords: model.NewKeywordSet(model.KeywordDeathtouch)}).
				DealsCombatDamageTo(model.APlayer()), proliferate),
			want: "whenever a creature you control with deathtouch deals combat damage to a player",
		},
		{ // Thrummingbird
			name:    "this_deals_combat_damage",
			ability: model.Whenever(model.This().DealsCombatDamageTo(model.APlayer()), proliferate),
			want:    "whenever this permanent deals combat damage to a player",
		},
		{ // Metastatic Evangel
			name:    "another_nontoken_enters",
			ability: model.Whenever(model.A(model.ObjectFilter{Types: creature.Types, Controller: model.ControllerYou, Another: true, Nontoken: true}).Enters(), proliferate),
			want:    "whenever another nontoken creature you control enters",
		},
		{ // Trumpeting Carnosaur
			name:    "this_enters",
			ability: model.Whenever(model.This().Enters(), proliferate),
			want:    "when this permanent enters",
		},
		{ // Docent of Perfection
			name:    "you_cast_an_instant_or_sorcery_spell",
			ability: model.Whenever(model.You().Cast(model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeInstant, model.CardTypeSorcery)})), proliferate),
			want:    "whenever you cast an instant or sorcery spell",
		},
		{ // Flux Channeler
			name:    "you_cast_a_noncreature_spell",
			ability: model.Whenever(model.You().Cast(model.A(model.ObjectFilter{ExcludedTypes: creature.Types})), proliferate),
			want:    "whenever you cast a noncreature spell",
		},
		{ // cascade (702.85a)
			name:    "you_cast_this_spell",
			ability: model.Whenever(model.You().Cast(model.This()), proliferate),
			want:    "when you cast this spell",
		},
		{ // Venerated Rotpriest
			name:    "becomes_the_target_of_a_spell",
			ability: model.Whenever(model.A(creatureYouControl).BecomesTheTargetOf(model.A(model.ObjectFilter{})), proliferate),
			want:    "whenever a creature you control becomes the target of a spell",
		},
		{ // Evolution Sage
			name:    "a_land_you_control_enters",
			ability: model.Whenever(model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand), Controller: model.ControllerYou}).Enters(), proliferate),
			want:    "whenever a land you control enters",
		},
		{ // Luminous Phantom
			name:    "another_leaves_the_battlefield",
			ability: model.Whenever(model.A(model.ObjectFilter{Types: creature.Types, Controller: model.ControllerYou, Another: true}).LeavesTheBattlefield(), proliferate),
			want:    "whenever another creature you control leaves the battlefield",
		},
		{ // Archangel Avacyn
			name:    "a_non_angel_creature_dies",
			ability: model.Whenever(model.A(model.ObjectFilter{Types: creature.Types, Controller: model.ControllerYou, ExcludedSubtypes: model.ListOf("Angel")}).Dies(), proliferate),
			want:    "whenever a non-Angel creature you control dies",
		},
		{ // Atraxa, Praetors' Voice
			name:    "your_end_step",
			ability: model.Whenever(model.BeginningOf(model.You(), model.StepEnd), proliferate),
			want:    "at the beginning of your end step",
		},
		{ // Dress Down
			name:    "the_end_step",
			ability: model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), proliferate),
			want:    "at the beginning of the end step",
		},
		{
			name:    "each_opponents_upkeep",
			ability: model.Whenever(model.BeginningOf(model.AnOpponent(), model.StepUpkeep), proliferate),
			want:    "at the beginning of each opponent's upkeep",
		},
		{ // Voidwing Hybrid
			name:    "you_proliferate",
			ability: model.Whenever(model.You().Proliferate(), proliferate),
			want:    "whenever you proliferate",
		},
		{ // Norn's Decree
			name:    "a_player_attacks",
			ability: model.Whenever(model.APlayer().Attack(), proliferate),
			want:    "whenever a player attacks",
		},
		{ // Breena, the Demagogue
			name:    "a_player_attacks_an_opponent",
			ability: model.Whenever(model.APlayer().AttackPlayer(model.AnOpponent()), proliferate),
			want:    "whenever a player attacks an opponent",
		},
		{ // Avacyn, the Purifier
			name:    "this_transforms",
			ability: model.Whenever(model.This().Transforms(), proliferate),
			want:    "when this permanent transforms",
		},
		{
			name:    "a_creature_token_attacks",
			ability: model.Whenever(model.A(model.ObjectFilter{Types: creature.Types, Token: true}).Attacks(), proliferate),
			want:    "whenever a creature token attacks",
		},
		{
			name:    "an_artifact_or_creature_enters",
			ability: model.Whenever(model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature)}).Enters(), proliferate),
			want:    "whenever an artifact or creature enters",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.ability.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}
