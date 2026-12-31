package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDuplicantHasThePowerToughnessAndCreatureTypesOfTheCardItExiled checks "Imprint — When this creature enters, you may exile target nontoken creature." and
// "As long as a card exiled with this creature is a creature card, this creature has the power, toughness, and creature types of the last creature card exiled with it. It's still a Shapeshifter.".
func TestDuplicantHasThePowerToughnessAndCreatureTypesOfTheCardItExiled(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		chooser  engine.Chooser
		pt       model.PT
		subtypes []string
		exiled   []string
	}{
		{name: "exiled", pt: model.PT{Power: 2, Toughness: 2}, subtypes: []string{"Bear", "Shapeshifter"}, exiled: []string{"Grizzly Bears"}},
		{name: "declined", chooser: decliner{declined: []model.Action{model.ActionExile}}, pt: model.PT{Power: 2, Toughness: 4}, subtypes: []string{"Shapeshifter"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, tc.chooser, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Duplicant"}}, {Life: 20}},
				Battlefield: []engine.Permanent{
					{Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"},
					{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
				},
			})

			mustCastFromHandAndResolve(t, g)

			duplicant := mustPermanentNamed(t, g, 0, "Duplicant")
			if got := (model.PT{Power: duplicant.Power, Toughness: duplicant.Toughness}); got != tc.pt {
				t.Errorf("Duplicant's power and toughness = %v, want %v", got, tc.pt)
			}
			if got := subtypes(duplicant); !slices.Equal(got, tc.subtypes) {
				t.Errorf("Duplicant's subtypes = %q, want %q", got, tc.subtypes)
			}
			if got := names(g, g.Exile()); !slices.Equal(got, tc.exiled) {
				t.Errorf("Exile() = %q, want %q", got, tc.exiled)
			}
		})
	}
}

// TestDuplicantIsItselfAgainOnceTheCardItExiledLeavesExile checks "a card exiled with this creature": one shuffled from exile into a library is a new object, which Duplicant
// didn't exile (400.7, 607.2a).
func TestDuplicantIsItselfAgainOnceTheCardItExiledLeavesExile(t *testing.T) {
	t.Parallel()

	riftsweeper := model.Permanent(model.CopiableValues{
		Name: "Riftsweeper", ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorGreen: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Elf", "Shaman"), Power: 2, Toughness: 2,
		Oracle: "When this creature enters, choose target face-up exiled card. Its owner shuffles it into their library.",
		Abilities: []model.Ability{model.Whenever(model.Enters(model.This()), model.On(model.TargetCardIn(model.ZoneExile, model.ObjectFilter{}), func(ctx model.Ctx, cards []model.ObjectID) {
			for _, id := range cards {
				owner := ctx.Object(id).Owner
				ctx.PutIntoLibrary(model.LibraryPlacement{}, id)
				ctx.Shuffle(owner)
			}
		})).Paragraph(1)},
	})
	g := mustGameWith(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Duplicant", "Riftsweeper"}}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Forest"}, {Card: "Forest"},
			{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
		},
	}, riftsweeper)
	sweeper := g.Hand(0)[1]
	mustCastFromHandAndResolve(t, g)

	if err := g.CastSpell(0, sweeper, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Riftsweeper) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	duplicant := mustPermanentNamed(t, g, 0, "Duplicant")
	if got, want := (model.PT{Power: duplicant.Power, Toughness: duplicant.Toughness}), (model.PT{Power: 2, Toughness: 4}); got != want {
		t.Errorf("Duplicant's power and toughness = %v, want %v", got, want)
	}
	if got, want := subtypes(duplicant), []string{"Shapeshifter"}; !slices.Equal(got, want) {
		t.Errorf("Duplicant's subtypes = %q, want %q", got, want)
	}
}

// subtypes returns the subtypes of the object.
func subtypes(o engine.Object) []string {
	var out []string
	for s := range o.Subtypes.All {
		out = append(out, s)
	}
	return out
}
