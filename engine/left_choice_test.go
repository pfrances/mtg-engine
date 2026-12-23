package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule800_4a_APlayerWhoLeftSearchesNoLibrary checks 800.4a, 609.3: the library of a player who has left the game left with them, so a search of it finds nothing,
// in particular no card of another player's.
func TestRule800_4a_APlayerWhoLeftSearchesNoLibrary(t *testing.T) {
	t.Parallel()

	var found, foundByNobody bool
	var asked []engine.Choice
	chooser := picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		asked = append(asked, c)
		return nil
	}}
	mustResolveWithoutPlayers(t, chooser, func(ctx model.Ctx) {
		_, found = ctx.Search(1, model.ObjectFilter{})
		_, foundByNobody = ctx.Search(9, model.ObjectFilter{}) // an ID no player has
	}, 1)

	if found || foundByNobody || slices.ContainsFunc(asked, func(c engine.Choice) bool { return c.Purpose.Action == model.ActionSearch }) {
		t.Errorf("Search(1) by a player who left found %t, Search(9) %t, choices asked %+v, want nothing found and no search", found, foundByNobody, asked)
	}
}

// mustResolveWithoutPlayers has player 0 of a four-player game cast a sorcery that does what do does, the players given leaving as player 0 receives priority
// after casting it, and everyone else passing until it has resolved. Every other choice is the chooser's.
func mustResolveWithoutPlayers(t *testing.T, chooser engine.Chooser, do func(ctx model.Ctx), leaving ...model.PlayerID) {
	t.Helper()

	probe := model.Sorcery(model.CopiableValues{Name: "Probe", Types: model.NewTypeSet(model.CardTypeSorcery),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(do)}}})
	cfg := engine.Config{Catalog: mustCatalog(t, probe), Chooser: chooser}
	decks := make([]engine.Deck, 4)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island"}
	}
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	for _, p := range leaving {
		engine.SetLife(g, p, 0)
	}
	mustCastWith(t, g, 0, "Probe", engine.CastChoices{})
	for len(g.Stack()) > 0 {
		passRound(g)
	}
}
