package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTestCardsAreChecked checks that a card a test puts into the game without the catalog is checked as the catalog's are,
// so that no test runs a card no catalog would hold.
func TestTestCardsAreChecked(t *testing.T) {
	t.Parallel()

	put := map[string]func(*engine.Game, engine.PlayerID, *model.OracleCard) engine.ObjectID{
		"hand":         engine.PutCardInHand,
		"battlefield":  engine.PutCardOntoBattlefield,
		"command_zone": engine.PutCommanderInCommandZone,
	}
	for name, put := range put {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGame(t, 2)
			malformed := model.Permanent(model.CopiableValues{Name: "Test Spell", Types: model.NewTypeSet(model.CardTypeInstant)})
			defer func() {
				if recover() == nil {
					t.Error("putting a malformed card into the game didn't panic, want a panic")
				}
			}()
			put(g, 0, malformed)
		})
	}
}
