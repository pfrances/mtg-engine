package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// uginTheSpiritDragon is Ugin, the Spirit Dragon as far as a card in a graveyard shows: its types.
func uginTheSpiritDragon() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Ugin, the Spirit Dragon", ManaCost: model.ManaCost{Generic: 8}, Types: model.NewTypeSet(model.CardTypePlaneswalker),
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Subtypes: model.ListOf("Ugin"), Loyalty: 7,
	})
}

// cribSwap is Crib Swap as far as casting it shows: a kindred instant with changeling, so a Dragon spell that is no creature spell.
func cribSwap() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Crib Swap", ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorWhite: 1}},
		Types: model.NewTypeSet(model.CardTypeKindred, model.CardTypeInstant), Subtypes: model.ListOf("Shapeshifter"),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{This: true}},
				Mods:    []model.Mod{model.SetCreatureTypes{Types: model.Fixed(model.ListOf(model.CreatureTypes()...))}},
			}, CharacteristicDefining: true},
			model.SpellAbility{Effect: model.Do(func(model.Ctx) {})},
		},
	})
}

// TestHavenOfTheSpiritDragonAddsAnyColorForADragonCreatureSpellOnly checks "{T}: Add one mana of any color. Spend this mana only to cast a Dragon creature spell.".
func TestHavenOfTheSpiritDragonAddsAnyColorForADragonCreatureSpellOnly(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		card    string
		targets [][]model.Target
		want    error
	}{
		{name: "a_Dragon_creature_spell", card: "Rapacious Dragon"},
		{name: "another_creature_spell", card: "Hill Giant", want: engine.ErrNotEnoughMana},
		{name: "an_instant", card: "Lightning Bolt", targets: [][]model.Target{{model.TargetPlayer(1)}}, want: engine.ErrNotEnoughMana},
		{name: "a_Dragon_spell_that_is_no_creature_spell", card: "Crib Swap", want: engine.ErrNotEnoughMana},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			permanents := append(lands("Island", 4), engine.Permanent{Card: "Haven of the Spirit Dragon"})
			g := mustGameWith(t, mainPhase([]string{tc.card}, permanents...), cribSwap())

			err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: tc.targets})

			if !errors.Is(err, tc.want) {
				t.Errorf("CastSpell(0, %s) error = %v, want %v", tc.card, err, tc.want)
			}
		})
	}
}

// TestHavenOfTheSpiritDragonReturnsADragonCreatureOrUginCardFromYourGraveyard checks "{2}, {T}, Sacrifice this land: Return target Dragon creature card or Ugin
// planeswalker card from your graveyard to your hand.".
func TestHavenOfTheSpiritDragonReturnsADragonCreatureOrUginCardFromYourGraveyard(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		card string
	}{
		{name: "a_Dragon_creature_card", card: "Rapacious Dragon"},
		{name: "an_Ugin_planeswalker_card", card: "Ugin, the Spirit Dragon"},
		{name: "a_changeling", card: "Taurean Mauler"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase(nil, with(lands("Mountain", 2), "Haven of the Spirit Dragon")...)
			s.Players[0].Graveyard = []string{tc.card}
			g := mustGameWith(t, s, uginTheSpiritDragon())
			target := model.TargetObject(g.Graveyard(0)[0])

			mustActivateAndResolve(t, g, "Haven of the Spirit Dragon", 2, target)

			if got := names(g, g.Hand(0)); !slices.Equal(got, []string{tc.card}) {
				t.Errorf("Hand(0) = %q, want %q", got, tc.card)
			}
			if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Haven of the Spirit Dragon"}) {
				t.Errorf("Graveyard(0) = %q, want the sacrificed Haven", got)
			}
		})
	}
}

// TestHavenOfTheSpiritDragonCantReturnAnotherCard checks what "Dragon creature card or Ugin planeswalker card from your graveyard" leaves out.
func TestHavenOfTheSpiritDragonCantReturnAnotherCard(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		card  string
		owner model.PlayerID
	}{
		{name: "another_creature_card", card: "Hill Giant"},
		{name: "another_planeswalker_card", card: "Liliana, the Last Hope"},
		{name: "a_Dragon_card_in_an_opponents_graveyard", card: "Rapacious Dragon", owner: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase(nil, with(lands("Mountain", 2), "Haven of the Spirit Dragon")...)
			s.Players[tc.owner].Graveyard = []string{tc.card}
			g := mustGameAt(t, s)
			targets := [][]model.Target{{model.TargetObject(g.Graveyard(tc.owner)[0])}}

			err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, "Haven of the Spirit Dragon").ID, 2, engine.CastChoices{Targets: targets})

			if !errors.Is(err, engine.ErrIllegalTarget) {
				t.Errorf("ActivateAbility() error = %v, want %v", err, engine.ErrIllegalTarget)
			}
		})
	}
}
