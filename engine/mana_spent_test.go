package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule601_2h_ASpellReadsTheColorsOfTheManaSpentToCastIt checks 601.2h, 105.2: what counts is the color of each mana paid, for a symbol or for the generic part,
// once however much of it is paid, and colorless is no color (105.2c).
func TestRule601_2h_ASpellReadsTheColorsOfTheManaSpentToCastIt(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		mana []model.Color
		want int
	}{
		{"three colors", []model.Color{model.ColorBlack, model.ColorRed, model.ColorGreen}, 3},
		{"one color alone", []model.Color{model.ColorBlack, model.ColorBlack, model.ColorBlack}, 1},
		{"colorless for the generic part", []model.Color{model.ColorBlack, model.ColorColorless, model.ColorColorless}, 1},
		{"two colors for the generic part", []model.Color{model.ColorBlack, model.ColorBlack, model.ColorWhite}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustCopyGame(t, colorCounting())
			life := g.Life(0)

			mustCastWith(t, g, 0, "Count Colors", engine.CastChoices{}, tc.mana...)
			mustResolveStack(t, g)

			if got, want := g.Life(0), life+tc.want; got != want {
				t.Errorf("Life(0) = %d, want %d, 1 for each color of the mana spent", got, want)
			}
		})
	}
}

// TestRule707_10_ACopyOfASpellHadNoManaSpentToCastIt checks 707.10: the copy isn't cast, so no mana was spent on it.
func TestRule707_10_ACopyOfASpellHadNoManaSpentToCastIt(t *testing.T) {
	t.Parallel()

	g := mustCopyGame(t, colorCounting(), copyIt(func(model.Ctx, model.ObjectID) {}))
	life := g.Life(0)

	spell := mustCastWith(t, g, 0, "Count Colors", engine.CastChoices{}, model.ColorBlack, model.ColorRed, model.ColorGreen)
	mustCastWith(t, g, 0, "Copy It", engine.CastChoices{Targets: oneEach(model.TargetObject(spell))})
	mustResolveStack(t, g)

	if got, want := g.Life(0), life+3; got != want {
		t.Errorf("Life(0) = %d, want %d, the spell's 3 colors and the copy's none", got, want)
	}
}

// colorCounting is a spell for {2}{B} with "you gain 1 life for each color of mana spent to cast this spell".
func colorCounting() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Count Colors", ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlack: 1}}, Types: model.NewTypeSet(model.CardTypeInstant),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.GainLife(ctx.Object(ctx.Source()).ColorsSpent.Count(), ctx.You())
		})}},
	})
}
