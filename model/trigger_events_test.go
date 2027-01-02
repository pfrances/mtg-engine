package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule603_6a_OnlyAMoveToTheBattlefieldIsEntering checks 603.6a: "enters" is a zone change whose destination is the battlefield.
func TestRule603_6a_OnlyAMoveToTheBattlefieldIsEntering(t *testing.T) {
	t.Parallel()

	ability := model.Whenever(model.Enters(model.This()), model.Do(nothing))
	view := board{}
	for _, tt := range []struct {
		name string
		to   model.Zone
		want int
	}{
		{name: "onto_the_battlefield", to: model.ZoneBattlefield, want: 1},
		{name: "into_a_graveyard", to: model.ZoneGraveyard},
		{name: "into_exile", to: model.ZoneExile},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			entered := model.EnteredZone{Object: 1, From: model.ZoneHand, To: tt.to}
			if got := len(ability.Triggers(view, model.Batch{Events: []model.Event{entered}})); got != tt.want {
				t.Errorf("triggered %d times, want %d", got, tt.want)
			}
		})
	}
}

// TestRule700_4_OnlyAPermanentPutIntoAGraveyardDies checks 700.4 and 603.6c: a permanent that dies went from the battlefield to a graveyard, and one that leaves the
// battlefield went from it anywhere.
func TestRule700_4_OnlyAPermanentPutIntoAGraveyardDies(t *testing.T) {
	t.Parallel()

	dies := model.Whenever(model.Dies(model.This()), model.Do(nothing))
	leaves := model.Whenever(model.LeavesTheBattlefield(model.This()), model.Do(nothing))
	view := board{}
	for _, tt := range []struct {
		name         string
		from, to     model.Zone
		dies, leaves int
	}{
		{name: "battlefield_to_graveyard", from: model.ZoneBattlefield, to: model.ZoneGraveyard, dies: 1, leaves: 1},
		{name: "battlefield_to_exile", from: model.ZoneBattlefield, to: model.ZoneExile, leaves: 1},
		{name: "hand_to_graveyard", from: model.ZoneHand, to: model.ZoneGraveyard},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			events := model.Batch{Events: []model.Event{model.LeftZone{Object: 1, From: tt.from, To: tt.to}}}
			if got := len(dies.Triggers(view, events)); got != tt.dies {
				t.Errorf("dies triggered %d times, want %d", got, tt.dies)
			}
			if got := len(leaves.Triggers(view, events)); got != tt.leaves {
				t.Errorf("leaves the battlefield triggered %d times, want %d", got, tt.leaves)
			}
		})
	}
}

// TestRule508_3d_APlayerAttacksOnceForAllTheirCreatures checks 508.3a and 508.3d: three creatures declared attacking trigger "a creature attacks" three times and
// "you attack" once, and "an opponent attacks" not at all.
func TestRule508_3d_APlayerAttacksOnceForAllTheirCreatures(t *testing.T) {
	t.Parallel()

	view := board{players: []model.PlayerID{0, 1}}
	var events []model.Event
	for id := range model.ObjectID(3) {
		events = append(events, model.AttackerDeclared{Attacker: id + 1, Player: 0, Attacked: model.RecipientPlayer(1), Defending: 1})
	}
	for _, tt := range []struct {
		name    string
		ability model.TriggeredAbility
		want    int
	}{
		{name: "a_creature_attacks", ability: model.Whenever(model.Attacks(model.A(model.ObjectFilter{})), model.Do(nothing)), want: 3},
		{name: "you_attack", ability: model.Whenever(model.PlayerAttacks(model.You()), model.Do(nothing)), want: 1},
		{name: "an_opponent_attacks", ability: model.Whenever(model.PlayerAttacks(model.AnOpponent()), model.Do(nothing))},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := len(tt.ability.Triggers(view, model.Batch{Events: events})); got != tt.want {
				t.Errorf("triggered %d times, want %d", got, tt.want)
			}
		})
	}
}

// TestRule509_3c_ACreatureBecomesBlockedOnceHoweverManyBlockIt checks 509.3c and 509.3e: "becomes blocked" triggers once for a creature whoever blocks it,
// and "becomes blocked by two or more creatures" only if that many do.
func TestRule509_3c_ACreatureBecomesBlockedOnceHoweverManyBlockIt(t *testing.T) {
	t.Parallel()

	blocked := model.Whenever(model.BecomesBlocked(model.This()), model.Do(nothing))
	byTwo := model.Whenever(model.BecomesBlockedByAtLeast(model.This(), 2, model.ObjectFilter{}), model.Do(nothing))
	view := board{}
	for _, tt := range []struct {
		name           string
		blockers       []model.ObjectID
		blocked, byTwo int
	}{
		{name: "one_blocker", blockers: []model.ObjectID{2}, blocked: 1},
		{name: "two_blockers", blockers: []model.ObjectID{2, 3}, blocked: 1, byTwo: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var events []model.Event
			for _, b := range tt.blockers {
				events = append(events, model.BlockerDeclared{Blocker: b, Attacker: 1, Attacked: model.RecipientPlayer(1), Defending: 1})
			}
			if got := len(blocked.Triggers(view, model.Batch{Events: events})); got != tt.blocked {
				t.Errorf("becomes blocked triggered %d times, want %d", got, tt.blocked)
			}
			if got := len(byTwo.Triggers(view, model.Batch{Events: events})); got != tt.byTwo {
				t.Errorf("becomes blocked by two or more triggered %d times, want %d", got, tt.byTwo)
			}
		})
	}
}

// TestRule508_1b_ACreatureAttackingAPlaneswalkerAttacksNoPlayer checks 508.1b: "a creature attacking one of your opponents becomes blocked" leaves out one attacking a
// planeswalker of theirs.
func TestRule508_1b_ACreatureAttackingAPlaneswalkerAttacksNoPlayer(t *testing.T) {
	t.Parallel()

	ability := model.Whenever(model.Attacking(model.AnOpponent(), model.BecomesBlocked(model.A(model.ObjectFilter{}))), model.Do(nothing))
	view := board{players: []model.PlayerID{0, 1}}
	for _, tt := range []struct {
		name     string
		attacked model.Recipient
		want     int
	}{
		{name: "an_opponent", attacked: model.RecipientPlayer(1), want: 1},
		{name: "you", attacked: model.RecipientPlayer(0)},
		{name: "a_planeswalker", attacked: model.RecipientObject(5)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			block := model.BlockerDeclared{Blocker: 2, Attacker: 1, Attacked: tt.attacked, Defending: 1}
			if got := len(ability.Triggers(view, model.Batch{Events: []model.Event{block}})); got != tt.want {
				t.Errorf("triggered %d times, want %d", got, tt.want)
			}
		})
	}
}

// TestRule109_2_BecomingTheTargetOfAnAbilityIsSaidApart checks the wordings about permanents becoming targets, a description without "spell" meaning a permanent
// (109.2): a permanent that an ability on the stack targets becomes the target of no spell, and a targeted spell isn't a permanent that becomes a target.
func TestRule109_2_BecomingTheTargetOfAnAbilityIsSaidApart(t *testing.T) {
	t.Parallel()

	view := board{objects: map[model.ObjectID]model.Object{
		1: {Kind: model.ObjectKindPermanent},
		2: {Kind: model.ObjectKindSpell},
		3: {Kind: model.ObjectKindAbility},
		4: {Kind: model.ObjectKindSpell},
	}}
	anything := model.A(model.ObjectFilter{})
	spells := model.Whenever(model.BecomesTheTargetOf(anything, anything), model.Do(nothing))
	spellsOrAbilities := model.Whenever(model.BecomesTheTargetOfSpellOrAbility(anything, anything), model.Do(nothing))
	for _, tt := range []struct {
		name                      string
		target, of                model.ObjectID
		spells, spellsOrAbilities int
	}{
		{name: "a_permanent_of_a_spell", target: 1, of: 2, spells: 1, spellsOrAbilities: 1},
		{name: "a_permanent_of_an_ability", target: 1, of: 3, spellsOrAbilities: 1},
		{name: "a_spell_of_a_spell", target: 4, of: 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			events := model.Batch{Events: []model.Event{model.BecameTarget{Object: tt.target, Of: tt.of}}}
			if got := len(spells.Triggers(view, events)); got != tt.spells {
				t.Errorf("target of a spell triggered %d times, want %d", got, tt.spells)
			}
			if got := len(spellsOrAbilities.Triggers(view, events)); got != tt.spellsOrAbilities {
				t.Errorf("target of a spell or ability triggered %d times, want %d", got, tt.spellsOrAbilities)
			}
		})
	}
}

// TestRule701_9c_ADiscardIntoAHiddenZoneShowsNoCharacteristics checks 701.9c: "discards a creature card" doesn't see the creature card that went to a library,
// which "discards a card" still counts.
func TestRule701_9c_ADiscardIntoAHiddenZoneShowsNoCharacteristics(t *testing.T) {
	t.Parallel()

	view := board{objects: map[model.ObjectID]model.Object{2: {Types: model.NewTypeSet(model.CardTypeCreature)}}}
	aCard := model.Whenever(model.Discards(model.You(), model.A(model.ObjectFilter{})), model.Do(nothing))
	aCreature := model.Whenever(model.Discards(model.You(), model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})), model.Do(nothing))
	for _, tt := range []struct {
		name             string
		to               model.Zone
		aCard, aCreature int
	}{
		{name: "into_a_graveyard", to: model.ZoneGraveyard, aCard: 1, aCreature: 1},
		{name: "into_a_library", to: model.ZoneLibrary, aCard: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			events := model.Batch{Events: []model.Event{model.Discarded{Player: 0, Object: 2, To: tt.to}}}
			if got := len(aCard.Triggers(view, events)); got != tt.aCard {
				t.Errorf("discards a card triggered %d times, want %d", got, tt.aCard)
			}
			if got := len(aCreature.Triggers(view, events)); got != tt.aCreature {
				t.Errorf("discards a creature card triggered %d times, want %d", got, tt.aCreature)
			}
		})
	}
}

// TestRule113_6k_AnAbilityAboutThisCardFunctionsWhereTheEventPutsIt checks 113.6k and 702.29c: an ability about casting "this spell" functions on the stack, and one
// about cycling "this card" in the zones the discard can put it in that all players see.
func TestRule113_6k_AnAbilityAboutThisCardFunctionsWhereTheEventPutsIt(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name    string
		ability model.TriggeredAbility
		want    model.ZoneSet
	}{
		{name: "cast_this_spell", ability: model.Whenever(model.Cast(model.You(), model.This()), model.Do(nothing)), want: model.NewZoneSet(model.ZoneStack)},
		{name: "cycle_this_card", ability: model.Whenever(model.Cycles(model.You(), model.This()), model.Do(nothing)), want: model.NewZoneSet(model.ZoneGraveyard, model.ZoneExile, model.ZoneCommand)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.ability.Zones(); got != tt.want {
				t.Errorf("Zones() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestRule603_2b_ABeginningOfAbilityTriggersForItsStepOfTheTurnsItNames checks 603.2b: "your end step" and "each opponent's end step" are told apart by whose turn
// it is, and "the beginning of that combat" is that of the phase an effect added (500.8), none if it added none.
func TestRule603_2b_ABeginningOfAbilityTriggersForItsStepOfTheTurnsItNames(t *testing.T) {
	t.Parallel()

	yours := model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.Do(nothing))
	theirs := model.Whenever(model.BeginningOf(model.AnOpponent(), model.StepEnd), model.Do(nothing))
	that := model.Whenever(model.BeginningOfCombatPhase(2), model.Do(nothing))
	none := model.Whenever(model.BeginningOfCombatPhase(0), model.Do(nothing))
	view := board{players: []model.PlayerID{0, 1}}
	for _, tt := range []struct {
		name    string
		ability model.TriggeredAbility
		began   model.StepBegan
		want    int
	}{
		{name: "your_end_step", ability: yours, began: model.StepBegan{Step: model.StepEnd, Active: 0}, want: 1},
		{name: "not_your_turn", ability: yours, began: model.StepBegan{Step: model.StepEnd, Active: 1}},
		{name: "not_the_step", ability: yours, began: model.StepBegan{Step: model.StepUpkeep, Active: 0}},
		{name: "an_opponents_end_step", ability: theirs, began: model.StepBegan{Step: model.StepEnd, Active: 1}, want: 1},
		{name: "that_combat", ability: that, began: model.StepBegan{Step: model.StepBeginningOfCombat, Added: 2}, want: 1},
		{name: "another_combat", ability: that, began: model.StepBegan{Step: model.StepBeginningOfCombat, Added: 1}},
		{name: "no_combat_was_added", ability: none, began: model.StepBegan{Step: model.StepBeginningOfCombat}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := len(tt.ability.Triggers(view, model.Batch{Events: []model.Event{tt.began}})); got != tt.want {
				t.Errorf("triggered %d times, want %d", got, tt.want)
			}
		})
	}
}

// TestRule603_2_BecomingUntappedDuringYourUntapStepAsksTheStepAndTheTurn checks 603.2, the step and the turn being part of the trigger event: an untapping counts for "during your untap step" only in the untap step of
// your own turn.
func TestRule603_2_BecomingUntappedDuringYourUntapStepAsksTheStepAndTheTurn(t *testing.T) {
	t.Parallel()

	ability := model.Whenever(model.During(model.You(), model.StepUntap, model.BecomesUntapped(model.This())), model.Do(nothing))
	view := board{players: []model.PlayerID{0, 1}}
	for _, tt := range []struct {
		name   string
		step   model.Step
		active model.PlayerID
		want   int
	}{
		{name: "your_untap_step", step: model.StepUntap, active: 0, want: 1},
		{name: "an_opponents_untap_step", step: model.StepUntap, active: 1},
		{name: "your_upkeep", step: model.StepUpkeep, active: 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			untapped := model.Untapped{Object: 1, Step: tt.step, Active: tt.active}
			if got := len(ability.Triggers(view, model.Batch{Events: []model.Event{untapped}})); got != tt.want {
				t.Errorf("triggered %d times, want %d", got, tt.want)
			}
		})
	}
}

// TestRule603_2_AnAbilityAboutTheNthTimeInATurnCountsOnlyThatOne checks 603.2: the rank an event gives is part of the trigger event.
func TestRule603_2_AnAbilityAboutTheNthTimeInATurnCountsOnlyThatOne(t *testing.T) {
	t.Parallel()

	view := board{players: []model.PlayerID{0, 1}}
	secondDraw := model.Whenever(model.DrawsNthCard(model.You(), 2), model.Do(nothing))
	firstGain := model.Whenever(model.GainsLifeForTheFirstTime(model.You()), model.Do(nothing))
	firstAttack := model.Whenever(model.AttacksForTheFirstTime(model.This()), model.Do(nothing))
	firstTap := model.Whenever(model.BecomesTappedForTheFirstTime(model.This()), model.Do(nothing))
	for _, tt := range []struct {
		name    string
		ability model.TriggeredAbility
		event   model.Event
		want    int
	}{
		{name: "the_second_card_drawn", ability: secondDraw, event: model.Drawn{Player: 0, Nth: 2}, want: 1},
		{name: "the_first_card_drawn", ability: secondDraw, event: model.Drawn{Player: 0, Nth: 1}},
		{name: "the_first_life_gain", ability: firstGain, event: model.GainedLife{Player: 0, Amount: 3, Nth: 1}, want: 1},
		{name: "a_second_life_gain", ability: firstGain, event: model.GainedLife{Player: 0, Amount: 3, Nth: 2}},
		{name: "the_first_attack", ability: firstAttack, event: model.AttackerDeclared{Attacker: 1, Attacked: model.RecipientPlayer(1), Nth: 1}, want: 1},
		{name: "a_second_attack", ability: firstAttack, event: model.AttackerDeclared{Attacker: 1, Attacked: model.RecipientPlayer(1), Nth: 2}},
		{name: "the_first_tap", ability: firstTap, event: model.Tapped{Object: 1, First: true}, want: 1},
		{name: "a_second_tap", ability: firstTap, event: model.Tapped{Object: 1}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := len(tt.ability.Triggers(view, model.Batch{Events: []model.Event{tt.event}})); got != tt.want {
				t.Errorf("triggered %d times, want %d", got, tt.want)
			}
		})
	}
}

// TestTheNthSpellOfATurnIsCountedAmongItsCastersSpells checks "your second spell each turn": the rank of a spell is among those its caster cast, another player's
// not counted.
func TestTheNthSpellOfATurnIsCountedAmongItsCastersSpells(t *testing.T) {
	t.Parallel()

	objects := map[model.ObjectID]model.Object{2: {Controller: 1}, 3: {Controller: 0}, 4: {Controller: 0}}
	first := model.Whenever(model.CastNth(model.You(), 1, model.ObjectFilter{}), model.Do(nothing))
	second := model.Whenever(model.CastNth(model.You(), 2, model.ObjectFilter{}), model.Do(nothing))
	for _, tt := range []struct {
		name          string
		cast          []model.ObjectID
		first, second int
	}{
		{name: "after_an_opponents_spell", cast: []model.ObjectID{2, 3}, first: 1},
		{name: "after_one_of_yours", cast: []model.ObjectID{4, 3}, second: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			view := casting{objects: objects, spells: tt.cast}
			events := model.Batch{Events: []model.Event{model.SpellCast{Spell: 3}}}
			if got := len(first.Triggers(view, events)); got != tt.first {
				t.Errorf("first spell triggered %d times, want %d", got, tt.first)
			}
			if got := len(second.Triggers(view, events)); got != tt.second {
				t.Errorf("second spell triggered %d times, want %d", got, tt.second)
			}
		})
	}
}

// TestRule122_7_TheNthCounterIsCrossedByThoseThatReachIt checks 122.7: several counters put at once cross the nth one, whatever the number they end at.
func TestRule122_7_TheNthCounterIsCrossedByThoseThatReachIt(t *testing.T) {
	t.Parallel()

	ability := model.Whenever(model.NthCounterPutOnThis(3, model.CounterKindPlusOnePlusOne), model.Do(nothing))
	view := board{}
	for _, tt := range []struct {
		name string
		put  model.CountersPut
		want int
	}{
		{name: "the_third", put: model.CountersPut{Object: 1, Kind: model.CounterKindPlusOnePlusOne, Had: 2, Has: 3}, want: 1},
		{name: "past_the_third", put: model.CountersPut{Object: 1, Kind: model.CounterKindPlusOnePlusOne, Had: 1, Has: 4}, want: 1},
		{name: "short_of_it", put: model.CountersPut{Object: 1, Kind: model.CounterKindPlusOnePlusOne, Had: 0, Has: 2}},
		{name: "beyond_it_already", put: model.CountersPut{Object: 1, Kind: model.CounterKindPlusOnePlusOne, Had: 3, Has: 4}},
		{name: "on_another_object", put: model.CountersPut{Object: 2, Kind: model.CounterKindPlusOnePlusOne, Had: 2, Has: 3}},
		{name: "of_another_kind", put: model.CountersPut{Object: 1, Kind: model.CounterKindMinusOneMinusOne, Had: 2, Has: 3}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := len(ability.Triggers(view, model.Batch{Events: []model.Event{tt.put}})); got != tt.want {
				t.Errorf("triggered %d times, want %d", got, tt.want)
			}
		})
	}
}

// TestRule603_2_AnEventWordingTriggersForWhatItNamesAndNothingElse checks 603.2: an ability triggers for a game event that matches its trigger event, by the player,
// the object or the kind of counter the wording names.
func TestRule603_2_AnEventWordingTriggersForWhatItNamesAndNothingElse(t *testing.T) {
	t.Parallel()

	creature := model.NewTypeSet(model.CardTypeCreature)
	view := board{players: []model.PlayerID{0, 1}, objects: map[model.ObjectID]model.Object{2: {Types: creature}}}
	you, this := model.You(), model.This()
	for _, tt := range []struct {
		name    string
		ability model.TriggeredAbility
		named   model.Event
		others  []model.Event // each differs from named by one thing the wording names
	}{
		{name: "transforms", ability: model.Whenever(model.Transforms(this), model.Do(nothing)),
			named: model.Transformed{Object: 1}, others: []model.Event{model.Transformed{Object: 2}}},
		{name: "becomes_tapped", ability: model.Whenever(model.BecomesTapped(this), model.Do(nothing)),
			named: model.Tapped{Object: 1}, others: []model.Event{model.Tapped{Object: 2}}},
		{name: "becomes_untapped", ability: model.Whenever(model.BecomesUntapped(this), model.Do(nothing)),
			named: model.Untapped{Object: 1}, others: []model.Event{model.Untapped{Object: 2}}},
		{name: "connives", ability: model.Whenever(model.Connives(this), model.Do(nothing)),
			named: model.Connived{Object: 1}, others: []model.Event{model.Connived{Object: 2}}},
		{name: "attacks_and_isnt_blocked", ability: model.Whenever(model.AttacksAndIsntBlocked(this), model.Do(nothing)),
			named: model.BecameUnblocked{Attacker: 1}, others: []model.Event{model.BecameUnblocked{Attacker: 2}}},
		{name: "blocks", ability: model.Whenever(model.Blocks(this, model.A(model.ObjectFilter{Types: creature})), model.Do(nothing)),
			named:  model.BlockerDeclared{Blocker: 1, Attacker: 2},
			others: []model.Event{model.BlockerDeclared{Blocker: 2, Attacker: 2}, model.BlockerDeclared{Blocker: 1, Attacker: 3}}},
		{name: "proliferate", ability: model.Whenever(model.Proliferate(you), model.Do(nothing)),
			named: model.Proliferated{Player: 0}, others: []model.Event{model.Proliferated{Player: 1}}},
		{name: "scry", ability: model.Whenever(model.Scry(you), model.Do(nothing)),
			named: model.Scried{Player: 0}, others: []model.Event{model.Scried{Player: 1}}},
		{name: "surveil", ability: model.Whenever(model.Surveil(you), model.Do(nothing)),
			named: model.Surveilled{Player: 0}, others: []model.Event{model.Surveilled{Player: 1}}},
		{name: "gains_life", ability: model.Whenever(model.GainsLife(you), model.Do(nothing)),
			named: model.GainedLife{Player: 0, Amount: 1}, others: []model.Event{model.GainedLife{Player: 1, Amount: 1}}},
		{name: "loses_life", ability: model.Whenever(model.LosesLife(you), model.Do(nothing)),
			named: model.LostLife{Player: 0, Amount: 1}, others: []model.Event{model.LostLife{Player: 1, Amount: 1}}},
		{name: "loses_the_game", ability: model.Whenever(model.LoseTheGame(model.AnOpponent()), model.Do(nothing)),
			named: model.PlayerLost{Player: 1}, others: []model.Event{model.PlayerLost{Player: 0}}},
		{name: "sacrifices", ability: model.Whenever(model.Sacrifices(you, this), model.Do(nothing)),
			named:  model.Sacrificed{Player: 0, Object: 1},
			others: []model.Event{model.Sacrificed{Player: 1, Object: 1}, model.Sacrificed{Player: 0, Object: 2}}},
		{name: "creates", ability: model.Whenever(model.Creates(you, this), model.Do(nothing)),
			named:  model.TokenCreated{Player: 0, Token: 1},
			others: []model.Event{model.TokenCreated{Player: 1, Token: 1}, model.TokenCreated{Player: 0, Token: 2}}},
		{name: "taps_for_mana", ability: model.Whenever(model.TapsForMana(you, this), model.Do(nothing)),
			named:  model.TappedForMana{Player: 0, Permanent: 1},
			others: []model.Event{model.TappedForMana{Player: 1, Permanent: 1}, model.TappedForMana{Player: 0, Permanent: 2}}},
		{name: "puts_counters", ability: model.Whenever(model.PutsCounters(you, model.CounterKindPlusOnePlusOne, this), model.Do(nothing)),
			named: model.CountersPut{Putter: 0, Object: 1, Kind: model.CounterKindPlusOnePlusOne},
			others: []model.Event{
				model.CountersPut{Putter: 1, Object: 1, Kind: model.CounterKindPlusOnePlusOne},
				model.CountersPut{Putter: 0, Object: 2, Kind: model.CounterKindPlusOnePlusOne},
				model.CountersPut{Putter: 0, Object: 1, Kind: model.CounterKindMinusOneMinusOne},
			}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := len(tt.ability.Triggers(view, model.Batch{Events: []model.Event{tt.named}})); got != 1 {
				t.Errorf("triggered %d times for what it names, want 1", got)
			}
			for _, other := range tt.others {
				if got := len(tt.ability.Triggers(view, model.Batch{Events: []model.Event{other}})); got != 0 {
					t.Errorf("triggered %d times for %+v, want 0", got, other)
				}
			}
		})
	}
}

// duringStep is a board in the step.
type duringStep struct {
	board

	step model.Step
}

func (d duringStep) Step() model.Step { return d.step }

// TestRule603_2_AConditionOnTheStepOrTheStateIsReadAsTheEventHappens checks 603.2: "during the declare attackers step" and "while you have more than 10 life" are
// parts of the trigger event.
func TestRule603_2_AConditionOnTheStepOrTheStateIsReadAsTheEventHappens(t *testing.T) {
	t.Parallel()

	enters := model.Enters(model.This())
	during := model.Whenever(model.DuringStep(model.StepDeclareAttackers, enters), model.Do(nothing))
	while := model.Whenever(model.While(func(v model.View) bool { return v.Life(v.You()) > 10 }, enters), model.Do(nothing))
	for _, tt := range []struct {
		name    string
		ability model.TriggeredAbility
		step    model.Step
		life    int
		want    int
	}{
		{name: "during_the_step", ability: during, step: model.StepDeclareAttackers, want: 1},
		{name: "during_another_step", ability: during, step: model.StepDeclareBlockers},
		{name: "while_the_state_holds", ability: while, life: 11, want: 1},
		{name: "while_the_state_doesnt_hold", ability: while, life: 10},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			view := duringStep{life: map[model.PlayerID]int{0: tt.life}, step: tt.step}
			entered := model.EnteredZone{Object: 1, To: model.ZoneBattlefield}
			if got := len(tt.ability.Triggers(view, model.Batch{Events: []model.Event{entered}})); got != tt.want {
				t.Errorf("triggered %d times, want %d", got, tt.want)
			}
		})
	}
}
