package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCardsUnderAGrantReachingTheBattlefieldAloneAreComputedAlone checks that a static ability that grants one which reaches the battlefield alone (113.6, 613.1f), as Rune of Flight's,
// leaves the characteristics of a card of a hand or a graveyard computed without the permanents: no effect of theirs is asked what it indicates (#248).
func TestCardsUnderAGrantReachingTheBattlefieldAloneAreComputedAlone(t *testing.T) {
	t.Parallel()

	asked := 0
	counter := model.Permanent(model.CopiableValues{
		Name: "Probe", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Where: func(model.View, model.Object) bool { asked++; return false }}},
			Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1})}},
		}}},
		Oracle: "A probe that counts the objects it is asked about.",
	})
	cfg := engine.Config{Catalog: mustCatalog(t, counter), Checks: engine.Checks{Report: func(err error) { t.Error(err) }}} // no check, which would compute tables of its own
	g := mustStartAt(t, cfg, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Severed Legion"}, Graveyard: []string{"Severed Legion"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Grizzly Bears"}, {Card: "Rune of Flight", AttachedTo: 1}, {Card: "Probe"}},
	})
	mustObject(t, g, g.Permanents(0)[0]) // computes the table of the battlefield, which asks
	before := asked

	mustObject(t, g, g.Hand(0)[0])
	mustObject(t, g, g.Graveyard(0)[0])

	if asked != before {
		t.Errorf("reading a card of the hand and one of the graveyard asked the probe %d times, want none", asked-before)
	}
}

// TestRule613_1f_AGrantedStaticReachesTheZonesItsEffectIndicates checks 613.1f, 611.3a: the ability a permanent grants the Grizzly Bears applies to the creature cards of
// their controller's graveyard.
func TestRule613_1f_AGrantedStaticReachesTheZonesItsEffectIndicates(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, graveyardBoost())}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Graveyard: []string{"Severed Legion"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Grizzly Bears"}, {Card: "Probe"}},
	})

	if got := mustObject(t, g, g.Graveyard(0)[0]).Power; got != 3 {
		t.Errorf("the Severed Legion card's power = %d, want 3: 2, and +1/+1", got)
	}
}

// graveyardBoost is a probe: "Creatures you control have 'Creature cards in your graveyard get +1/+1.'" (613.1f, 113.6).
func graveyardBoost() *model.OracleCard {
	boost := model.Static{Effect: model.Continuous{
		Objects: model.Matching{Zones: model.NewZoneSet(model.ZoneGraveyard), Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}},
		Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
	}}
	return model.Permanent(model.CopiableValues{
		Name: "Probe", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}},
			Mods:    []model.Mod{model.GrantAbility{Ability: boost}},
		}}},
		Oracle: "Creatures you control have \"Creature cards in your graveyard get +1/+1.\"",
	})
}

// TestRule113_6b_AStaticGrantedToACardFunctionsWhereItSays checks 113.6b, 613.1f: a resolution's effect grants a creature card in a graveyard an ability that says it
// functions there, which applies to it.
func TestRule113_6b_AStaticGrantedToACardFunctionsWhereItSays(t *testing.T) {
	t.Parallel()

	there := model.Static{Zones: model.NewZoneSet(model.ZoneGraveyard), Effect: model.Continuous{
		Objects: model.Matching{Filter: model.ObjectFilter{This: true}},
		Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
	}}
	cards := model.Matching{Zones: model.NewZoneSet(model.ZoneGraveyard), Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}
	grant := model.Sorcery(model.CopiableValues{
		Name: "Probe", Types: model.NewTypeSet(model.CardTypeSorcery),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: cards, Mods: []model.Mod{model.GrantAbility{Ability: there}}})
		})}},
		Oracle: "Creature cards in graveyards gain \"As long as this card is in your graveyard, it gets +1/+1\" until end of turn.",
	})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, grant)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Probe"}, Graveyard: []string{"Severed Legion"}}, {Life: 20}},
	})
	legion := g.Graveyard(0)[0]

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Probe) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustObject(t, g, legion).Power; got != 3 {
		t.Errorf("the Severed Legion card's power = %d, want 3: 2, and +1/+1", got)
	}
}
