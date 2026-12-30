package engine_test

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule800_4a_APlayerWhoLeftSearchesNoLibrary checks 800.4a, 609.3: the library of a player who has left the game left with them, so a search of it finds nothing,
// in particular no card of another player's.
func TestRule800_4a_APlayerWhoLeftSearchesNoLibrary(t *testing.T) {
	t.Parallel()

	var found, foundByNobody []model.ObjectID
	var asked []choices.Choice
	chooser := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		asked = append(asked, c)
		return nil
	}}
	mustResolveWithoutPlayers(t, chooser, func(ctx model.Ctx) {
		found = ctx.Search(1, 1, model.ObjectFilter{})
		foundByNobody = ctx.Search(9, 1, model.ObjectFilter{}) // an ID no player has
	}, 1)

	if len(found) > 0 || len(foundByNobody) > 0 || slices.ContainsFunc(asked, func(c choices.Choice) bool { return c.Purpose.Action == model.ActionSearch }) {
		t.Errorf("Search(1) by a player who left found %v, Search(9) %v, choices asked %+v, want nothing found and no search", found, foundByNobody, asked)
	}
}

// TestRule800_4g_TheControllerChoosesWhoChoosesForAPlayerWhoLeft checks 800.4g: for each choice required of an opponent who has left the game, the controller chooses
// another opponent to make it.
func TestRule800_4g_TheControllerChoosesWhoChoosesForAPlayerWhoLeft(t *testing.T) {
	t.Parallel()

	var asked []question
	standIns := []int{1, 0} // player 3, then player 2
	chooser := asking(&asked, func(c choices.Choice) []int {
		switch {
		case c.Purpose.Action == model.ActionChoosePlayer:
			i := standIns[0]
			standIns = standIns[1:]
			return []int{i}
		case c.Options[0].Kind == choices.OptionKindColor:
			return []int{4}
		}
		return nil
	})
	var color model.Color
	var number int
	mustResolveWithoutPlayers(t, chooser, func(ctx model.Ctx) {
		color = ctx.ChooseColor(1, model.Purpose{})
		number = ctx.ChooseNumber(1, model.Purpose{}, 2, 3)
	}, 1)

	want := []question{
		{player: 0, action: model.ActionChoosePlayer, players: []model.PlayerID{2, 3}, options: 2},
		{player: 3, options: 5},
		{player: 0, action: model.ActionChoosePlayer, players: []model.PlayerID{2, 3}, options: 2},
		{player: 2, options: 2},
	}
	if diff := cmp.Diff(want, asked, cmp.AllowUnexported(question{})); diff != "" {
		t.Errorf("questions mismatch (-want +got):\n%s", diff)
	}
	if color != model.ColorGreen || number != 2 {
		t.Errorf("ChooseColor(1), ChooseNumber(1) = %v, %d, want %v, 2", color, number, model.ColorGreen)
	}
}

// TestRule800_4g_TheOneOpponentLeftChoosesForAnother checks 800.4g: with one other opponent in the game, the controller has no choice of who chooses.
func TestRule800_4g_TheOneOpponentLeftChoosesForAnother(t *testing.T) {
	t.Parallel()

	var asked []question
	var chosen []model.ObjectID
	mustResolveWithoutPlayers(t, asking(&asked, func(choices.Choice) []int { return nil }), func(ctx model.Ctx) {
		chosen = ctx.ChooseSome(1, model.Purpose{}, 1, 1, []model.ObjectID{1, 2})
	}, 1, 2)

	if diff := cmp.Diff([]question{{player: 3, options: 2}}, asked, cmp.AllowUnexported(question{})); diff != "" {
		t.Errorf("questions mismatch (-want +got):\n%s", diff)
	}
	if len(chosen) != 1 {
		t.Errorf("chosen = %v, want one object", chosen)
	}
}

// TestRule800_4g_NobodyChoosesWhoMakesAChoiceThatIsNone checks 800.4g, 609.3: with nothing to choose, no choice is required of the player who left,
// so the controller isn't asked who makes it.
func TestRule800_4g_NobodyChoosesWhoMakesAChoiceThatIsNone(t *testing.T) {
	t.Parallel()

	var asked []question
	mustResolveWithoutPlayers(t, asking(&asked, func(choices.Choice) []int { return nil }), func(ctx model.Ctx) {
		ctx.Choose(1, model.Purpose{}, nil)
	}, 1)

	if len(asked) != 0 {
		t.Errorf("questions = %+v, want none", asked)
	}
}

// TestRule800_4g_NobodyChoosesWhoMakesAChoiceWithOneOutcome checks 800.4g: with one object to choose and one to be chosen, nothing is left to the player who left,
// so the controller isn't asked who makes it.
func TestRule800_4g_NobodyChoosesWhoMakesAChoiceWithOneOutcome(t *testing.T) {
	t.Parallel()

	var asked []question
	var chosen []model.ObjectID
	mustResolveWithoutPlayers(t, asking(&asked, func(choices.Choice) []int { return nil }), func(ctx model.Ctx) {
		chosen = ctx.ChooseSome(1, model.Purpose{}, 1, 1, []model.ObjectID{1})
	}, 1)

	if len(asked) != 0 || !slices.Equal(chosen, []model.ObjectID{1}) {
		t.Errorf("questions = %+v, chosen %v, want none asked and object 1", asked, chosen)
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

// question is what a choice asks and of whom: the player it asks, what for and what it offers.
type question struct {
	player  model.PlayerID
	action  model.Action
	players []model.PlayerID // the players offered, if players are
	options int
}

// asking answers with what answer returns, nil being DefaultChooser's choice, and records the questions.
func asking(asked *[]question, answer func(c choices.Choice) []int) picker {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		q := question{player: c.Player, action: c.Purpose.Action, options: len(c.Options)}
		for _, o := range c.Options {
			if o.Kind == choices.OptionKindPlayer {
				q.players = append(q.players, o.Player)
			}
		}
		*asked = append(*asked, q)
		return answer(c)
	}}
}
