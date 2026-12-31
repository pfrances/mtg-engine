package model_test

import (
	"testing"

	"mtg-engine/model"
)

// draw is a trigger condition.
func draw() model.TriggerCondition[model.StepBegan] {
	return model.BeginningOf(model.You(), model.StepDraw)
}

func holds(model.View, model.StepBegan) bool { return true }

func creature(triggered ...model.TriggeredAbility) *model.OracleCard {
	abilities := make([]model.Ability, len(triggered))
	for i, t := range triggered {
		abilities[i] = t
	}
	return model.Permanent(model.CopiableValues{Name: "Test Creature", Types: model.NewTypeSet(model.CardTypeCreature), Abilities: abilities})
}

// instant returns the instant whose spell ability has the effect.
func instant(v model.CopiableValues, spell model.Effect) *model.OracleCard {
	v.Abilities = append(v.Abilities, model.SpellAbility{Effect: spell})
	return model.Instant(v)
}

// sorcery returns the sorcery whose spell ability has the effect.
func sorcery(v model.CopiableValues, spell model.Effect) *model.OracleCard {
	v.Abilities = append(v.Abilities, model.SpellAbility{Effect: spell})
	return model.Sorcery(v)
}

// castRules returns the abilities that are the rules about casting spells, a static ability.
func castRules(rs model.CastRules) []model.Ability {
	var mods []model.ScopedRulesMod
	for _, m := range rs.Permissions {
		mods = append(mods, model.ScopedRulesMod{Mod: m})
	}
	for _, m := range rs.Prohibitions {
		mods = append(mods, model.ScopedRulesMod{Mod: m})
	}
	for _, m := range rs.AsThoughFlash {
		mods = append(mods, model.ScopedRulesMod{Mod: m})
	}
	for _, m := range rs.PlayLands {
		mods = append(mods, model.ScopedRulesMod{Mod: m})
	}
	return []model.Ability{model.Static{Effect: model.Continuous{Rules: mods}}}
}

// rulesMod returns the abilities that are the one static ability with the rules modification.
func rulesMod(m model.RulesMod) []model.Ability {
	return []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: m}}}}}
}

// watchingItself returns the replacement effect as one that watches its own object's zone changes only.
func watchingItself(r model.Replacement[model.ProposedZoneChange]) model.Replacement[model.ProposedZoneChange] {
	r.This = true
	return r
}

// replacing returns the static ability with the replacement effect.
func replacing(r model.ReplacementEffect) model.Ability {
	return model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: r}}}}
}

func nothing(model.Ctx) {}

func reflexive(effect model.Effect) model.Effect {
	return model.Reflexive(model.Do, "when you do", effect)
}

func onObjects(model.Ctx, []model.ObjectID) {}

func onPlayers(model.Ctx, []model.PlayerID) {}

// TestCheckRejectsWhatIsNotACard checks that a card is rejected when the rules know none like it: without a face (the zero value) or a name (201.1),
// with card types that don't fit (110.4, 308.1), an instant or sorcery that may begin the game on the battlefield (103.6a, 110.4), with an ability that lacks a part (113.3a, 603.1, 603.4) or has one twice, functions in no zone (113.6), with a negative number (107.1b),
// or with a static ability that names a player (611.3a).
func TestCheckRejectsWhatIsNotACard(t *testing.T) {
	t.Parallel()

	spell := model.Do(nothing)
	named := model.CopiableValues{Name: "Test Spell"}
	always := func(model.View) bool { return true }
	tests := []struct {
		name    string
		card    *model.OracleCard
		wantErr bool
	}{
		{name: "creature", card: creature()},
		{name: "instant", card: instant(named, spell)},
		{
			name: "kindred_sorcery",
			card: sorcery(model.CopiableValues{Name: "Test Kindred", Types: model.NewTypeSet(model.CardTypeKindred)}, spell),
		},
		{name: "triggered_ability", card: creature(model.Whenever(draw().If(holds), model.Do(nothing)).FunctioningIn(model.ZoneGraveyard))},
		{
			name: "static_ability_naming_a_player", wantErr: true,
			card: model.Permanent(model.CopiableValues{Name: "Test Artifact", Types: model.NewTypeSet(model.CardTypeArtifact), Abilities: []model.Ability{
				model.Static{Effect: model.Continuous{Objects: model.Matching{}, Mods: []model.Mod{model.PlayerGainsControl{Player: 1}}}},
			}}),
		},
		{name: "nil", wantErr: true},
		{name: "no_face", card: &model.OracleCard{}, wantErr: true},
		{name: "no_name", card: instant(model.CopiableValues{}, spell), wantErr: true},
		{name: "no_types", card: model.Permanent(named), wantErr: true},
		{
			name: "permanent_of_an_instant", wantErr: true,
			card: model.Permanent(model.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeInstant)}),
		},
		{
			name: "instant_creature", wantErr: true,
			card: instant(model.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeCreature)}, spell),
		},
		{name: "instant_beginning_on_the_battlefield", card: instant(model.CopiableValues{Name: "Test Card", MayBeginOnBattlefield: true}, spell), wantErr: true},
		{name: "sorcery_beginning_on_the_battlefield", card: sorcery(model.CopiableValues{Name: "Test Card", MayBeginOnBattlefield: true}, spell), wantErr: true},
		{name: "instant_sorcery", card: instant(model.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeSorcery)}, spell), wantErr: true},
		{name: "unknown_type", card: model.Permanent(model.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeCreature) | 1<<14}), wantErr: true},
		{name: "values_of_an_instant", card: model.Permanent(instant(named, spell).Front()), wantErr: true},
		{name: "no_spell_ability", card: instant(named, model.Effect{}), wantErr: true},
		{name: "no_instructions", card: sorcery(named, model.Do(nil)), wantErr: true},
		{name: "no_target", card: sorcery(named, model.On(model.Targets[model.ObjectID]{}, onObjects)), wantErr: true},
		{name: "no_instructions_on_a_target", card: sorcery(named, model.On[model.ObjectID](model.TargetPermanent(model.ObjectFilter{}), nil)), wantErr: true},
		{name: "target_card_in_a_hand", card: sorcery(named, model.On(model.TargetCardIn(model.ZoneHand, model.ObjectFilter{}), onObjects)), wantErr: true},
		{name: "target_card_in_a_graveyard", card: sorcery(named, model.On(model.TargetCardIn(model.ZoneGraveyard, model.ObjectFilter{}), onObjects))},
		{name: "up_to_minus_one_target", card: sorcery(named, model.On(model.UpTo(-1, model.TargetOpponent()), onPlayers)), wantErr: true},
		{name: "up_to_no_target", card: sorcery(named, model.On(model.UpTo(0, model.TargetOpponent()), onPlayers))},
		{name: "x_targets", card: sorcery(named, model.On(model.Exactly(model.View.X, model.TargetOpponent()), onPlayers))},
		{
			name: "up_to_that_many_targets",
			card: creature(model.WheneverThat(model.DealCombatDamage(model.A(model.ObjectFilter{}), model.APlayer()), func(dealt model.List[model.CombatDamage]) model.Effect {
				damage, _ := dealt.First()
				return model.On(model.UpTo(damage.Amount, model.TargetOpponent()), onPlayers)
			})),
		},
		{name: "choose_one_to_x", card: sorcery(named, model.Choose(1, model.View.X, model.NewMode("Do nothing.", spell)))},
		{name: "choose_minus_one", card: sorcery(named, model.Choose(-1, model.View.X, model.NewMode("Do nothing.", spell))), wantErr: true},
		{name: "up_to_two_up_to_two", card: sorcery(named, model.On(model.UpTo(2, model.UpTo(2, model.TargetOpponent())), onPlayers)), wantErr: true},
		{name: "choose_one", card: sorcery(named, model.ChooseOne(model.NewMode("Do nothing.", spell), model.NewMode("Do nothing else.", spell)))},
		{name: "choose_three_of_two", card: sorcery(named, model.Choose(3, 3, model.NewMode("Do nothing.", spell), model.NewMode("Do nothing else.", spell))), wantErr: true},
		{name: "choose_two_to_one", card: sorcery(named, model.Choose(2, 1, model.NewMode("Do nothing.", spell))), wantErr: true},
		{name: "choose_none", card: sorcery(named, model.ChooseOne()), wantErr: true},
		{name: "mode_without_text", card: sorcery(named, model.ChooseOne(model.NewMode("", spell))), wantErr: true},
		{name: "zero_mode", card: sorcery(named, model.ChooseOne(model.Mode{})), wantErr: true},
		{name: "mode_of_modes", card: sorcery(named, model.ChooseOne(model.NewMode("Choose one.", model.ChooseOne(model.NewMode("Do nothing.", spell))))), wantErr: true},
		{name: "more_than_once_without_modes", card: sorcery(named, spell.MoreThanOnce()), wantErr: true},
		{name: "no_second_target", card: sorcery(named, model.OnTwo(model.TargetOpponent(), model.Targets[model.ObjectID]{}, func(model.Ctx, []model.PlayerID, []model.ObjectID) {})), wantErr: true},
		{name: "no_instructions_on_two_targets", card: sorcery(named, model.OnTwo[model.PlayerID, model.PlayerID](model.TargetOpponent(), model.TargetOpponent(), nil)), wantErr: true},
		{name: "reflexive", card: sorcery(named, reflexive(spell))},
		{name: "reflexive_without_effect", card: sorcery(named, reflexive(model.Effect{})), wantErr: true},
		{name: "reflexive_without_instructions", card: sorcery(named, model.Reflexive(func(func(model.Ctx)) model.Effect { return model.Do(nil) }, "when you do", spell)), wantErr: true},
		{name: "reflexive_of_nothing", card: sorcery(named, model.ReflexiveThat[int](nil, "when you do", func(int) model.Effect { return spell })), wantErr: true},
		{name: "reflexive_that_of_nothing", card: sorcery(named, model.ReflexiveThat(func(func(model.Ctx, int)) model.Effect { return spell }, "when you do", nil)), wantErr: true},
		{name: "reflexive_of_a_mode_without_effect", card: sorcery(named, model.ChooseOne(model.NewMode("Do nothing.", reflexive(model.Do(nil))))), wantErr: true},
		{name: "reflexive_of_a_reflexive_without_effect", card: sorcery(named, reflexive(reflexive(model.Do(nil)))), wantErr: true},
		{name: "zero_triggered_ability", card: creature(model.TriggeredAbility{}), wantErr: true},
		{name: "zero_trigger_condition", card: creature(model.Whenever(model.TriggerCondition[int]{}, model.Do(nothing))), wantErr: true},
		{
			name:    "one_or_more_controlled_in_the_filter", // the controller of "one or more" objects is a part of the event: ControlledBy
			card:    creature(model.Whenever(model.Dies(model.OneOrMore(model.ObjectFilter{Controller: model.AnOpponent()})), model.Do(nothing))),
			wantErr: true,
		},
		{name: "blocks_two_kinds_of_creature", card: creature(model.Whenever(model.Blocks(model.This(), model.This(), model.This()), model.Do(nothing))), wantErr: true},
		{name: "blocks_one_or_more_this", card: creature(model.Whenever(model.Blocks(model.This(), model.OneOrMore(model.ObjectFilter{This: true})), model.Do(nothing))), wantErr: true},
		{name: "blocks_or_becomes_blocked_by_two_kinds", card: creature(model.Whenever(model.BlocksOrBecomesBlocked(model.This(), model.This(), model.This()), model.Do(nothing))), wantErr: true},
		{name: "becomes_blocked_by_one_or_more_as_at_least", card: creature(model.Whenever(model.BecomesBlockedByAtLeast(model.This(), 1, model.ObjectFilter{}), model.Do(nothing))), wantErr: true},
		{name: "draws_no_card_of_the_turn", card: creature(model.Whenever(model.DrawsNthCard(model.You(), 0), model.Do(nothing))), wantErr: true},
		{name: "casts_no_spell_of_the_turn", card: creature(model.Whenever(model.CastNth(model.You(), 0, model.ObjectFilter{}), model.Do(nothing))), wantErr: true},
		{name: "draws_the_first_card_of_the_turn", card: creature(model.Whenever(model.DrawsNthCard(model.You(), 1), model.Do(nothing)))},
		{name: "puts_counters_of_no_kind", card: creature(model.Whenever(model.PutsCounters(model.You(), 0, model.This()), model.Do(nothing))), wantErr: true},
		{name: "once_each_turn_twice", card: creature(model.Whenever(model.GainsLife(model.You()), model.Do(nothing)).TriggersOnceEachTurn().TriggersOnceEachTurn()), wantErr: true},
		{name: "done_once_each_turn_state_trigger", card: creature(model.Whenever(model.State(func(model.View) bool { return true }), model.Do(nothing).MayOnceEachTurn(model.Purpose{}, always))), wantErr: true},
		{name: "done_once_each_turn", card: creature(model.Whenever(model.GainsLife(model.You()), model.Do(nothing).MayOnceEachTurn(model.Purpose{}, always)))},
		{name: "done_once_each_turn_twice", card: creature(model.Whenever(model.GainsLife(model.You()), model.Do(nothing).MayOnceEachTurn(model.Purpose{}, always).MayOnceEachTurn(model.Purpose{}, always))), wantErr: true},
		{name: "done_once_each_turn_without_what_it_takes", card: creature(model.Whenever(model.GainsLife(model.You()), model.Do(nothing).MayOnceEachTurn(model.Purpose{}, nil))), wantErr: true},
		{name: "done_once_each_turn_activated", card: model.Permanent(model.CopiableValues{Name: "Test Artifact", Types: model.NewTypeSet(model.CardTypeArtifact), Abilities: []model.Ability{model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: model.Do(nothing).MayOnceEachTurn(model.Purpose{}, always)}}}), wantErr: true},
		{name: "done_once_each_turn_fused", card: instant(model.CopiableValues{Name: "Test Spell"}, model.Fuse(model.Do(nothing).MayOnceEachTurn(model.Purpose{}, always), model.Do(nothing))), wantErr: true},
		{name: "done_once_each_turn_mode", card: creature(model.Whenever(model.GainsLife(model.You()), model.ChooseOne(model.NewMode("Nothing.", model.Do(nothing).MayOnceEachTurn(model.Purpose{}, always))))), wantErr: true},
		{name: "once_each_turn_state_trigger", card: creature(model.Whenever(model.State(func(model.View) bool { return true }), model.Do(nothing)).TriggersOnceEachTurn()), wantErr: true},
		{name: "not_chosen_this_turn", card: creature(model.Whenever(model.GainsLife(model.You()), model.ChooseOne(model.NewMode("Nothing.", model.Do(nothing))).NotChosenThisTurn()))},
		{name: "not_chosen_this_turn_without_modes", card: creature(model.Whenever(model.GainsLife(model.You()), model.Do(nothing).NotChosenThisTurn())), wantErr: true},
		{name: "not_chosen_this_turn_spell", card: sorcery(named, model.ChooseOne(model.NewMode("Do nothing.", spell)).NotChosenThisTurn()), wantErr: true},
		{name: "not_chosen_this_turn_more_than_once", card: creature(model.Whenever(model.GainsLife(model.You()), model.ChooseOne(model.NewMode("Nothing.", model.Do(nothing))).MoreThanOnce().NotChosenThisTurn())), wantErr: true},
		{name: "more_than_once_not_chosen_this_turn", card: creature(model.Whenever(model.GainsLife(model.You()), model.ChooseOne(model.NewMode("Nothing.", model.Do(nothing))).NotChosenThisTurn().MoreThanOnce())), wantErr: true},
		{name: "counts_resolutions", card: creature(model.Whenever(model.GainsLife(model.You()), model.Do(nothing).ThenCountingResolutions(nothingCounted)))},
		{name: "counts_resolutions_twice", card: creature(model.Whenever(model.GainsLife(model.You()), model.Do(nothing).ThenCountingResolutions(nothingCounted).ThenCountingResolutions(nothingCounted))), wantErr: true},
		{name: "counts_resolutions_without_instructions", card: creature(model.Whenever(model.GainsLife(model.You()), model.Do(nothing).ThenCountingResolutions(nil))), wantErr: true},
		{name: "counts_resolutions_spell", card: sorcery(named, model.Do(nothing).ThenCountingResolutions(nothingCounted)), wantErr: true},
		{name: "counts_resolutions_mode", card: creature(model.Whenever(model.GainsLife(model.You()), model.ChooseOne(model.NewMode("Nothing.", model.Do(nothing).ThenCountingResolutions(nothingCounted))))), wantErr: true},
		{name: "counts_resolutions_state_trigger", card: creature(model.Whenever(model.State(func(model.View) bool { return true }), model.Do(nothing).ThenCountingResolutions(nothingCounted))), wantErr: true},
		{name: "counts_resolutions_done_once", card: creature(model.Whenever(model.GainsLife(model.You()), model.Do(nothing).MayOnceEachTurn(model.Purpose{}, always).ThenCountingResolutions(nothingCounted))), wantErr: true},
		{name: "becomes_blocked_by_two_or_more", card: creature(model.Whenever(model.BecomesBlockedByAtLeast(model.This(), 2, model.ObjectFilter{}), model.Do(nothing)))},
		{name: "becomes_blocked_by_two_or_more_of_this", card: creature(model.Whenever(model.BecomesBlockedByAtLeast(model.This(), 2, model.ObjectFilter{This: true}), model.Do(nothing))), wantErr: true},
		{name: "attacking_of_no_condition", card: creature(model.Whenever(model.Attacking(model.AnOpponent(), model.TriggerCondition[model.List[model.BlockerDeclared]]{}), model.Do(nothing))), wantErr: true},
		{name: "attacks_and_isnt_blocked_one_or_more_this", card: creature(model.Whenever(model.AttacksAndIsntBlocked(model.OneOrMore(model.ObjectFilter{This: true})), model.Do(nothing))), wantErr: true},
		{name: "one_or_more_this", card: creature(model.Whenever(model.Dies(model.OneOrMore(model.ObjectFilter{This: true})), model.Do(nothing))), wantErr: true},
		{name: "this_and_another", card: creature(model.Whenever(model.Enters(model.A(model.ObjectFilter{This: true, Another: true})), model.Do(nothing))), wantErr: true},
		{name: "each_of_no_match", card: creature(model.Whenever(model.Each[model.StepBegan](nil), model.Do(nothing))), wantErr: true},
		{name: "each_that_of_no_match", card: creature(model.Whenever(model.EachThat[model.StepBegan, int](nil), model.Do(nothing))), wantErr: true},
		{name: "once_per_nothing", card: creature(model.Whenever(model.OncePer[model.StepBegan, int](nil), model.Do(nothing))), wantErr: true},
		{name: "in_groups_of_nothing", card: creature(model.Whenever(model.InGroups[model.StepBegan, int, int](nil), model.Do(nothing))), wantErr: true},
		{name: "no_effect", card: creature(model.Whenever(draw(), model.Do(nil))), wantErr: true},
		{name: "no_effect_that", card: creature(model.WheneverThat(draw(), nil)), wantErr: true},
		{name: "if_nothing", card: creature(model.Whenever(draw().If(nil), model.Do(nothing))), wantErr: true},
		{name: "if_twice", card: creature(model.Whenever(draw().If(holds).If(holds), model.Do(nothing))), wantErr: true},
		{name: "if_of_no_condition", card: creature(model.Whenever(model.TriggerCondition[model.StepBegan]{}.If(holds), model.Do(nothing))), wantErr: true},
		{name: "functions_nowhere", card: creature(model.Whenever(draw(), model.Do(nothing)).FunctioningIn()), wantErr: true},
		{name: "functions_in_no_zone", card: creature(model.Whenever(draw(), model.Do(nothing)).FunctioningIn(model.Zone(0))), wantErr: true},
		{name: "functions_in_zone_9", card: creature(model.Whenever(draw(), model.Do(nothing)).FunctioningIn(model.ZoneExile, model.Zone(9))), wantErr: true},
		{name: "triggers_from_zone_9", card: creature(model.Whenever(draw().TriggeringFrom(model.Zone(9)), model.Do(nothing))), wantErr: true},
		{
			name: "zones_stated_twice", wantErr: true,
			card: creature(model.Whenever(draw(), model.Do(nothing)).FunctioningIn(model.ZoneExile).FunctioningIn(model.ZoneGraveyard)),
		},
		{
			name: "triggered_ability_with_no_target_that", wantErr: true,
			card: creature(model.WheneverThat(draw(), func(model.StepBegan) model.Effect { return model.On(model.Targets[model.ObjectID]{}, onObjects) })),
		},
		{
			name: "negative_mana", wantErr: true,
			card: instant(model.CopiableValues{Name: "Test Spell", ManaCost: model.ManaCost{Generic: -1}}, spell),
		},
		{
			name: "negative_phyrexian_mana", wantErr: true,
			card: instant(model.CopiableValues{Name: "Test Spell", ManaCost: model.ManaCost{Phyrexian: model.Mana{model.ColorBlack: -1}}}, spell),
		},
		{
			name: "empty_subtype", wantErr: true,
			card: model.Permanent(model.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("")}),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if err := tc.card.Check(); (err != nil) != tc.wantErr {
				t.Errorf("Check() = %v, want error presence = %t", err, tc.wantErr)
			}
		})
	}
}

// TestCheckRejectsCastingRulesItCantApply checks that a card is rejected when a rule about casting it, or one its permanent has (601.3), lacks a part:
// an alternative cost without a name, which is the mana cost's, or without the cost itself (118.9); a rule without the spells it covers
// (model.AnySpell for every spell); a prohibition without its text, which says why a spell can't be cast; a card's own permission to cast it transformed
// anywhere but on the front face of a nonmodal double-faced card (712.8a, 712.8d).
func TestCheckRejectsCastingRulesItCantApply(t *testing.T) {
	t.Parallel()

	artifact := func(v model.CopiableValues) *model.OracleCard {
		v.Name, v.Types = "Test Artifact", model.NewTypeSet(model.CardTypeArtifact)
		return model.Permanent(v)
	}
	permits := func(p model.CastPermission) []model.Ability {
		return castRules(model.CastRules{Permissions: []model.CastPermission{p}})
	}
	disturb := model.CastRules{Permissions: []model.CastPermission{model.Disturb(model.Cost{})}} // 702.146a, 712.8d: of the front face of a nonmodal double-faced card
	ownRules := func(ps ...model.CastPermission) model.CopiableValues {
		return model.CopiableValues{Own: model.CastRules{Permissions: ps}}
	}
	citadel := model.CostFromAnotherEffect(func(spell model.Object) model.Cost { return model.Cost{Life: spell.ManaValue()} })
	withoutPaying := model.CastPermission{From: model.ZoneHand, Spells: model.AnySpell, Instead: model.WithoutPayingManaCost()}
	sacrificeOne := model.Cost{SacrificeN: model.NamedCost{N: 1, Filter: &model.ObjectFilter{}}}
	anotherEffects := model.CastPermission{From: model.ZoneHand, Spells: model.AnySpell, Instead: citadel}
	tests := []struct {
		name    string
		card    *model.OracleCard
		wantErr bool
	}{
		{
			name: "permission_applying_a_conditional_cost", wantErr: true, // nothing reads the condition of a permission's cost
			card: artifact(model.CopiableValues{Abilities: permits(model.CastPermission{
				From: model.ZoneHand, Spells: model.AnySpell, Instead: model.WithoutPayingManaCost().If(func(model.View) bool { return true }),
			})}),
		},
		{name: "alternative_cost", card: artifact(model.CopiableValues{AlternativeCosts: []model.AlternativeCost{model.Bestow(model.Cost{})}})},
		{name: "alternative_cost_that_is_none", card: artifact(model.CopiableValues{AlternativeCosts: []model.AlternativeCost{{}}}), wantErr: true},
		{
			name: "permission_of_no_spells", wantErr: true,
			card: artifact(model.CopiableValues{Abilities: permits(model.CastPermission{From: model.ZoneLibrary})}),
		},
		{
			name: "permission_of_any_spell",
			card: artifact(model.CopiableValues{Abilities: permits(model.CastPermission{From: model.ZoneLibrary, Spells: model.AnySpell, ManaValue: model.Always(model.AtMost(2))})}),
		},
		{
			name: "own_permission_of_no_spells", wantErr: true,
			card: artifact(model.CopiableValues{Own: model.CastRules{Permissions: []model.CastPermission{{From: model.ZoneGraveyard}}}}),
		},
		{
			name: "prohibition", card: artifact(model.CopiableValues{Abilities: castRules(model.CastRules{Prohibitions: []model.CastProhibition{
				{Spells: model.AnySpell, ManaValue: model.Always(model.Even()), Text: "Spells with even mana values can't be cast."},
			}})}),
		},
		{
			name: "prohibition_without_text", wantErr: true,
			card: artifact(model.CopiableValues{Abilities: castRules(model.CastRules{Prohibitions: []model.CastProhibition{{Spells: model.AnySpell}}})}),
		},
		{
			name: "prohibition_of_no_spells", wantErr: true,
			card: artifact(model.CopiableValues{Abilities: castRules(model.CastRules{Prohibitions: []model.CastProhibition{{Text: "Spells can't be cast."}}})}),
		},
		{name: "as_though_flash", card: artifact(model.CopiableValues{Abilities: castRules(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: model.AnySpell}}})})},
		{name: "as_though_flash_of_no_spells", card: artifact(model.CopiableValues{Abilities: castRules(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: nil}}})}), wantErr: true},
		{name: "warp", card: artifact(model.CopiableValues{Own: model.CastRules{Permissions: []model.CastPermission{model.Warp(model.Cost{})}}})},
		{name: "disturb_on_a_single_faced_card", card: artifact(model.CopiableValues{Own: disturb}), wantErr: true},
		{name: "disturb_on_the_front_face", card: model.NonmodalDoubleFaced(artifact(model.CopiableValues{Own: disturb}), artifact(model.CopiableValues{}))},
		{name: "disturb_on_the_back_face", card: model.NonmodalDoubleFaced(artifact(model.CopiableValues{}), artifact(model.CopiableValues{Own: disturb})), wantErr: true},
		{name: "disturb_on_a_modal_double_faced_card", card: model.ModalDoubleFaced(artifact(model.CopiableValues{Own: disturb}), artifact(model.CopiableValues{})), wantErr: true},
		{
			name: "without_paying_its_mana_cost",
			card: artifact(model.CopiableValues{Abilities: permits(model.CastPermission{From: model.ZoneHand, Spells: model.AnySpell, Instead: model.WithoutPayingManaCost()})}),
		},
		// Each of these cards has one defect, and its face has the cost its Using names, so the face check accepts it (118.9).
		{
			name: "using_no_keyword", wantErr: true, // 702.185a, 702.146b: "using its [keyword] ability"
			card: artifact(ownRules(withoutPaying, model.CastUsing(model.ZoneGraveyard, model.AlternativeCostKindWithoutPayingManaCost))),
		},
		{
			name: "using_another_effects_cost", wantErr: true,
			card: artifact(ownRules(anotherEffects, model.CastUsing(model.ZoneGraveyard, model.AlternativeCostKindFromAnotherEffect))),
		},
		{
			name: "using_disturb", wantErr: true, // engine limit: disturb's ability also casts the card transformed (702.146a, 712.8d)
			card: model.NonmodalDoubleFaced(artifact(ownRules(model.Disturb(model.Cost{}), model.CastUsing(model.ZoneExile, model.AlternativeCostKindDisturb))), artifact(model.CopiableValues{})),
		},
		{
			name: "using_flashback", wantErr: true, // engine limit: flashback's ability also asks that the spell is an instant or sorcery (702.34a)
			card: artifact(ownRules(model.Flashback(model.Cost{}), model.CastUsing(model.ZoneGraveyard, model.AlternativeCostKindFlashback))),
		},
		{
			name: "transformed_using", wantErr: true, // engine limit: 712.8a, 712.8d
			card: model.NonmodalDoubleFaced(artifact(ownRules(model.Warp(model.Cost{}), model.CastPermission{
				From: model.ZoneGraveyard, Spells: model.AnySpell, Using: model.AlternativeCostKindWarp, Transformed: true,
			})), artifact(model.CopiableValues{})),
		},
		{
			name: "instead_bestow", wantErr: true, // 702.103b: only a card's own cost makes the spell become an Aura
			card: artifact(ownRules(model.CastPermission{From: model.ZoneHand, Spells: model.AnySpell, Instead: model.Bestow(model.Cost{})})),
		},
		{
			name: "another_effects_cost_that_is_nil", wantErr: true, // 118.9: it applies a cost, and a nil one would cast for nothing
			card: artifact(model.CopiableValues{Abilities: permits(model.CastPermission{From: model.ZoneLibrary, Spells: model.AnySpell, Instead: model.CostFromAnotherEffect(nil)})}),
		},
		{
			name: "another_effects_cost_among_own", wantErr: true,
			card: artifact(model.CopiableValues{AlternativeCosts: []model.AlternativeCost{citadel}}),
		},
		{
			// Engine limit: a way names its cost by kind, which castState reads for what the spell becomes among a face's costs, and "using its warp ability" names one of the two.
			name: "two_warps", wantErr: true,
			card: artifact(ownRules(model.Warp(model.Cost{}), model.Warp(model.Cost{Life: 1}))),
		},
		{
			// A permission's cost is a spell's (118.9, 601.2f): none acts on the permanent whose ability it would be.
			name: "warp_that_taps_its_permanent", wantErr: true,
			card: artifact(ownRules(model.Warp(model.Cost{Tap: true}))),
		},
		{
			name: "static_permission_of_a_cost_that_taps_its_permanent", wantErr: true,
			card: artifact(model.CopiableValues{Abilities: permits(model.CastPermission{From: model.ZoneGraveyard, Spells: model.AnySpell, Instead: model.Warp(model.Cost{Tap: true}).Instead})}),
		},
		{
			name: "warp_that_sacrifices_with_an_additional_sacrifice", wantErr: true, // 601.2b: what is named is one list
			card: artifact(model.CopiableValues{AdditionalCost: sacrificeOne, Own: model.CastRules{Permissions: []model.CastPermission{model.Warp(sacrificeOne)}}}),
		},
		{
			name: "warp_that_sacrifices_with_an_additional_cost_of_life",
			card: artifact(model.CopiableValues{AdditionalCost: model.Cost{Life: 1}, Own: model.CastRules{Permissions: []model.CastPermission{model.Warp(sacrificeOne)}}}),
		},
		{
			name: "warp_that_sacrifices_with_a_choice_of_additional_cost_that_discards", wantErr: true,
			card: artifact(model.CopiableValues{AdditionalCostChoice: []model.Cost{{Life: 1}, {Discard: model.NamedCost{N: 1, Filter: &model.ObjectFilter{}}}}, Own: model.CastRules{Permissions: []model.CastPermission{model.Warp(sacrificeOne)}}}),
		},
		{
			name: "rather_than_paying_its_mana_cost_that_taps_its_permanent", wantErr: true,
			card: artifact(model.CopiableValues{AlternativeCosts: []model.AlternativeCost{model.RatherThanPayingManaCost(model.Cost{Tap: true})}}),
		},
		{
			name: "rather_than_paying_its_mana_cost_with_an_additional_sacrifice", wantErr: true,
			card: artifact(model.CopiableValues{AdditionalCost: sacrificeOne, AlternativeCosts: []model.AlternativeCost{model.RatherThanPayingManaCost(sacrificeOne)}}),
		},
		{
			name: "warp_and_bestow",
			card: artifact(model.CopiableValues{AlternativeCosts: []model.AlternativeCost{model.Bestow(model.Cost{})}, Own: model.CastRules{Permissions: []model.CastPermission{model.Warp(model.Cost{})}}}),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if err := tc.card.Check(); (err != nil) != tc.wantErr {
				t.Errorf("Check() = %v, want error presence = %t", err, tc.wantErr)
			}
		})
	}
}

// guarded returns the filter of the castings both filters cover: a clause that reads X behind one that holds of some spells only.
func guarded(guard, f model.CastFilter) model.CastFilter {
	return func(v model.View, c model.Casting) bool { return guard(v, c) && f(v, c) }
}

func atLeast4(_ model.View, c model.Casting) bool { return c.Spell.ManaValue() >= 4 }

func isSorcery(_ model.View, c model.Casting) bool { return c.Spell.Types.Has(model.CardTypeSorcery) }

func isEnchantment(_ model.View, c model.Casting) bool {
	return c.Spell.Types.Has(model.CardTypeEnchantment)
}

func isLegendary(_ model.View, c model.Casting) bool {
	return c.Spell.Supertypes&model.NewSupertypeSet(model.SupertypeLegendary) != 0
}

func isAdventure(_ model.View, c model.Casting) bool { return c.Spell.Subtypes.Has("Adventure") }

// inForm returns the filter of the spells cast in the form (601.3e).
func inForm(f model.Form) model.CastFilter {
	return func(_ model.View, c model.Casting) bool { return c.Spell.Form == f }
}

func isGreen(_ model.View, c model.Casting) bool {
	return c.Spell.ManaCost.Symbols[model.ColorGreen] > 0
}

func hasGreen(_ model.View, c model.Casting) bool { return c.Spell.Colors.Has(model.ColorGreen) }

func isAura(_ model.View, c model.Casting) bool {
	return c.Spell.Types.Has(model.CardTypeEnchantment) && c.Spell.Subtypes.Has(model.SubtypeAura)
}

func using(cost model.AlternativeCostKind) model.CastFilter {
	return func(_ model.View, c model.Casting) bool { return c.AlternativeCost == cost }
}

// TestRule118_9_APermissionUsingACostItsFaceDoesntHaveIsRejected checks 118.9, 712.8c: a card's own permission to cast it "using" an alternative cost needs the face
// it is of to have that cost: only that face's costs count, never another face's.
func TestRule118_9_APermissionUsingACostItsFaceDoesntHaveIsRejected(t *testing.T) {
	t.Parallel()

	creature := func(name string, own ...model.CastPermission) *model.OracleCard {
		return model.Permanent(model.CopiableValues{Name: name, Types: model.NewTypeSet(model.CardTypeCreature), Own: model.CastRules{Permissions: own}})
	}
	warp := model.Warp(model.Cost{})
	tests := []struct {
		name    string
		card    *model.OracleCard
		wantErr bool
	}{
		{name: "own", card: model.Permanent(cardNamed(t, "Timeline Culler"))},
		// A misspelled cost is a compile error: the only way to name one the face lacks is to name another kind.
		{name: "a_cost_the_face_lacks", card: creature("Test Culler", warp, model.CastUsing(model.ZoneGraveyard, model.AlternativeCostKindBestow)), wantErr: true},
		{name: "other_face", card: model.ModalDoubleFaced(creature("Test Front", warp), creature("Test Back", model.CastUsing(model.ZoneGraveyard, model.AlternativeCostKindWarp))), wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if err := tc.card.Check(); (err != nil) != tc.wantErr {
				t.Errorf("Check() = %v, want error presence = %t", err, tc.wantErr)
			}
		})
	}
}

// TestRule702_187b_NoPermissionUsesTheMayhemCost checks 702.187b: mayhem asks more of the casting than its cost, so no permission uses the cost alone.
func TestRule702_187b_NoPermissionUsesTheMayhemCost(t *testing.T) {
	t.Parallel()

	card := model.Permanent(model.CopiableValues{
		Name: "Test Artifact", Types: model.NewTypeSet(model.CardTypeArtifact),
		Own: model.CastRules{Permissions: []model.CastPermission{model.Mayhem(model.Cost{}), model.CastUsing(model.ZoneExile, model.AlternativeCostKindMayhem)}},
	})

	if err := card.Check(); err == nil {
		t.Error("Check() = nil, want an error")
	}
}

// TestCheckReportsTheErrorsOfTheCardsCombined checks (issue 356) that a card built from two others is rejected if either was built badly.
func TestCheckReportsTheErrorsOfTheCardsCombined(t *testing.T) {
	t.Parallel()

	// The parts are those of real cards.
	giant := model.Permanent(cardNamed(t, "Bonecrusher Giant"))
	stomp := model.Instant(oracleCardNamed(t, "Bonecrusher Giant").Forms()[0].Values)
	halves := oracleCardNamed(t, "Far // Away").Forms()
	far, away := model.Instant(halves[0].Values), model.Instant(halves[1].Values)
	// badlyBuilt returns card given an Adventure without the subtype, which Adventurer refuses: it keeps card's characteristics and carries the error.
	badlyBuilt := func(card *model.OracleCard) *model.OracleCard { return model.Adventurer(card, far) }
	tests := []struct {
		name    string
		card    *model.OracleCard
		wantErr bool
	}{
		{name: "adventurer", card: model.Adventurer(giant, stomp)},
		{name: "adventurer_card", card: model.Adventurer(badlyBuilt(giant), stomp), wantErr: true},
		{name: "adventurer_adventure", card: model.Adventurer(giant, badlyBuilt(stomp)), wantErr: true},
		{name: "split", card: model.Split(far, away, false)},
		{name: "split_left", card: model.Split(badlyBuilt(far), away, false), wantErr: true},
		{name: "split_right", card: model.Split(far, badlyBuilt(away), false), wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if err := tc.card.Check(); (err != nil) != tc.wantErr {
				t.Errorf("Check() = %v, want error presence = %t", err, tc.wantErr)
			}
		})
	}
}

// TestRule601_3a_OnlyThePermissionFilterIsBlindToX checks 601.3a, 601.2f: the same filter, which reads the mana value with X chosen, is rejected as the filter
// of a permission to cast, which applies before X is chosen, and accepted as the filter of a cost effect, which applies after.
func TestRule601_3a_OnlyThePermissionFilterIsBlindToX(t *testing.T) {
	t.Parallel()

	atLeast5 := func(_ model.View, c model.Casting) bool { return c.Spell.ManaValue() >= 5 }
	artifact := func(v model.CopiableValues) *model.OracleCard {
		v.Name, v.Types = "Test Artifact", model.NewTypeSet(model.CardTypeArtifact)
		return model.Permanent(v)
	}
	permission := artifact(model.CopiableValues{Abilities: castRules(model.CastRules{Permissions: []model.CastPermission{{From: model.ZoneGraveyard, Spells: atLeast5}}})})
	if err := permission.Check(); err == nil {
		t.Error("Check() of a permission whose filter reads X = nil, want an error")
	}
	cost := artifact(model.CopiableValues{Abilities: rulesMod(model.SpellCostEffect{Spells: atLeast5, Generic: -1})})
	if err := cost.Check(); err != nil {
		t.Errorf("Check() of a cost effect whose filter reads X = %v, want none", err)
	}
}

// TestCheckRejectsCastingRulesThatReadX checks that a card is rejected when a filter of a rule about casting, or the mana values it names, reads X:
// it is applied before X is chosen, and says the mana values it covers for the engine to solve for X instead (601.3a, 601.2f).
// A filter may read whether the spell has X in its mana cost. It is rejected too when the clause that reads X holds only of some spells,
// for some alternative costs, or against what the game holds.
func TestCheckRejectsCastingRulesThatReadX(t *testing.T) {
	t.Parallel()

	artifact := func(v model.CopiableValues) *model.OracleCard {
		v.Name, v.Types = "Test Artifact", model.NewTypeSet(model.CardTypeArtifact)
		return model.Permanent(v)
	}
	cast := func(rs model.CastRules) *model.OracleCard {
		return artifact(model.CopiableValues{Abilities: castRules(rs)})
	}
	readsX := func(_ model.View, c model.Casting) bool { return c.Spell.ManaValue() <= 2 }
	hasX := func(_ model.View, c model.Casting) bool { return c.Spell.ManaCost.X > 0 }
	tests := []struct {
		name    string
		card    *model.OracleCard
		wantErr bool
	}{
		{name: "permission_of_spells_with_x", card: cast(model.CastRules{Permissions: []model.CastPermission{{From: model.ZoneGraveyard, Spells: hasX}}})},
		{name: "permission", card: cast(model.CastRules{Permissions: []model.CastPermission{{From: model.ZoneGraveyard, Spells: readsX}}}), wantErr: true},
		{
			name: "permission_mana_values", wantErr: true,
			card: cast(model.CastRules{Permissions: []model.CastPermission{{
				From: model.ZoneGraveyard, Spells: model.AnySpell,
				ManaValue: func(_ model.View, c model.Casting) model.Numbers { return model.AtMost(2 - c.Spell.X) },
			}}}),
		},
		{
			name: "own_permission", wantErr: true,
			card: artifact(model.CopiableValues{Own: model.CastRules{Permissions: []model.CastPermission{{From: model.ZoneGraveyard, Spells: readsX}}}}),
		},
		{
			name: "opponents_prohibition", wantErr: true,
			card: cast(model.CastRules{Prohibitions: []model.CastProhibition{{
				Spells: func(v model.View, c model.Casting) bool {
					return model.AnOpponent().Matches(v, c.Player) && c.Spell.X%2 == 0
				},
				Text: "Your opponents can't cast spells with even values of X.",
			}}}),
		},
		{
			name: "prohibition_mana_values", wantErr: true,
			card: cast(model.CastRules{Prohibitions: []model.CastProhibition{{
				Spells: model.AnySpell, Text: "Spells with mana value X or greater can't be cast.",
				ManaValue: func(_ model.View, c model.Casting) model.Numbers { return model.AtLeast(c.Spell.X) },
			}}}),
		},
		{name: "as_though_flash", card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: readsX}}}), wantErr: true},
		{name: "cost_effect", card: artifact(model.CopiableValues{Abilities: rulesMod(model.SpellCostEffect{Spells: readsX, Generic: 1})})}, // 601.2f: X is chosen
		{
			name: "total_cost_effect",
			card: artifact(model.CopiableValues{Abilities: rulesMod(model.TotalCostEffect{Spells: readsX, Minimum: 3})}),
		},
		{name: "targets", card: cast(model.CastRules{Prohibitions: []model.CastProhibition{{
			Spells: func(_ model.View, c model.Casting) bool { return len(c.Targets) > 0 && len(c.Modes) > 0 },
			Text:   "Spells that target can't be cast.",
		}}})},
		{name: "warped_sorceries", card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(isSorcery, using(model.AlternativeCostKindWarp))}}})},
		{name: "of_sorceries", card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(isSorcery, atLeast4)}}}), wantErr: true},
		{name: "of_enchantments", card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(isEnchantment, atLeast4)}}}), wantErr: true},
		{name: "of_legendary_spells", card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(isLegendary, atLeast4)}}}), wantErr: true},
		{name: "of_adventure_spells", card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(inForm(model.FormAdventure), atLeast4)}}}), wantErr: true},
		{name: "of_left_halves", card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(inForm(model.FormLeftHalf), atLeast4)}}}), wantErr: true},
		{name: "of_right_halves", card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(inForm(model.FormRightHalf), atLeast4)}}}), wantErr: true},
		{name: "of_fused_split_spells", card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(inForm(model.FormFused), atLeast4)}}}), wantErr: true},
		{name: "of_prototyped_spells", card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(inForm(model.FormPrototyped), atLeast4)}}}), wantErr: true},
		{name: "of_back_faces", card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(inForm(model.FormBackFace), atLeast4)}}}), wantErr: true},
		{name: "of_adventures", card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(isAdventure, atLeast4)}}}), wantErr: true},
		{name: "of_green_spells", card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(isGreen, atLeast4)}}}), wantErr: true},
		{name: "of_spells_of_a_color", card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(hasGreen, atLeast4)}}}), wantErr: true},
		{
			name: "of_bestowed_auras", wantErr: true,
			card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(guarded(using(model.AlternativeCostKindBestow), isAura), atLeast4)}}}),
		},
		{
			name: "of_disturbed_back_faces", wantErr: true, // 702.146a: a disturbed spell is a back face
			card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(guarded(using(model.AlternativeCostKindDisturb), inForm(model.FormBackFace)), atLeast4)}}}),
		},
		{name: "using_warp", card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(using(model.AlternativeCostKindWarp), atLeast4)}}}), wantErr: true},
		{
			name: "without_paying", wantErr: true,
			card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(using(model.AlternativeCostKindWithoutPayingManaCost), atLeast4)}}}),
		},
		{
			name: "using_its_own_alternative_cost", wantErr: true,
			card: artifact(model.CopiableValues{
				AlternativeCosts: []model.AlternativeCost{model.Bestow(model.Cost{})},
				Own:              model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(using(model.AlternativeCostKindBestow), atLeast4)}}},
			}),
		},
		{
			name: "using_the_cost_a_permission_gives", wantErr: true,
			card: cast(model.CastRules{
				Permissions:   []model.CastPermission{{From: model.ZoneGraveyard, Spells: model.AnySpell, Instead: model.CostFromAnotherEffect(func(model.Object) model.Cost { return model.Cost{} })}},
				AsThoughFlash: []model.AsThoughFlash{{Spells: guarded(using(model.AlternativeCostKindFromAnotherEffect), atLeast4)}},
			}),
		},
		{
			name: "against_the_lands_you_control", wantErr: true,
			card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: func(v model.View, c model.Casting) bool {
				return c.Spell.ManaValue() <= len(v.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand), Controller: model.You()}))
			}}}}),
		},
		{
			name: "against_the_cards_in_hand", wantErr: true,
			card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: func(v model.View, c model.Casting) bool {
				return c.Spell.ManaValue() <= len(v.Hand(v.You(), model.ObjectFilter{}))
			}}}}),
		},
		{
			name: "against_the_spells_cast", wantErr: true,
			card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: func(v model.View, c model.Casting) bool {
				return c.Spell.ManaValue() <= v.SpellsCast(model.ObjectFilter{})
			}}}}),
		},
		{
			name: "against_what_entered_this_turn", wantErr: true,
			card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: func(v model.View, c model.Casting) bool {
				return v.EnteredThisTurn(1) && c.Spell.ManaValue() <= 2
			}}}}),
		},
		{
			name: "against_what_left_this_turn", wantErr: true,
			card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: func(v model.View, c model.Casting) bool {
				return c.Spell.ManaValue() <= v.PermanentsLeft(model.ObjectFilter{})
			}}}}),
		},
		{
			name: "against_what_is_goaded", wantErr: true,
			card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: func(v model.View, c model.Casting) bool {
				return v.Goaded(1) && c.Spell.ManaValue() <= 2
			}}}}),
		},
		{
			name: "against_whose_turn_it_is", wantErr: true,
			card: cast(model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: func(v model.View, c model.Casting) bool {
				return v.ActivePlayer() == v.You() && c.Spell.ManaValue() <= 2
			}}}}),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if err := tc.card.Check(); (err != nil) != tc.wantErr {
				t.Errorf("Check() = %v, want error presence = %t", err, tc.wantErr)
			}
		})
	}
}

// TestRule614_15_CheckRejectsASelfReplacementAsAnAbility checks 614.1, 614.15: a card's replacement effect needs its text, what it applies to and what it does,
// and can't be a self-replacement effect, which is a resolving spell's or ability's own and no ability's continuous effect.
func TestRule614_15_CheckRejectsASelfReplacementAsAnAbility(t *testing.T) {
	t.Parallel()

	ordinary := model.Replacement[model.ProposedZoneChange]{
		Text:    "If a card would be put into a graveyard, exile it instead.",
		Applies: func(_ model.View, m model.ProposedZoneChange) bool { return m.To == model.ZoneGraveyard },
		Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
			m.To = model.ZoneExile
			return m
		},
	}
	self := ordinary
	self.Kind = model.ReplacementKindSelf
	untold := ordinary
	untold.Text = ""
	tests := []struct {
		name    string
		r       model.Replacement[model.ProposedZoneChange]
		wantErr bool
	}{
		{name: "ordinary", r: ordinary},
		{name: "self_replacement", r: self, wantErr: true},
		{name: "no_text", r: untold, wantErr: true},
		{name: "no_functions", r: model.Replacement[model.ProposedZoneChange]{Text: "Test text."}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			for _, card := range []*model.OracleCard{
				model.Permanent(model.CopiableValues{Name: "Test Own", Types: model.NewTypeSet(model.CardTypeCreature), Abilities: []model.Ability{replacing(watchingItself(tt.r))}}),
				model.Permanent(model.CopiableValues{Name: "Test Static", Types: model.NewTypeSet(model.CardTypeEnchantment), Abilities: []model.Ability{replacing(tt.r)}}),
			} {
				if err := card.Check(); (err != nil) != tt.wantErr {
					t.Errorf("Check(%s) = %v, want error %t", card.Front().Name, err, tt.wantErr)
				}
			}
		})
	}
}

// TestRule614_1_CheckRejectsAnEventReplacementWithoutItsParts checks 614.1, 616.1b-d, 615.1: a replacement effect of counters put, of proliferating or of damage needs its text,
// what it applies to and what it does; it can't be of the kinds of 616.1b-d, which modify how an object enters the battlefield, only damage's can be a prevention effect,
// and one of an event that affects a player only can't watch its own object's events.
func TestRule614_1_CheckRejectsAnEventReplacementWithoutItsParts(t *testing.T) {
	t.Parallel()

	counters := model.Replacement[model.ProposedCounters]{
		Text:    "Test text.",
		Applies: func(model.View, model.ProposedCounters) bool { return true },
		Modify:  func(_ model.Replacing, e model.ProposedCounters) model.ProposedCounters { return e },
	}
	proliferate := model.Replacement[model.ProposedProliferate]{
		Text:    "Test text.",
		Applies: func(model.View, model.ProposedProliferate) bool { return true },
		Modify:  func(_ model.Replacing, e model.ProposedProliferate) model.ProposedProliferate { return e },
	}
	noText, noApplies, noModify := counters, counters, counters
	noText.Text, noApplies.Applies, noModify.Modify = "", nil, nil
	noTextP, noAppliesP, noModifyP := proliferate, proliferate, proliferate
	noTextP.Text, noAppliesP.Applies, noModifyP.Modify = "", nil, nil
	control, copying, backFaceUp, ownCounters := counters, counters, proliferate, counters
	control.Kind, copying.Kind, backFaceUp.Kind, ownCounters.This = model.ReplacementKindControl, model.ReplacementKindCopy, model.ReplacementKindBackFaceUp, true
	ownProliferate := proliferate
	ownProliferate.This = true
	skip := model.SkipStep("Test text.", model.APlayer(), model.StepDraw)
	ownSkip := skip
	ownSkip.This = true
	ownLifeGain := model.Replacement[model.ProposedLifeGain]{
		Text:    "Test text.",
		Applies: func(model.View, model.ProposedLifeGain) bool { return true },
		Modify:  func(_ model.Replacing, e model.ProposedLifeGain) model.ProposedLifeGain { return e },
		This:    true,
	}
	ownLifeLoss := model.Replacement[model.ProposedLifeLoss]{
		Text:    "Test text.",
		Applies: func(model.View, model.ProposedLifeLoss) bool { return true },
		Modify:  func(_ model.Replacing, e model.ProposedLifeLoss) model.ProposedLifeLoss { return e },
		This:    true,
	}
	ownDraw := model.Replacement[model.ProposedDraw]{
		Text:    "Test text.",
		Applies: func(model.View, model.ProposedDraw) bool { return true },
		Modify:  func(_ model.Replacing, e model.ProposedDraw) model.ProposedDraw { return e },
		This:    true,
	}
	damage := model.Replacement[model.ProposedDamage]{
		Text:    "Test text.",
		Applies: func(model.View, model.ProposedDamage) bool { return true },
		Modify:  func(_ model.Replacing, e model.ProposedDamage) model.ProposedDamage { return e },
	}
	preventing, preventingCounters, damageControl := damage, counters, damage
	preventing.Kind, preventingCounters.Kind, damageControl.Kind = model.ReplacementKindPrevention, model.ReplacementKindPrevention, model.ReplacementKindControl
	tests := []struct {
		name    string
		ability model.Ability
		wantErr bool
	}{
		{name: "counters", ability: replacing(counters)},
		{name: "proliferate", ability: replacing(proliferate)},
		{name: "counters_no_text", ability: replacing(noText), wantErr: true},
		{name: "counters_no_applies", ability: replacing(noApplies), wantErr: true},
		{name: "counters_no_modify", ability: replacing(noModify), wantErr: true},
		{name: "proliferate_no_text", ability: replacing(noTextP), wantErr: true},
		{name: "proliferate_no_applies", ability: replacing(noAppliesP), wantErr: true},
		{name: "proliferate_no_modify", ability: replacing(noModifyP), wantErr: true},
		{name: "counters_of_its_own_permanent", ability: replacing(ownCounters)},
		{name: "counters_changing_control", ability: replacing(control), wantErr: true},
		{name: "counters_as_a_copy", ability: replacing(copying), wantErr: true},
		{name: "proliferate_back_face_up", ability: replacing(backFaceUp), wantErr: true},
		{name: "proliferate_of_its_own_object", ability: replacing(ownProliferate), wantErr: true},
		{name: "skipped_step", ability: replacing(skip)},
		{name: "skipped_step_of_its_own_object", ability: replacing(ownSkip), wantErr: true},
		{name: "life_gain_of_its_own_object", ability: replacing(ownLifeGain), wantErr: true},
		{name: "life_loss_of_its_own_object", ability: replacing(ownLifeLoss), wantErr: true},
		{name: "draw_of_its_own_object", ability: replacing(ownDraw), wantErr: true},
		{name: "damage", ability: replacing(damage)},
		{name: "damage_prevented", ability: replacing(preventing)},
		{name: "counters_prevented", ability: replacing(preventingCounters), wantErr: true},
		{name: "damage_changing_control", ability: replacing(damageControl), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			card := model.Permanent(model.CopiableValues{Name: "Test Static", Types: model.NewTypeSet(model.CardTypeEnchantment), Abilities: []model.Ability{tt.ability}})
			if err := card.Check(); (err != nil) != tt.wantErr {
				t.Errorf("Check() = %v, want error %t", err, tt.wantErr)
			}
		})
	}
}

// TestCheckRejectsAnAdditionalCostOnlyAnActivatedAbilityCanHave checks 118.8 that a spell's additional cost that discards, taps, sacrifices or removes counters from the card or permanent
// whose ability it would be is rejected, as a spell is none, that one with a part the engine has no spell pay is too, and that one that pays life, X life included, isn't.
func TestCheckRejectsAnAdditionalCostOnlyAnActivatedAbilityCanHave(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		cost    model.Cost
		wantErr bool
	}{
		{name: "pays_2_life", cost: model.Cost{Life: 2}},
		{name: "pays_x_life", cost: model.Cost{XLife: 1}},
		{name: "taps_itself", cost: model.Cost{Tap: true}, wantErr: true},
		{name: "discards_itself", cost: model.Cost{DiscardSelf: true}, wantErr: true},
		{name: "exiles_itself_from_a_graveyard", cost: model.Cost{ExileFromGraveyard: true}, wantErr: true},
		{name: "sacrifices_itself", cost: model.Cost{SacrificeSelf: true}, wantErr: true},
		{name: "removes_its_counters", cost: model.Cost{RemoveCounters: model.CounterCost{Kind: model.CounterKindMinusOneMinusOne, N: 1}}, wantErr: true},
		{name: "removes_counters_from_among_permanents", cost: model.Cost{RemoveCountersAmong: model.CountersAmongCost{N: 1, Filter: &model.ObjectFilter{}}}, wantErr: true},
		{name: "taps_an_untapped_permanent", cost: model.Cost{TapUntapped: model.NamedCost{N: 1, Filter: &model.ObjectFilter{}}}},
		{name: "taps_permanents_for_their_power", cost: model.Cost{TapPower: model.PowerCost{Least: 1, Filter: &model.ObjectFilter{}}}, wantErr: true},
		{name: "pays_life_for_the_colors_of_the_commanders", cost: model.Cost{LifePerCommanderColor: true}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			card := instant(model.CopiableValues{Name: "Test Spell", AdditionalCost: tc.cost}, model.Do(nothing))

			if err := card.Check(); (err != nil) != tc.wantErr {
				t.Errorf("Check() = %v, want error presence = %t", err, tc.wantErr)
			}
		})
	}
}

// TestCheckRejectsAChoiceOfAdditionalCostThatIsNone checks 601.2b, 118.8 that a choice of additional cost is between two costs at least, each one a spell can have, and stands alone.
func TestCheckRejectsAChoiceOfAdditionalCostThatIsNone(t *testing.T) {
	t.Parallel()

	life, twoLife := model.Cost{Life: 3}, model.Cost{Life: 2}
	tests := []struct {
		name    string
		values  model.CopiableValues
		wantErr bool
	}{
		{name: "two_costs", values: model.CopiableValues{AdditionalCostChoice: []model.Cost{life, twoLife}}},
		{name: "one_cost", values: model.CopiableValues{AdditionalCostChoice: []model.Cost{life}}, wantErr: true},
		{name: "besides_another_additional_cost", values: model.CopiableValues{AdditionalCost: life, AdditionalCostChoice: []model.Cost{life, twoLife}}, wantErr: true},
		{name: "one_only_an_ability_can_have", values: model.CopiableValues{AdditionalCostChoice: []model.Cost{life, {Tap: true}}}, wantErr: true},
		{name: "one_that_does_not_say_what", values: model.CopiableValues{AdditionalCostChoice: []model.Cost{life, {Discard: model.NamedCost{N: 1}}}}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			values := tc.values
			values.Name = "Test Spell"

			if err := instant(values, model.Do(nothing)).Check(); (err != nil) != tc.wantErr {
				t.Errorf("Check() = %v, want error presence = %t", err, tc.wantErr)
			}
		})
	}
}

// TestCheckRejectsAnAdditionalCostWithTwoPartsToName checks (#360) that a spell's additional cost that sacrifices, returns, discards or chooses objects says which, and has one such part: the engine reads one list of what the player names.
func TestCheckRejectsAnAdditionalCostWithTwoPartsToName(t *testing.T) {
	t.Parallel()

	creature := &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	tests := []struct {
		name    string
		cost    model.Cost
		wantErr bool
	}{
		{name: "sacrifices_one", cost: model.Cost{SacrificeN: model.NamedCost{N: 1, Filter: creature}}},
		{name: "sacrifices_two", cost: model.Cost{SacrificeN: model.NamedCost{N: 2, Filter: creature}}},
		{name: "chooses_one", cost: model.Cost{Choose: creature}},
		{name: "sacrifices_two_of_what_it_does_not_say", cost: model.Cost{SacrificeN: model.NamedCost{N: 2}}, wantErr: true},
		{name: "sacrifices_one_and_chooses", cost: model.Cost{SacrificeN: model.NamedCost{N: 1, Filter: creature}, Choose: creature}, wantErr: true},
		{name: "sacrifices_two_and_chooses", cost: model.Cost{SacrificeN: model.NamedCost{N: 2, Filter: creature}, Choose: creature}, wantErr: true},
		{name: "returns_one", cost: model.Cost{Return: model.NamedCost{N: 1, Filter: creature}}},
		{name: "returns_two_of_what_it_does_not_say", cost: model.Cost{Return: model.NamedCost{N: 2}}, wantErr: true},
		{name: "returns_and_chooses", cost: model.Cost{Return: model.NamedCost{N: 1, Filter: creature}, Choose: creature}, wantErr: true},
		{name: "discards_one", cost: model.Cost{Discard: model.NamedCost{N: 1, Filter: creature}}},
		{name: "discards_two_of_what_it_does_not_say", cost: model.Cost{Discard: model.NamedCost{N: 2}}, wantErr: true},
		{name: "discards_and_chooses", cost: model.Cost{Discard: model.NamedCost{N: 1, Filter: creature}, Choose: creature}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			card := instant(model.CopiableValues{Name: "Test Spell", AdditionalCost: tc.cost}, model.Do(nothing))

			if err := card.Check(); (err != nil) != tc.wantErr {
				t.Errorf("Check() = %v, want error presence = %t", err, tc.wantErr)
			}
		})
	}
}

// TestCheckRejectsACostThatRemovesCountersFromAmongPermanentsWithoutSayingWhich checks (issue 84) that an activated ability whose cost removes counters from among permanents
// is rejected unless it says how many, more than none, and which permanents.
func TestCheckRejectsACostThatRemovesCountersFromAmongPermanentsWithoutSayingWhich(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		cost    model.CountersAmongCost
		wantErr bool
	}{
		{name: "three_among_creatures", cost: model.CountersAmongCost{N: 3, Filter: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}},
		{name: "none", cost: model.CountersAmongCost{}},
		{name: "without_a_filter", cost: model.CountersAmongCost{N: 3}, wantErr: true},
		{name: "a_negative_number", cost: model.CountersAmongCost{N: -1, Filter: &model.ObjectFilter{}}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			card := model.Permanent(model.CopiableValues{
				Name: "Test Permanent", Types: model.NewTypeSet(model.CardTypeArtifact),
				Abilities: []model.Ability{model.ActivatedAbility{Cost: model.Cost{RemoveCountersAmong: tc.cost}, Effect: model.Do(nothing)}},
			})

			if err := card.Check(); (err != nil) != tc.wantErr {
				t.Errorf("Check() = %v, want error presence = %t", err, tc.wantErr)
			}
		})
	}
}

// TestCheckRejectsWhatTheLayersDontApplyToAStaticAbilityYet checks (issue 121) that a card is rejected when a static ability that modifies characteristics has a scope
// that isn't a Matching (611.3a), or a modification of control (613.1b): the engine doesn't apply
// them yet, and a card that has one must not be played with it silently dropped.
func TestCheckRejectsWhatTheLayersDontApplyToAStaticAbilityYet(t *testing.T) {
	t.Parallel()

	artifact := func(v model.CopiableValues) *model.OracleCard {
		v.Name, v.Types = "Test Artifact", model.NewTypeSet(model.CardTypeArtifact)
		return model.Permanent(v)
	}
	layered := func(c model.Continuous) *model.OracleCard {
		return artifact(model.CopiableValues{Abilities: []model.Ability{model.Static{Effect: c}}})
	}
	anthem := []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}}
	tests := []struct {
		name    string
		card    *model.OracleCard
		wantErr bool
	}{
		{name: "matching", card: layered(model.Continuous{Objects: model.Matching{}, Mods: anthem})},
		{name: "these_objects", card: layered(model.Continuous{Objects: model.TheseObjects{1}, Mods: anthem}), wantErr: true},
		{name: "no_objects", card: layered(model.Continuous{Mods: anthem}), wantErr: true},
		{name: "gain_control", card: layered(model.Continuous{Objects: model.Matching{}, Mods: []model.Mod{model.GainControl{}}})},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if err := tc.card.Check(); (err != nil) != tc.wantErr {
				t.Errorf("Check() = %v, want error presence = %t", err, tc.wantErr)
			}
		})
	}
}

// TestCheckRejectsAbilitiesItCantPlay checks (issue 108) that a card is rejected when its list of abilities holds one the engine can't play: a spell ability anywhere but on
// an instant or sorcery, or two (113.3a); triggered abilities whose paragraphs go back (113.2c); a keyword each instance of which is an ability as a bit (702.1), or a keyword with a parameter without it or with none; a mana ability whose cost
// is more than {T} and sacrificing its permanent, or neither (605.1a); a static ability's rule about casting or about players with a scope, which it says itself what it covers instead of, and one about blocking whose scope isn't the creatures its text indicates (611.3a); a grant of a spell ability, of a triggered ability that functions off the battlefield
// and the stack, where the engine doesn't look for those granted, or of a static ability that changes types or control, which apply before layer 6 where it is gained (613.1f), or that grants an ability in turn (607.5);
// a static ability that functions off the battlefield with a rule, or one that functions in a zone other than the battlefield and graveyards, or is granted
// off the battlefield, and modifies other objects than its own (113.6b);
// and a characteristic-defining ability that isn't one (604.3a): about other objects, with a condition, defining what isn't colors, subtypes, power or toughness, or granted.
func TestCheckRejectsAbilitiesItCantPlay(t *testing.T) {
	t.Parallel()

	artifact := func(abilities ...model.Ability) *model.OracleCard {
		return model.Permanent(model.CopiableValues{Name: "Test Artifact", Types: model.NewTypeSet(model.CardTypeArtifact), Abilities: abilities})
	}
	keyworded := func(typ model.CardType, abilities ...model.Ability) *model.OracleCard {
		return model.Permanent(model.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(typ), Oracle: "A keyword.", Abilities: abilities})
	}
	printed := func(abilities ...model.Ability) *model.OracleCard {
		return model.Permanent(model.CopiableValues{
			Name: "Test Artifact", Types: model.NewTypeSet(model.CardTypeArtifact), Oracle: "At the beginning of your draw step, do nothing.\nAgain.", Abilities: abilities,
		})
	}
	grants := func(a model.Ability) model.Static {
		return model.Static{Effect: model.Continuous{Objects: model.Matching{}, Mods: []model.Mod{model.GrantAbility{Ability: a}}}}
	}
	ruling := func(r model.ScopedRulesMod) model.Static {
		return model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{r}}}
	}
	tap := model.Cost{Tap: true}
	activated := model.ActivatedAbility{Cost: tap, Effect: model.Do(nothing)}
	mana := model.ManaAbility{Cost: tap, Kind: model.ManaAbilityKindAnyColor}
	trigger := model.Whenever(draw(), model.Do(nothing))
	anyCost := model.SpellCostEffect{Spells: func(model.View, model.Casting) bool { return true }, Generic: 1}
	graveyard := model.NewZoneSet(model.ZoneGraveyard)
	creatures := model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}
	haste := []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordHaste)}}
	setPT := []model.Mod{model.SetPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}}
	others := model.Replacement[model.ProposedZoneChange]{
		Text:    "If a card would be put into a graveyard, exile it instead.",
		Applies: func(_ model.View, m model.ProposedZoneChange) bool { return m.To == model.ZoneGraveyard },
		Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
			m.To = model.ZoneExile
			return m
		},
	}
	always := func(model.View, model.ManaUse) bool { return true }
	gained := []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordHaste)}}
	riding := func(r *model.ManaRider) model.ManaAbility {
		return model.ManaAbility{Cost: tap, Kind: model.ManaAbilityKindAnyColor, Terms: model.ManaTerms{Spent: r}}
	}
	granting := func(g *model.ManaGrant) model.ManaAbility {
		return model.ManaAbility{Cost: tap, Kind: model.ManaAbilityKindAnyColor, Terms: model.ManaTerms{Grant: g}}
	}
	own := others
	own.Text, own.This = "If this would be put into a graveyard from anywhere, exile it instead.", true
	tests := []struct {
		name    string
		card    *model.OracleCard
		wantErr bool
	}{
		{name: "activated_ability", card: artifact(activated)},
		{name: "mana_ability", card: artifact(mana)},
		{name: "mana_ability_that_sacrifices", card: artifact(model.ManaAbility{Cost: model.Cost{SacrificeSelf: true}, Kind: model.ManaAbilityKindAnyColor})},
		{name: "mana_ability_without_cost", card: artifact(model.ManaAbility{Kind: model.ManaAbilityKindAnyColor}), wantErr: true},
		{name: "mana_ability_with_generic_mana_and_life_in_its_cost", card: artifact(model.ManaAbility{Cost: model.Cost{Tap: true, Life: 1, Mana: model.ManaCost{Generic: 1}}, Kind: model.ManaAbilityKindAnyColor})},
		{name: "mana_ability_with_colored_mana_in_its_cost", card: artifact(model.ManaAbility{Cost: model.Cost{Tap: true, Mana: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}}}, Kind: model.ManaAbilityKindAnyColor})},
		{name: "mana_ability_with_hybrid_mana_in_its_cost", card: artifact(model.ManaAbility{Cost: model.Cost{Tap: true, Mana: model.ManaCost{Hybrid: model.HybridMana{model.HybridSymbolWB: 1}}}, Kind: model.ManaAbilityKindAnyColor})},
		{name: "mana_ability_with_phyrexian_mana_in_its_cost", card: artifact(model.ManaAbility{Cost: model.Cost{Tap: true, Mana: model.ManaCost{Phyrexian: model.Mana{model.ColorBlue: 1}}}, Kind: model.ManaAbilityKindAnyColor}), wantErr: true},
		{name: "mana_ability_with_x_in_its_cost", card: artifact(model.ManaAbility{Cost: model.Cost{Tap: true, Mana: model.ManaCost{X: 1}}, Kind: model.ManaAbilityKindAnyColor}), wantErr: true},
		{name: "mana_ability_that_adds_nothing", card: artifact(model.ManaAbility{Cost: tap}), wantErr: true},
		{name: "spell_ability_of_an_artifact", card: artifact(model.SpellAbility{Effect: model.Do(nothing)}), wantErr: true},
		{name: "second_spell_ability", card: instant(model.CopiableValues{Name: "Test Spell", Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(nothing)}}}, model.Do(nothing)), wantErr: true},
		{name: "triggered_abilities_in_one_paragraph", card: printed(trigger.Paragraph(1), trigger.Paragraph(1))},
		{name: "triggered_abilities_out_of_order", card: printed(trigger.Paragraph(2), trigger.Paragraph(1)), wantErr: true},
		{name: "equip_as_a_keyword", card: model.Permanent(model.CopiableValues{Name: "Test Artifact", Types: model.NewTypeSet(model.CardTypeArtifact), Keywords: model.NewKeywordSet(model.KeywordEquip)}), wantErr: true},
		{name: "equip", card: artifact(model.Equip(model.Cost{}))},
		{name: "cycling", card: artifact(model.Cycling(model.Cost{Mana: model.ManaCost{Generic: 2}}))},
		{name: "discards_itself_and_taps", card: artifact(model.Cycling(model.Cost{Tap: true})), wantErr: true},
		{name: "discards_itself_and_sacrifices_itself", card: artifact(model.Cycling(model.Cost{SacrificeSelf: true})), wantErr: true},
		{name: "discards_itself_and_puts_counters_on_itself", card: artifact(model.Cycling(model.Cost{PutCounters: model.CounterCost{Kind: model.CounterKindCharge, N: 1}})), wantErr: true},
		{name: "discards_itself_and_removes_its_counters", card: artifact(model.Cycling(model.Cost{RemoveCounters: model.CounterCost{Kind: model.CounterKindCharge, N: 1}})), wantErr: true},
		{name: "exiles_itself_from_a_graveyard", card: artifact(model.ActivatedAbility{Cost: model.Cost{ExileFromGraveyard: true}, Effect: model.Do(nothing)})},
		{name: "exiles_itself_from_a_graveyard_and_discards_itself", card: artifact(model.Cycling(model.Cost{ExileFromGraveyard: true})), wantErr: true},
		{name: "exiles_itself_from_a_graveyard_and_taps", card: artifact(model.ActivatedAbility{Cost: model.Cost{ExileFromGraveyard: true, Tap: true}, Effect: model.Do(nothing)}), wantErr: true},
		{name: "unearth", card: artifact(model.Unearth(model.Cost{}))},
		{name: "unearth_that_taps", card: artifact(model.Unearth(model.Cost{Tap: true})), wantErr: true},
		{name: "unearth_that_sacrifices_itself", card: artifact(model.Unearth(model.Cost{SacrificeSelf: true})), wantErr: true},
		{name: "unearth_that_discards_itself", card: artifact(model.Unearth(model.Cost{DiscardSelf: true})), wantErr: true},
		{name: "unearth_that_exiles_itself_from_a_graveyard", card: artifact(model.Unearth(model.Cost{ExileFromGraveyard: true})), wantErr: true},
		{name: "mana_ability_that_discards_itself", card: artifact(model.ManaAbility{Cost: model.Cost{DiscardSelf: true}, Kind: model.ManaAbilityKindAnyColor}), wantErr: true},
		{name: "keyword_that_isnt_activated", card: artifact(model.ActivatedAbility{Cost: tap, Effect: model.Do(nothing), Keyword: model.KeywordFlying}), wantErr: true},
		{name: "grant_of_equip_as_a_keyword", card: artifact(model.Static{Effect: model.Continuous{Objects: model.Matching{}, Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordEquip)}}}}), wantErr: true},
		{name: "toxic", card: artifact(model.Toxic(1))},
		{name: "suspend", card: keyworded(model.CardTypeArtifact, model.Suspend(3, model.ManaCost{Generic: 2}, 1)...)},
		{name: "suspend_0", card: keyworded(model.CardTypeArtifact, model.Suspend(0, model.ManaCost{Generic: 2}, 1)...), wantErr: true},
		{name: "suspend_with_x", card: keyworded(model.CardTypeArtifact, model.Suspend(3, model.ManaCost{X: 1}, 1)...), wantErr: true},
		{name: "suspend_on_a_creature", card: keyworded(model.CardTypeCreature, model.Suspend(3, model.ManaCost{Generic: 2}, 1)...), wantErr: true},
		{name: "morph", card: keyworded(model.CardTypeCreature, model.Morph(model.ManaCost{Generic: 2}))},
		{name: "morph_with_x", card: keyworded(model.CardTypeCreature, model.Morph(model.ManaCost{X: 1})), wantErr: true},
		{name: "morph_with_an_n", card: keyworded(model.CardTypeCreature, model.ParameterizedKeyword{Keyword: model.KeywordMorph, N: 1}), wantErr: true},
		{name: "morph_on_a_noncreature", card: keyworded(model.CardTypeArtifact, model.Morph(model.ManaCost{Generic: 2})), wantErr: true},
		{name: "morph_on_a_face_with_a_casting_rule_of_its_own", card: model.Permanent(model.CopiableValues{
			Name: "Test Card", Types: model.NewTypeSet(model.CardTypeCreature), Abilities: []model.Ability{model.Morph(model.ManaCost{Generic: 2})},
			Own: model.CastRules{Permissions: []model.CastPermission{model.Warp(model.Cost{Mana: model.ManaCost{Generic: 1}})}},
		}), wantErr: true},
		{name: "morph_on_a_land_creature", card: model.Permanent(model.CopiableValues{
			Name: "Test Card", Types: model.NewTypeSet(model.CardTypeLand, model.CardTypeCreature), Abilities: []model.Ability{model.Morph(model.ManaCost{Generic: 2})},
		}), wantErr: true},
		{name: "morph_on_a_face_that_may_be_cast_as_though_it_had_flash", card: model.Permanent(model.CopiableValues{
			Name: "Test Card", Types: model.NewTypeSet(model.CardTypeCreature), Abilities: []model.Ability{model.Morph(model.ManaCost{Generic: 2})},
			Own: model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: model.AnySpell}}},
		}), wantErr: true},
		{name: "toxic_with_a_cost", card: artifact(model.ParameterizedKeyword{Keyword: model.KeywordToxic, N: 1, Cost: model.ManaCost{Generic: 1}}), wantErr: true},
		{name: "toxic_0", card: artifact(model.Toxic(0)), wantErr: true},
		{name: "toxic_as_a_keyword", card: model.Permanent(model.CopiableValues{Name: "Test Artifact", Types: model.NewTypeSet(model.CardTypeArtifact), Keywords: model.NewKeywordSet(model.KeywordToxic)}), wantErr: true},
		{name: "hexproof_from_a_color", card: artifact(model.HexproofFrom(model.ColorWhite))},
		{name: "hexproof_from_no_quality", card: artifact(model.ParameterizedKeyword{Keyword: model.KeywordHexproofFrom}), wantErr: true},
		{name: "keyword_without_a_parameter", card: artifact(model.ParameterizedKeyword{Keyword: model.KeywordFlying, N: 1}), wantErr: true},
		{name: "protection_from_a_quality", card: artifact(model.ProtectionFrom(model.ObjectFilter{}))},
		{name: "protection_from_this", card: artifact(model.ProtectionFrom(model.ObjectFilter{This: true})), wantErr: true},
		{name: "protection_from_another", card: artifact(model.ProtectionFrom(model.ObjectFilter{Another: true})), wantErr: true},
		{name: "protection_from_what_is_attached", card: artifact(model.ProtectionFrom(model.ObjectFilter{AttachedToSource: true})), wantErr: true},
		{name: "protection_from_what_you_control", card: artifact(model.ProtectionFrom(model.ObjectFilter{Controller: model.You()})), wantErr: true},
		{name: "landwalk", card: artifact(model.Landwalk(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)}))},
		{name: "landwalk_for_no_land", card: artifact(model.Landwalk(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})), wantErr: true},
		{name: "landwalk_for_an_artifact_or_a_land", card: artifact(model.Landwalk(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeLand)})), wantErr: true},
		{name: "landwalk_for_this_land", card: artifact(model.Landwalk(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand), This: true})), wantErr: true},
		{name: "protection_from_no_quality", card: artifact(model.ParameterizedKeyword{Keyword: model.KeywordProtection}), wantErr: true},
		{name: "toxic_with_a_quality", card: artifact(model.ParameterizedKeyword{Keyword: model.KeywordToxic, N: 1, Quality: &model.ObjectFilter{}}), wantErr: true},
		{name: "grant_of_toxic", card: artifact(grants(model.Toxic(1)))},
		{name: "ward_as_a_keyword", card: model.Permanent(model.CopiableValues{Name: "Test Artifact", Types: model.NewTypeSet(model.CardTypeArtifact), Keywords: model.NewKeywordSet(model.KeywordWard)}), wantErr: true},
		{name: "grant_of_ward", card: artifact(grants(model.Ward(model.ManaCost{Generic: 1})))},
		{name: "grant_of_hexproof_from_as_a_keyword", card: artifact(model.Static{Effect: model.Continuous{Objects: model.Matching{}, Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordHexproofFrom)}}}}), wantErr: true},
		{name: "cost_rule", card: artifact(ruling(model.ScopedRulesMod{Mod: anyCost}))},
		{name: "cost_rule_without_spells", card: artifact(ruling(model.ScopedRulesMod{Mod: model.SpellCostEffect{CostChange: model.CostChange{Generic: 1}}})), wantErr: true},
		{name: "cost_rule_with_a_floor", card: artifact(ruling(model.ScopedRulesMod{Mod: model.SpellCostEffect{Spells: anyCost.Spells, CostChange: model.CostChange{Generic: -1, LeastMana: 1}}})), wantErr: true},
		{name: "activation_prohibition", card: artifact(ruling(model.ScopedRulesMod{Scope: creatures, Mod: model.ActivationProhibition{Text: "Activated abilities of creatures can't be activated."}}))},
		{name: "activation_prohibition_without_its_text", card: artifact(ruling(model.ScopedRulesMod{Scope: creatures, Mod: model.ActivationProhibition{}})), wantErr: true},
		{name: "activation_prohibition_of_the_creatures_in_a_graveyard", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{Zones: graveyard, Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}, Mod: model.ActivationProhibition{Text: "Activated abilities can't be activated."}})), wantErr: true},
		{name: "doesnt_untap_of_its_source", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{Filter: model.ObjectFilter{This: true}}, Mod: model.DoesntUntap{}}))},
		{name: "doesnt_untap_of_a_set_of_objects", card: artifact(ruling(model.ScopedRulesMod{Scope: model.TheseObjects{1}, Mod: model.DoesntUntap{}})), wantErr: true},
		{name: "activation_cost_increase", card: artifact(ruling(model.ScopedRulesMod{Mod: model.ActivationCostEffect{CostChange: model.CostChange{Generic: 2}}}))},
		{name: "activation_cost_reduction_with_a_floor", card: artifact(ruling(model.ScopedRulesMod{Scope: creatures, Mod: model.ActivationCostEffect{CostChange: model.CostChange{Generic: -2, LeastMana: 1}}}))},
		{name: "activation_cost_effect_that_changes_nothing", card: artifact(ruling(model.ScopedRulesMod{Mod: model.ActivationCostEffect{}})), wantErr: true},
		{name: "activation_cost_increase_with_a_floor", card: artifact(ruling(model.ScopedRulesMod{Mod: model.ActivationCostEffect{CostChange: model.CostChange{Generic: 2, LeastMana: 1}}})), wantErr: true},
		{name: "activation_cost_reduction_with_a_negative_floor", card: artifact(ruling(model.ScopedRulesMod{Mod: model.ActivationCostEffect{CostChange: model.CostChange{Generic: -2, LeastMana: -1}}})), wantErr: true},
		{name: "activation_cost_effect_of_the_creatures_in_a_graveyard", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{Zones: graveyard, Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}, Mod: model.ActivationCostEffect{CostChange: model.CostChange{Generic: 2}}})), wantErr: true},
		{name: "activation_cost_effect_of_a_set_of_objects", card: artifact(ruling(model.ScopedRulesMod{Scope: model.TheseObjects{1}, Mod: model.ActivationCostEffect{CostChange: model.CostChange{Generic: 2}}})), wantErr: true},
		{name: "cost_rule_with_a_scope_its_filter_says_instead", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{}, Mod: anyCost})), wantErr: true},
		{name: "hand_size_rule", card: artifact(ruling(model.ScopedRulesMod{Mod: model.SetMaximumHandSize{Players: model.You(), N: 2}}))},
		{name: "hand_size_rule_with_a_scope", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{}, Mod: model.NoMaximumHandSize{Players: model.You()}})), wantErr: true},
		{name: "hand_size_change_with_a_scope", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{}, Mod: model.ModifyMaximumHandSize{Players: model.AnOpponent(), By: -1}})), wantErr: true},
		{name: "land_play_rule", card: artifact(ruling(model.ScopedRulesMod{Mod: model.AdditionalLandPlays{Players: model.You(), N: 1}}))},
		{name: "land_play_rule_of_no_land", card: artifact(ruling(model.ScopedRulesMod{Mod: model.AdditionalLandPlays{Players: model.You()}})), wantErr: true},
		{name: "land_play_rule_with_a_scope", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{}, Mod: model.AdditionalLandPlays{Players: model.You(), N: 1}})), wantErr: true},
		{name: "look_at_the_top_card", card: artifact(ruling(model.ScopedRulesMod{Mod: model.MayLookAtTopCard{Players: model.You()}}))},
		{name: "top_card_revealed", card: artifact(ruling(model.ScopedRulesMod{Mod: model.TopCardRevealed{Players: model.APlayer()}}))},
		{name: "look_at_the_top_card_with_a_scope", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{}, Mod: model.MayLookAtTopCard{Players: model.You()}})), wantErr: true},
		{name: "top_card_revealed_with_a_scope", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{}, Mod: model.TopCardRevealed{Players: model.You()}})), wantErr: true},
		{name: "life_rule", card: artifact(ruling(model.ScopedRulesMod{Mod: model.CantGainLife{Players: model.APlayer()}}))},
		{name: "life_rule_with_a_scope", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{}, Mod: model.CantLoseLife{Players: model.You()}})), wantErr: true},
		{name: "counters_rule_about_players_with_a_scope", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{}, Mod: model.CantGetCounters{Players: model.You(), Kind: model.CounterKindPoison}})), wantErr: true},
		{name: "counters_rule_about_permanents", card: artifact(ruling(model.ScopedRulesMod{Scope: creatures, Mod: model.CantHaveCountersPut{Kind: model.CounterKindMinusOneMinusOne}}))},
		{name: "counters_rule_about_players_without_a_kind", card: artifact(ruling(model.ScopedRulesMod{Mod: model.CantGetCounters{Players: model.You()}})), wantErr: true},
		{name: "counters_rule_about_permanents_without_a_kind", card: artifact(ruling(model.ScopedRulesMod{Scope: creatures, Mod: model.CantHaveCountersPut{}})), wantErr: true},
		{name: "counters_rule_about_a_set_of_objects", card: artifact(ruling(model.ScopedRulesMod{Scope: model.TheseObjects{1}, Mod: model.CantHaveCountersPut{Kind: model.CounterKindMinusOneMinusOne}})), wantErr: true},
		{name: "player_hexproof", card: artifact(ruling(model.ScopedRulesMod{Mod: model.PlayerKeywords{Players: model.You(), Keywords: model.NewKeywordSet(model.KeywordHexproof)}}))},
		{name: "player_flying", card: artifact(ruling(model.ScopedRulesMod{Mod: model.PlayerKeywords{Players: model.You(), Keywords: model.NewKeywordSet(model.KeywordFlying)}})), wantErr: true},
		{name: "player_keywords_that_are_none", card: artifact(ruling(model.ScopedRulesMod{Mod: model.PlayerKeywords{Players: model.You()}})), wantErr: true},
		{name: "spells_that_cant_be_countered", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{Zones: model.NewZoneSet(model.ZoneStack), Filter: model.ObjectFilter{Controller: model.You()}}, Mod: model.CantBeCountered{}}))},
		{name: "spells_that_cant_be_countered_on_the_battlefield", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{}, Mod: model.CantBeCountered{}})), wantErr: true},
		{name: "spells_that_cant_be_countered_without_a_scope", card: artifact(ruling(model.ScopedRulesMod{Mod: model.CantBeCountered{}})), wantErr: true},
		{name: "its_own_spell_cant_be_countered", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{Zones: model.NewZoneSet(model.ZoneStack), Filter: model.ObjectFilter{This: true}}, Mod: model.CantBeCountered{}})), wantErr: true},
		{name: "spend_mana_as_though_of_any_color", card: artifact(ruling(model.ScopedRulesMod{Mod: model.SpendMana{Players: model.You(), AsThough: model.SpendAsThoughAnyColor}}))},
		{name: "spend_mana_as_though_nothing", card: artifact(ruling(model.ScopedRulesMod{Mod: model.SpendMana{Players: model.You()}})), wantErr: true},
		{name: "spend_mana_with_a_scope", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{}, Mod: model.SpendMana{Players: model.You(), AsThough: model.SpendAsThoughAnyType}})), wantErr: true},
		{name: "player_shroud_with_a_scope", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{}, Mod: model.PlayerKeywords{Players: model.You(), Keywords: model.NewKeywordSet(model.KeywordShroud)}})), wantErr: true},
		{name: "player_protection", card: artifact(ruling(model.ScopedRulesMod{Mod: model.PlayerProtection{Players: model.You()}}))},
		{name: "player_protection_with_a_scope", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{}, Mod: model.PlayerProtection{Players: model.You()}})), wantErr: true},
		{name: "player_protection_from_what_is_no_quality", card: artifact(ruling(model.ScopedRulesMod{Mod: model.PlayerProtection{Players: model.You(), Quality: model.ObjectFilter{This: true}}})), wantErr: true},
		{name: "cost_to_attack", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{}, Mod: model.CantAttackYouUnlessPaid{Mana: model.ManaCost{Generic: 2}}}))},
		{name: "cost_to_attack_without_mana", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{}, Mod: model.CantAttackYouUnlessPaid{}})), wantErr: true},
		{name: "cost_to_attack_of_a_set_of_objects", card: artifact(ruling(model.ScopedRulesMod{Scope: model.TheseObjects{1}, Mod: model.CantAttackYouUnlessPaid{Mana: model.ManaCost{Generic: 2}}})), wantErr: true},
		{name: "cost_to_block", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{}, Mod: model.CantBlockUnlessPaid{Mana: model.ManaCost{Generic: 1}}}))},
		{name: "cost_to_block_without_mana", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{}, Mod: model.CantBlockUnlessPaid{}})), wantErr: true},
		{name: "cost_to_block_of_a_set_of_objects", card: artifact(ruling(model.ScopedRulesMod{Scope: model.TheseObjects{1}, Mod: model.CantBlockUnlessPaid{Mana: model.ManaCost{Generic: 1}}})), wantErr: true},
		{name: "mana_rider", card: artifact(riding(&model.ManaRider{On: always, Effect: model.Do(nothing)}))},
		{name: "mana_rider_nothing_triggers", card: artifact(riding(&model.ManaRider{Effect: model.Do(nothing)})), wantErr: true},
		{name: "mana_rider_without_an_effect", card: artifact(riding(&model.ManaRider{On: always})), wantErr: true},
		{name: "mana_grant", card: artifact(granting(&model.ManaGrant{On: always, Mods: gained}))},
		{name: "mana_grant_to_no_spell", card: artifact(granting(&model.ManaGrant{Mods: gained})), wantErr: true},
		{name: "mana_grant_of_nothing", card: artifact(granting(&model.ManaGrant{On: always})), wantErr: true},
		{name: "triggered_mana_ability_that_adds_nothing", card: artifact(model.TriggeredManaAbility{TapsFor: model.ColorColorless}), wantErr: true},
		{name: "planeswalkers_not_to_attack_of_a_set_of_objects", card: artifact(ruling(model.ScopedRulesMod{Scope: model.TheseObjects{1}, Mod: model.CantAttackPlaneswalkers{}})), wantErr: true},
		{name: "attack_restriction_of_a_set_of_objects", card: artifact(ruling(model.ScopedRulesMod{Scope: model.TheseObjects{1}, Mod: model.CantAttack{}})), wantErr: true},
		{name: "attack_requirement_of_a_set_of_objects", card: artifact(ruling(model.ScopedRulesMod{Scope: model.TheseObjects{1}, Mod: model.AttacksIfAble{}})), wantErr: true},
		{name: "blocking_rule_of_its_source", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{Filter: model.ObjectFilter{This: true}}, Mod: model.CantBlock{}}))},
		{name: "blocking_rule_of_the_creatures_that_match", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}, Mod: model.CantBeBlocked{}}))},
		{name: "rule_of_the_goaded_creatures", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{Filter: model.ObjectFilter{Goaded: true}}, Mod: model.CantBlock{}}))},
		{name: "goading_of_the_goaded_creatures", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{Filter: model.ObjectFilter{Goaded: true}}, Mod: model.Goaded{}})), wantErr: true},
		{name: "modification_of_the_goaded_creatures", card: artifact(model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{Goaded: true}}, Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordHaste)}}}}), wantErr: true},
		{name: "blocking_rule_without_a_scope", card: artifact(ruling(model.ScopedRulesMod{Mod: model.CantBeBlocked{By: model.ObjectFilter{Colors: model.NewColors(model.ColorWhite)}}}))},
		{name: "blocking_rule_of_a_set_of_objects", card: artifact(ruling(model.ScopedRulesMod{Scope: model.TheseObjects{1}, Mod: model.CantBlock{}})), wantErr: true},
		{name: "blocking_rule_of_its_source_with_zones", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{Zones: model.NewZoneSet(model.ZoneBattlefield), Filter: model.ObjectFilter{This: true}}, Mod: model.CantBlock{}})), wantErr: true},
		{name: "blocking_rule_of_the_creatures_in_a_graveyard", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{Zones: model.NewZoneSet(model.ZoneGraveyard), Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}, Mod: model.CantBlock{}})), wantErr: true},
		{name: "additional_trigger_of_permanents_in_a_graveyard", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{Zones: model.NewZoneSet(model.ZoneGraveyard)}, Mod: model.AdditionalTriggerOnEntering{}})), wantErr: true},
		{name: "requirement_to_attack_a_player", card: artifact(ruling(model.ScopedRulesMod{Scope: model.Matching{Filter: model.ObjectFilter{This: true}}, Mod: model.AttacksPlayerIfAble{Player: 1}})), wantErr: true},
		{name: "unpreventable_damage", card: artifact(ruling(model.ScopedRulesMod{Mod: model.DamageCantBePrevented{}}))},
		{name: "unpreventable_damage_of_the_creatures_that_match", card: artifact(ruling(model.ScopedRulesMod{
			Scope: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}, Mod: model.DamageCantBePrevented{},
		})), wantErr: true},
		{name: "minimum_of_one_blocker", card: artifact(ruling(model.ScopedRulesMod{Mod: model.MinimumBlockers{N: 1}})), wantErr: true},
		{name: "minimum_of_two_blockers", card: artifact(ruling(model.ScopedRulesMod{Mod: model.MinimumBlockers{N: 2}}))},
		{name: "maximum_of_no_blocker", card: artifact(ruling(model.ScopedRulesMod{Mod: model.MaximumBlockers{}})), wantErr: true},
		{name: "maximum_of_one_blocker", card: artifact(ruling(model.ScopedRulesMod{Mod: model.MaximumBlockers{N: 1}}))},
		{name: "grant_of_an_activated_ability", card: artifact(grants(activated))},
		{name: "grant_of_a_mana_ability", card: artifact(grants(mana))},
		{name: "grant_of_a_rule", card: artifact(grants(ruling(model.ScopedRulesMod{Mod: anyCost})))},
		{name: "grant_of_a_spell_ability", card: artifact(grants(model.SpellAbility{Effect: model.Do(nothing)})), wantErr: true},
		{name: "grant_of_a_triggered_ability", card: artifact(grants(trigger))},
		{name: "grant_of_a_triggered_ability_on_the_stack", card: artifact(grants(model.Replicate(model.ManaCost{Generic: 1})))},
		{name: "grant_of_a_triggered_ability_off_the_battlefield", card: artifact(grants(model.Whenever(draw(), model.Do(nothing)).FunctioningIn(model.ZoneGraveyard))), wantErr: true},
		{name: "grant_of_a_layered_static_ability", card: artifact(grants(model.Static{Effect: model.Continuous{Objects: model.Matching{}, Mods: []model.Mod{model.LoseAll{}}}}))},
		{name: "grant_of_a_static_ability_that_gives_a_keyword", card: artifact(grants(model.Static{Effect: model.Continuous{Objects: model.Matching{}, Mods: haste}}))},
		{name: "grant_of_a_static_ability_that_changes_types", card: artifact(grants(model.Static{Effect: model.Continuous{Objects: model.Matching{}, Mods: []model.Mod{model.AddTypes{Types: model.NewTypeSet(model.CardTypeArtifact)}}}})), wantErr: true},
		{name: "grant_of_a_static_ability_that_changes_colors", card: artifact(grants(model.Static{Effect: model.Continuous{Objects: model.Matching{}, Mods: []model.Mod{model.SetColors{}}}})), wantErr: true},
		{name: "grant_of_a_static_ability_that_adds_colors", card: artifact(grants(model.Static{Effect: model.Continuous{Objects: model.Matching{}, Mods: []model.Mod{model.AddColors{}}}})), wantErr: true},
		{name: "grant_of_a_static_ability_that_adds_the_chosen_type", card: artifact(grants(model.Static{Effect: model.Continuous{Objects: model.Matching{}, Mods: []model.Mod{model.AddChosenType{}}}})), wantErr: true},
		{name: "grant_of_a_static_ability_that_sets_power_and_toughness", card: artifact(grants(model.Static{Effect: model.Continuous{Objects: model.Matching{}, Mods: setPT}})), wantErr: true},
		{name: "grant_of_a_static_ability_that_modifies_power_and_toughness", card: artifact(grants(model.Static{Effect: model.Continuous{Objects: model.Matching{}, Mods: []model.Mod{
			model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})},
		}}}))},
		{name: "grant_of_a_static_ability_in_a_graveyard_for_other_objects", card: artifact(grants(model.Static{Zones: graveyard, Effect: model.Continuous{Objects: model.Matching{}, Mods: haste}})), wantErr: true},
		{name: "grant_of_a_static_ability_that_grants", card: artifact(grants(model.Static{Effect: model.Continuous{Objects: model.Matching{}, Mods: []model.Mod{model.GrantAbility{Ability: activated}}}})), wantErr: true},
		{name: "static_ability_of_a_spell_for_itself", card: artifact(model.ThisSpellHas(model.NewKeywordSet(model.KeywordFlash), func(model.View) bool { return true }))},
		{name: "static_ability_in_a_graveyard_for_other_objects", card: artifact(model.Static{Zones: graveyard, Effect: model.Continuous{Objects: model.Matching{}, Mods: haste}})},
		{name: "static_ability_in_exile_for_other_objects", card: artifact(model.Static{Zones: model.NewZoneSet(model.ZoneExile), Effect: model.Continuous{Objects: model.Matching{}, Mods: haste}}), wantErr: true},
		{name: "static_ability_off_the_battlefield_with_a_rule", card: artifact(model.Static{Zones: graveyard, Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: anyCost}}}}), wantErr: true},
		{name: "static_ability_of_an_instant_for_other_objects", card: instant(model.CopiableValues{Name: "Test Spell", Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Objects: model.Matching{}, Mods: haste}},
		}}, model.Do(nothing)), wantErr: true},
		{name: "static_ability_of_an_instant_with_a_rule", card: instant(model.CopiableValues{Name: "Test Spell", Abilities: []model.Ability{ruling(model.ScopedRulesMod{Mod: anyCost})}}, model.Do(nothing)), wantErr: true},
		{name: "static_ability_in_no_zone_there_is", card: artifact(model.Static{Zones: 1, Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{This: true}}, Mods: haste}}), wantErr: true},
		{name: "characteristic_defining_ability", card: artifact(model.PowerAndToughnessEqualTo(func(model.View) int { return 1 }))},
		{name: "characteristic_defining_ability_of_other_objects", card: artifact(model.Static{CharacteristicDefining: true, Effect: model.Continuous{Objects: model.Matching{}, Mods: setPT}}), wantErr: true},
		{name: "characteristic_defining_ability_that_adds_a_color", card: artifact(model.Static{CharacteristicDefining: true, Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{This: true}}, Mods: []model.Mod{model.AddColors{Colors: model.NewColors(model.ColorBlue)}},
		}}), wantErr: true},
		{name: "characteristic_defining_ability_of_a_chosen_type", card: artifact(model.Static{CharacteristicDefining: true, Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{This: true}}, Mods: []model.Mod{model.AddChosenType{}}}}), wantErr: true},
		{name: "characteristic_defining_ability_with_a_condition", card: artifact(model.Static{CharacteristicDefining: true, Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{This: true, Where: func(model.View, model.Object) bool { return true }}}, Mods: setPT,
		}}), wantErr: true},
		{name: "characteristic_defining_ability_that_gives_a_keyword", card: artifact(model.Static{CharacteristicDefining: true, Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{This: true}}, Mods: haste,
		}}), wantErr: true},
		{name: "characteristic_defining_ability_in_zones", card: artifact(model.Static{CharacteristicDefining: true, Zones: graveyard, Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{This: true}}, Mods: setPT,
		}}), wantErr: true},
		{name: "grant_of_a_characteristic_defining_ability", card: artifact(grants(model.PowerAndToughnessEqualTo(func(model.View) int { return 1 }))), wantErr: true},
		{name: "own_replacement_effect_everywhere", card: artifact(model.Static{Zones: model.EveryZone, Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: own}}}})},
		{name: "replacement_effect_of_other_objects_everywhere", card: artifact(model.Static{Zones: model.EveryZone, Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: others}}}}), wantErr: true},
		{name: "grant_of_an_own_replacement_effect", card: artifact(grants(model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: own}}}})), wantErr: true},
		{name: "static_replacement_with_affected_objects", card: artifact(model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Affected: model.TheseObjects{1}, Effect: own}}}}), wantErr: true},
		{name: "static_replacement_with_affected_players", card: artifact(model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Players: []model.PlayerID{0}, Effect: own}}}}), wantErr: true},
		{name: "static_replacement_with_a_shield", card: artifact(model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{
			{Effect: model.PreventDamage("Test text.", func(model.View, model.ProposedDamage) bool { return true }), Shield: 3},
		}}}), wantErr: true},
		{name: "scope_that_is_its_source_in_zones", card: artifact(model.Static{Effect: model.Continuous{Objects: model.Matching{Zones: graveyard, Filter: model.ObjectFilter{This: true}}, Mods: haste}}), wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if err := tc.card.Check(); (err != nil) != tc.wantErr {
				t.Errorf("Check() = %v, want error presence = %t", err, tc.wantErr)
			}
		})
	}
}

// TestCheckRejectsOptionalCostsItCantPlay checks that one optional cost at most is paid any number of times, and that it asks mana alone, which bounds how many times (601.2b).
func TestCheckRejectsOptionalCostsItCantPlay(t *testing.T) {
	t.Parallel()

	two := model.ManaCost{Generic: 2}
	tests := []struct {
		name    string
		cost    model.ManaCost
		costs   []model.OptionalCost
		wantErr bool
	}{
		{name: "kicker_and_multikicker", costs: []model.OptionalCost{model.Kicker(two), model.Multikicker(two)}},
		{name: "two_multikickers", costs: []model.OptionalCost{model.Multikicker(two), model.Multikicker(two)}, wantErr: true},
		{name: "any_number_of_no_mana", costs: []model.OptionalCost{model.Multikicker(model.ManaCost{})}, wantErr: true},
		{name: "any_number_of_x", costs: []model.OptionalCost{model.Multikicker(model.ManaCost{Generic: 1, X: 1})}, wantErr: true},
		{name: "any_number_as_though_flash", costs: []model.OptionalCost{{Extra: two, AsThoughFlash: true, AnyNumber: true}}, wantErr: true},
		{name: "any_number_of_hybrid", costs: []model.OptionalCost{model.Multikicker(model.ManaCost{Hybrid: model.HybridMana{model.HybridSymbolWU: 1}})}, wantErr: true},
		{name: "any_number_on_a_card_with_x", cost: model.ManaCost{X: 1}, costs: []model.OptionalCost{model.Multikicker(two)}},
		{name: "a_gift", costs: []model.OptionalCost{model.GiftACard.Cost()}},
		{name: "two_gifts", costs: []model.OptionalCost{model.GiftACard.Cost(), model.GiftACard.Cost()}, wantErr: true},
		{name: "a_gift_cost_without_a_gift", costs: []model.OptionalCost{{Kind: model.OptionalCostKindGift}}, wantErr: true},
		{name: "a_gift_that_is_no_gift_cost", costs: []model.OptionalCost{{Gift: model.GiftACard}}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			card := instant(model.CopiableValues{Name: "Test Spell", ManaCost: tc.cost, OptionalCosts: tc.costs}, model.Do(nothing))

			if err := card.Check(); (err != nil) != tc.wantErr {
				t.Errorf("Check() = %v, want error presence = %t", err, tc.wantErr)
			}
		})
	}
}

// TestCheckRejectsAReplicateCostItCantCount checks that a replicate cost asks mana alone, as it is paid any number of times (702.56a, 601.2b).
func TestCheckRejectsAReplicateCostItCantCount(t *testing.T) {
	t.Parallel()

	for name, cost := range map[string]model.ManaCost{
		"no_mana": {},
		"x":       {Generic: 1, X: 1},
		"hybrid":  {Hybrid: model.HybridMana{model.HybridSymbolWU: 1}},
	} {
		card := instant(model.CopiableValues{Name: "Test Spell", Abilities: []model.Ability{model.Replicate(cost)}}, model.Do(nothing))

		if err := card.Check(); err == nil {
			t.Errorf("Check() of a replicate cost of %s = nil, want an error", name)
		}
	}
}

// TestCheckRejectsAnAbilityThatTapsPermanentsWithoutSayingWhich checks (issue 360) that an activated ability whose cost taps a number of permanents says which.
func TestCheckRejectsAnAbilityThatTapsPermanentsWithoutSayingWhich(t *testing.T) {
	t.Parallel()

	card := model.Permanent(model.CopiableValues{Name: "Test Permanent", Types: model.NewTypeSet(model.CardTypeArtifact), Abilities: []model.Ability{
		model.ActivatedAbility{Cost: model.Cost{TapUntapped: model.NamedCost{N: 3}}, Effect: model.Do(nothing)},
	}})

	if err := card.Check(); err == nil {
		t.Errorf("Check() = nil, want an error")
	}
}

// TestCheckRejectsAnEscalateCostItCantAsk checks that escalate is on a spell of which several modes may be chosen, and asks mana alone (702.120a, 601.2b).
func TestCheckRejectsAnEscalateCostItCantAsk(t *testing.T) {
	t.Parallel()

	mode := model.NewMode("Do nothing.", model.Do(func(model.Ctx) {}))
	green := model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}}
	tests := []struct {
		name    string
		effect  model.Effect
		cost    model.ManaCost
		wantErr bool
	}{
		{name: "modal", effect: model.Choose(1, 2, mode, mode), cost: green},
		{name: "not_modal", effect: model.Do(func(model.Ctx) {}), cost: green, wantErr: true},
		{name: "one_mode", effect: model.ChooseOne(mode, mode), cost: green, wantErr: true},
		{name: "x", effect: model.Choose(1, 2, mode, mode), cost: model.ManaCost{X: 1}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			card := model.Instant(model.CopiableValues{Name: "Card", Escalate: tc.cost, Abilities: []model.Ability{model.SpellAbility{Effect: tc.effect}}})
			if err := card.Check(); (err != nil) != tc.wantErr {
				t.Errorf("Check() = %v, want an error: %t", err, tc.wantErr)
			}
		})
	}
}

func nothingCounted(model.Ctx, int) {}
