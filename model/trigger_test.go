package model_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestRule113_2c_ATriggeredAbilityIsAParagraphOfItsOracleText checks 113.2c: a triggered ability's text is the paragraph of its face's Oracle text it names,
// copied from it with its modes (700.2), and a card is rejected whose ability names a paragraph that isn't there, or doesn't name one though the face has its Oracle text.
func TestRule113_2c_ATriggeredAbilityIsAParagraphOfItsOracleText(t *testing.T) {
	t.Parallel()

	const oracle = "Whenever you proliferate, draw a card." // Ezuri, Stalker of Spheres, second paragraph
	ability := model.Whenever(model.Proliferate(model.You()), model.Do(nothing))
	ezuri := func(oracle string, a model.TriggeredAbility) *model.OracleCard {
		return model.Permanent(model.CopiableValues{Name: "Ezuri, Stalker of Spheres", Types: model.NewTypeSet(model.CardTypeCreature), Oracle: oracle, Abilities: []model.Ability{a}})
	}
	full := "When Ezuri enters, you may pay {3}. If you do, proliferate twice.\n" + oracle

	card := ezuri(full, ability.Paragraph(2))
	if err := card.Check(); err != nil {
		t.Fatalf("Check() = %v, want nil", err)
	}
	if got := card.Front().Abilities[0].(model.TriggeredAbility).String(); got != oracle {
		t.Errorf("String() = %q, want %q", got, oracle)
	}
	modal := "Whenever you cast a spell, choose up to one —\n• Return target spell you don't control to its owner's hand.\n• Return target nonland permanent to its owner's hand." // Hullbreaker Horror
	if got := ezuri("Flash\n"+modal, ability.Paragraph(2)).Front().Abilities[0].(model.TriggeredAbility).String(); got != modal {
		t.Errorf("String() = %q, want %q: the modes are of the paragraph above them (700.2)", got, modal)
	}
	tests := []struct {
		name string
		card *model.OracleCard
	}{
		{name: "beyond_the_text", card: ezuri(full, ability.Paragraph(3))},
		{name: "before_the_first", card: ezuri(full, ability.Paragraph(0))},
		{name: "without_oracle_text", card: ezuri("", ability.Paragraph(1))},
		{name: "not_said", card: ezuri(full, ability)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := tt.card.Check(); err == nil {
				t.Error("Check() = nil, want an error")
			}
		})
	}
}

// battlefield is a view of player 0 in which every object is a creature player 0 controls.
type battlefield struct{ watching }

func (battlefield) Object(id model.ObjectID) model.Object {
	return model.Object{ID: id, Kind: model.ObjectKindPermanent, Types: model.NewTypeSet(model.CardTypeCreature)}
}

// TestRule603_8_AStateTriggerWithoutItsStateIsRejected checks 603.8: a card whose state trigger says no state isn't one.
func TestRule603_8_AStateTriggerWithoutItsStateIsRejected(t *testing.T) {
	t.Parallel()

	griffin := model.Permanent(model.CopiableValues{Name: "Tethered Griffin", Types: model.NewTypeSet(model.CardTypeCreature), Abilities: []model.Ability{
		model.Whenever(model.State(nil), model.Do(nothing)),
	}})

	if err := griffin.Check(); err == nil {
		t.Error("Check() = nil, want an error")
	}
}

// TestRule603_8_AStateTriggerWithTargetsOrModesIsRejected checks 603.3c-d, 603.8: a card whose state trigger has a target or modes isn't one the engine plays,
// as it would trigger again as long as none could be chosen for it.
func TestRule603_8_AStateTriggerWithTargetsOrModesIsRejected(t *testing.T) {
	t.Parallel()

	always := model.State(func(model.View) bool { return true })
	for name, effect := range map[string]model.Effect{
		"a target": model.On(model.TargetPermanent(model.ObjectFilter{}), func(model.Ctx, []model.ObjectID) {}),
		"modes":    model.Choose(1, 1, model.NewMode("Draw a card.", model.Do(nothing)), model.NewMode("Draw two cards.", model.Do(nothing))),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			card := model.Permanent(model.CopiableValues{Name: "Tethered Griffin", Types: model.NewTypeSet(model.CardTypeCreature), Abilities: []model.Ability{
				model.Whenever(always, effect),
			}})

			if err := card.Check(); err == nil {
				t.Error("Check() = nil, want an error")
			}
		})
	}
}

// TestRule603_8_AnAbilityThatTriggersOnAnyEventIsNoStateTrigger checks 603.8: an ability that triggers on an event, whichever it is, may have a target, as a state trigger may not.
func TestRule603_8_AnAbilityThatTriggersOnAnyEventIsNoStateTrigger(t *testing.T) {
	t.Parallel()

	anyEvent := model.Each(func(model.View, model.Event) bool { return true })
	card := model.Permanent(model.CopiableValues{Name: "Tethered Griffin", Types: model.NewTypeSet(model.CardTypeCreature), Abilities: []model.Ability{
		model.Whenever(anyEvent, model.On(model.TargetPermanent(model.ObjectFilter{}), func(model.Ctx, []model.ObjectID) {})),
	}})

	if err := card.Check(); err != nil {
		t.Errorf("Check() = %v, want nil", err)
	}
}

// TestRule400_7e_AnAbilityTriggeredByItsSourceLeavingItsZoneIsToldFromOthers checks 400.7e, 701.21a: an ability that dying or being sacrificed caused to trigger
// is one that triggered as its source left its zone, and not one that its source entering, or another object leaving, caused to.
func TestRule400_7e_AnAbilityTriggeredByItsSourceLeavingItsZoneIsToldFromOthers(t *testing.T) {
	t.Parallel()

	const source, other = 1, 2 // battlefield's source is object 1
	died := func(id model.ObjectID) model.Event {
		return model.LeftZone{Object: id, Became: 9, From: model.ZoneBattlefield, To: model.ZoneGraveyard}
	}
	creature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	tests := []struct {
		name    string
		ability model.TriggeredAbility
		event   model.Event
		want    bool
	}{
		{name: "it_dies", ability: model.Whenever(model.Dies(model.This()), model.Do(nothing)), event: died(source), want: true},
		{name: "it_is_sacrificed", ability: model.Whenever(model.Sacrifices(model.You(), model.This()), model.Do(nothing)), event: model.Sacrificed{Object: source}, want: true},
		{name: "it_enters", ability: model.Whenever(model.Enters(model.This()), model.Do(nothing)), event: model.EnteredZone{Object: source, To: model.ZoneBattlefield}},
		{name: "a_creature_dies", ability: model.Whenever(model.Dies(model.A(creature)), model.Do(nothing)), event: died(other)},
		{name: "a_creature_is_sacrificed", ability: model.Whenever(model.Sacrifices(model.You(), model.A(creature)), model.Do(nothing)), event: model.Sacrificed{Object: other}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			triggered := tt.ability.Triggers(battlefield{}, model.Batch{Events: []model.Event{tt.event}})

			if len(triggered) != 1 {
				t.Fatalf("len(Triggers()) = %d, want 1", len(triggered))
			}
			if got := triggered[0].SourceLeftItsZone(source); got != tt.want {
				t.Errorf("SourceLeftItsZone() = %t, want %t", got, tt.want)
			}
		})
	}
}

// TestRule603_2c_EachQuantifierOfEachPartOfAnEventTellsApartItsOccurrences checks 603.2c, 510.2, 120.1: of the same combat damage,
// each quantifier of what deals it and of what is dealt it, a player or a creature, makes its own occurrences: "a" one for each object or player it names,
// "one or more" one for all of them.
func TestRule603_2c_EachQuantifierOfEachPartOfAnEventTellsApartItsOccurrences(t *testing.T) {
	t.Parallel()

	creature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	damage := func(source model.ObjectID, to model.Recipient) model.Event {
		return model.DamageDealt{Source: source, Amount: 1, To: to, Combat: true}
	}
	batch := model.Batch{Events: []model.Event{
		damage(10, model.RecipientPlayer(1)), damage(11, model.RecipientPlayer(1)), damage(12, model.RecipientPlayer(2)),
		damage(13, model.RecipientObject(20)), damage(14, model.RecipientObject(20)), damage(14, model.RecipientObject(21)),
		model.DamageDealt{Source: 15, Amount: 1, To: model.RecipientPlayer(1)}, // not combat damage
	}}
	tests := []struct {
		name      string
		condition model.TriggerCondition[model.List[model.CombatDamage]]
		want      int
	}{
		{name: "a_creature_to_a_player", condition: model.DealCombatDamage(model.A(creature), model.APlayer()), want: 3},
		{name: "a_creature_to_one_or_more_players", condition: model.DealCombatDamage(model.A(creature), model.OneOrMorePlayers()), want: 3},
		{name: "one_or_more_to_a_player", condition: model.DealCombatDamage(model.OneOrMore(creature), model.APlayer()), want: 2},
		{name: "one_or_more_to_one_or_more_players", condition: model.DealCombatDamage(model.OneOrMore(creature), model.OneOrMorePlayers()), want: 1},
		{name: "one_or_more_to_an_opponent", condition: model.DealCombatDamage(model.OneOrMore(creature), model.AnOpponent()), want: 2},
		{name: "one_or_more_to_you", condition: model.DealCombatDamage(model.OneOrMore(creature), model.You())},
		{name: "a_creature_to_a_creature", condition: model.DealCombatDamage(model.A(creature), model.A(creature)), want: 3},
		{name: "one_or_more_to_a_creature", condition: model.DealCombatDamage(model.OneOrMore(creature), model.A(creature)), want: 2},
		{name: "one_or_more_to_one_or_more_creatures", condition: model.DealCombatDamage(model.OneOrMore(creature), model.OneOrMore(creature)), want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := len(model.Whenever(tt.condition, model.Do(nothing)).Triggers(battlefield{}, batch)); got != tt.want {
				t.Errorf("len(Triggers()) = %d, want %d", got, tt.want)
			}
		})
	}
}

// TestRule603_2c_OneOrMorePlayersCastTriggersOnce checks 603.2c, 601.2i: "whenever one or more players cast one or more spells" triggers once for the spells cast at once,
// "a spell" once for each of them, "a player" once for each player.
func TestRule603_2c_OneOrMorePlayersCastTriggersOnce(t *testing.T) {
	t.Parallel()

	batch := model.Batch{Events: []model.Event{model.SpellCast{Spell: 10}, model.SpellCast{Spell: 11}}}
	tests := []struct {
		name      string
		condition model.TriggerCondition[model.List[model.SpellCast]]
		want      int
	}{
		{name: "one_or_more_players_one_or_more_spells", condition: model.Cast(model.OneOrMorePlayers(), model.OneOrMore(model.ObjectFilter{})), want: 1},
		{name: "one_or_more_players_a_spell", condition: model.Cast(model.OneOrMorePlayers(), model.A(model.ObjectFilter{})), want: 2},
		{name: "a_player_one_or_more_spells", condition: model.Cast(model.APlayer(), model.OneOrMore(model.ObjectFilter{})), want: 1},
		{name: "an_opponent_a_spell", condition: model.Cast(model.AnOpponent(), model.A(model.ObjectFilter{}))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := len(model.Whenever(tt.condition, model.Do(nothing)).Triggers(battlefield{}, batch)); got != tt.want {
				t.Errorf("len(Triggers()) = %d, want %d", got, tt.want)
			}
		})
	}
}

// owned is a view of player 0 in which every object is a creature controlled by the player its ID ends with.
type owned struct{ watching }

func (owned) Object(id model.ObjectID) model.Object {
	return model.Object{ID: id, Kind: model.ObjectKindPermanent, Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.PlayerID(id % 10)}
}

// TestRule603_2c_OneOrMoreCreaturesAnOpponentControlsTriggersForEachOpponent checks 603.2c, 510.2: "whenever one or more creatures an opponent controls
// deal combat damage to you, that opponent [...]" (Norn's Decree) triggers once for each opponent whose creatures deal it, which it determines as it triggers:
// the player part of the objects splits occurrences as any part does, "an opponent" one for each, "one or more players" none.
func TestRule603_2c_OneOrMoreCreaturesAnOpponentControlsTriggersForEachOpponent(t *testing.T) {
	t.Parallel()

	damage := func(source model.ObjectID) model.Event {
		return model.DamageDealt{Source: source, Amount: 1, To: model.RecipientPlayer(0), Combat: true}
	}
	batch := model.Batch{Events: []model.Event{damage(11), damage(12), damage(21), damage(30)}}
	creature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	var controllers []model.PlayerID
	ability := model.WheneverThat(
		model.DealCombatDamage(model.OneOrMore(creature).ControlledBy(model.AnOpponent()), model.You()),
		func(dealt model.List[model.CombatDamage]) model.Effect {
			if d, ok := dealt.First(); ok {
				controllers = append(controllers, d.Controller)
			}
			return model.Do(nothing)
		})

	if got := len(ability.Triggers(owned{}, batch)); got != 2 {
		t.Fatalf("len(Triggers()) = %d, want 2: one for each opponent", got)
	}
	if want := []model.PlayerID{1, 2}; !slices.Equal(controllers, want) {
		t.Errorf("controllers = %v, want %v", controllers, want)
	}
	for name, test := range map[string]struct {
		condition model.TriggerCondition[model.List[model.CombatDamage]]
		want      int
	}{
		"one_or_more_players_control": {model.DealCombatDamage(model.OneOrMore(creature).ControlledBy(model.OneOrMorePlayers()), model.You()), 1},
		"you_control":                 {model.DealCombatDamage(model.OneOrMore(creature).ControlledBy(model.You()), model.You()), 1},
		"a_player_controls":           {model.DealCombatDamage(model.OneOrMore(creature).ControlledBy(model.APlayer()), model.You()), 3},
	} {
		if got := len(model.Whenever(test.condition, model.Do(nothing)).Triggers(owned{}, batch)); got != test.want {
			t.Errorf("%s: len(Triggers()) = %d, want %d", name, got, test.want)
		}
	}
}

// TestRule603_2c_ACreatureThatBlocksOrBecomesBlockedTriggersInTheOrderOfTheDeclarations checks 603.2c, 509.3: a creature of each side of a pair makes its own occurrence,
// and the occurrences are in the order of the declarations of blockers that make them.
func TestRule603_2c_ACreatureThatBlocksOrBecomesBlockedTriggersInTheOrderOfTheDeclarations(t *testing.T) {
	t.Parallel()

	creature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	ability := model.Whenever(model.BlocksOrBecomesBlocked(model.A(creature)), model.Do(nothing))
	batch := model.Batch{Events: []model.Event{model.BlockerDeclared{Blocker: 10, Attacker: 20}, model.BlockerDeclared{Blocker: 11, Attacker: 21}}}

	var got []int
	for _, triggering := range ability.Triggers(battlefield{}, batch) {
		got = append(got, triggering.First())
	}

	if want := []int{0, 0, 1, 1}; !slices.Equal(got, want) {
		t.Errorf("first events of the triggerings = %v, want %v", got, want)
	}
}

// TestRule603_2_AnAbilityOnADrawWaitsForNoOtherKindOfEvent checks 603.2: an ability that triggers on a draw and one that triggers on a discard can trigger on
// events of different kinds.
func TestRule603_2_AnAbilityOnADrawWaitsForNoOtherKindOfEvent(t *testing.T) {
	t.Parallel()

	draw := model.Whenever(model.Draws(model.You()), model.Do(nothing))
	discard := model.Whenever(model.Discards(model.You(), model.OneOrMore(model.ObjectFilter{})), model.Do(nothing))

	if shared := draw.Kinds() & discard.Kinds(); shared != 0 {
		t.Errorf("an ability on a draw and one on a discard share the event kinds %b", shared)
	}
}
