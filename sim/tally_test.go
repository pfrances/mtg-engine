package sim_test

// What a tally counts of a game, player by player (#608).

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
	"mtg-engine/sim"
)

// newTalliedGame starts a two-player game without commanders, each library holding copies of one card, so that the hands are known whatever the seed, and returns it with its tally.
func newTalliedGame(t *testing.T, chooser engine.Chooser, libraries ...string) (*engine.Game, *sim.Tally) {
	t.Helper()

	tally := &sim.Tally{}
	decks := make([]engine.Deck, len(libraries))
	for p, name := range libraries {
		decks[p] = engine.Deck{Library: times(20, name)}
	}
	cfg := engine.Config{
		Format: model.FormatNoCommander, Catalog: mustCatalog(t), Chooser: chooser, Observer: tally,
		Checks: engine.Checks{Replay: true, Cards: true, Choices: true, RecomputeEvery: 1, Report: testReport(t)},
	}
	g, err := engine.NewGame(cfg, decks)
	if err != nil {
		t.Fatalf("NewGame() returned unexpected error: %v", err)
	}
	return g, tally
}

// passTo has the players pass priority until the turn of that number has its precombat main phase.
func passTo(t *testing.T, g *engine.Game, turn int) {
	t.Helper()

	for g.Turn() < turn || g.Step() != model.StepPrecombatMain {
		q, ok := g.Question()
		switch {
		case !ok || g.Turn() > turn:
			t.Fatalf("turn %d, step %v, question %+v, want the precombat main phase of turn %d", g.Turn(), g.Step(), q, turn)
		case q.Kind == engine.QuestionKindAttackers:
			if err := g.DeclareAttackers(q.Player, nil); err != nil {
				t.Fatalf("DeclareAttackers() returned unexpected error: %v", err)
			}
		default:
			g.PassPriority()
		}
	}
}

// opening makes the choices of the start of a game: the player of mulligans takes one, and each player begins with all the cards on the battlefield that allow it.
type opening struct {
	mulligans *model.PlayerID // who takes one mulligan, nil for none
	taken     *bool
}

func (o opening) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionMulligan {
		if o.mulligans != nil && *o.mulligans == c.Player && !*o.taken {
			*o.taken = true
			return []int{0}, true
		}
		return nil, true
	}
	if c.Purpose.Action == model.ActionBeginOnBattlefield {
		all := make([]int, len(c.Options))
		for i := range all {
			all[i] = i
		}
		return all, true
	}
	return engine.DefaultChooser{}.Choose(v, c)
}

// TestRule103_5_ATallyCountsTheKeptOpeningHandAndEachDrawAsDrawn checks 103.5 and 121.1: the player who takes a mulligan keeps six cards, the seven first drawn not counted,
// and each player draws one more card by turn 2 or 3, the starting player none in their first turn (103.8a).
func TestRule103_5_ATallyCountsTheKeptOpeningHandAndEachDrawAsDrawn(t *testing.T) {
	t.Parallel()

	mulligans := model.PlayerID(1)
	g, tally := newTalliedGame(t, opening{mulligans: &mulligans, taken: new(bool)}, "Mountain", "Forest")
	passTo(t, g, 3)

	players := tally.Players(g)
	for p, want := range []struct {
		name  string
		drawn int
	}{{"Mountain", 8}, {"Forest", 7}} {
		if got := players[p].Cards[want.name].Drawn; got != want.drawn {
			t.Errorf("player %d drew %s %d times, want %d", p, want.name, got, want.drawn)
		}
	}
}

// TestRule103_6a_ACardBegunOnTheBattlefieldCountsAsDrawn checks 103.6a: the seven Leylines of Sanctity of the opening hand are on the battlefield as the first step begins,
// and were drawn all the same.
func TestRule103_6a_ACardBegunOnTheBattlefieldCountsAsDrawn(t *testing.T) {
	t.Parallel()

	g, tally := newTalliedGame(t, opening{}, "Leyline of Sanctity", "Forest")

	if got := len(g.Permanents(0)); got != 7 {
		t.Fatalf("player 0 has %d permanents, want the seven Leylines", got)
	}
	if got := tally.Players(g)[0].Cards["Leyline of Sanctity"].Drawn; got != 7 {
		t.Errorf("player 0 drew Leyline of Sanctity %d times, want 7", got)
	}
}
