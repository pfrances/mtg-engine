package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// soullessOne is Soulless One, whose characteristic-defining ability (604.3a) reads the cards of every graveyard as the layers apply.
func soullessOne() *model.OracleCard {
	zombie := model.ObjectFilter{Subtypes: model.ListOf("Zombie")}
	return model.Permanent(model.CopiableValues{
		Name:     "Soulless One",
		ManaCost: model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorBlack: 1}},
		Types:    model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf("Zombie", "Avatar"),
		Abilities: []model.Ability{model.PowerAndToughnessEqualTo(func(v model.View) int {
			n := len(v.Permanents(zombie))
			for _, p := range v.Players() {
				n += len(v.Graveyard(p, zombie))
			}
			return n
		})},
		Oracle: "Soulless One's power and toughness are each equal to the number of Zombies on the battlefield plus the number of Zombie cards in all graveyards.",
	})
}

// soullessGame is a game with every check, with a Soulless One on the battlefield and the graveyards given.
func soullessGame(t *testing.T, graveyards ...[]string) *engine.Game {
	t.Helper()

	s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Battlefield: []engine.Permanent{{Card: "Soulless One"}}}
	for _, g := range graveyards {
		s.Players = append(s.Players, engine.PlayerStart{Life: 20, Graveyard: g})
	}
	return mustStartAt(t, engine.Config{Catalog: mustCatalog(t, soullessOne())}, s)
}

// TestRule604_3_CardsReadingOneAnotherInGraveyardsCountEachOther checks 604.3, 613.1: Soulless One's ability functions in graveyards too, where four cards of each
// player read one another, and the one on the battlefield reads them all.
func TestRule604_3_CardsReadingOneAnotherInGraveyardsCountEachOther(t *testing.T) {
	t.Parallel()

	four := []string{"Soulless One", "Soulless One", "Soulless One", "Soulless One"}
	g := soullessGame(t, four, four)

	for _, id := range []model.ObjectID{g.Permanents(0)[0], g.Graveyard(1)[0]} {
		if got := mustObject(t, g, id).Power; got != 9 {
			t.Errorf("Soulless One's power = %d, want 9: the permanent and the eight cards", got)
		}
	}
}
