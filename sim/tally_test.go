package sim_test

// What a tally counts of a game, player by player (#608).

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
	"mtg-engine/sim"
)

// tallyAt starts the game at the start with its tally, which counts nothing of the cards the start puts in the hands.
func tallyAt(t *testing.T, s engine.Start) (*engine.Game, *sim.Tally) {
	t.Helper()

	tally := &sim.Tally{}
	cfg := engine.Config{
		Format: model.FormatNoCommander, Catalog: mustCatalog(t), Observer: tally,
		Checks: engine.Checks{Replay: true, Cards: true, Choices: true, RecomputeEvery: 1, Report: testReport(t)},
	}
	g, err := engine.NewGameAt(cfg, s)
	if err != nil {
		t.Fatalf("NewGameAt(%+v) returned unexpected error: %v", s, err)
	}
	return g, tally
}

// cast has player p cast the card of the name among their actions, the way the action casts it, with those choices.
func cast(t *testing.T, g *engine.Game, p model.PlayerID, name string, chosen engine.CastChoices) {
	t.Helper()

	for _, act := range g.Actions(p) {
		if o, _ := g.Object(act.Object); act.Kind == engine.ActionKindCast && o.Name == name && act.Payable && act.Way.Form == chosen.Way.Form {
			chosen.Proposal = act.Proposal
			if err := g.CastSpell(p, act.Object, chosen); err != nil {
				t.Fatalf("CastSpell(%d, %s) returned unexpected error: %v", p, name, err)
			}
			return
		}
	}
	t.Fatalf("Actions(%d) = %+v, want a cast of %s that is payable", p, g.Actions(p), name)
}

// resolve has the players pass until the stack is empty.
func resolve(t *testing.T, g *engine.Game) {
	t.Helper()

	for len(g.Stack()) > 0 {
		mustPass(t, g, g.WaitsOn().Player)
	}
}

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
		w := g.WaitsOn()
		switch {
		case !g.Waits() || g.Turn() > turn:
			t.Fatalf("turn %d, step %v, wait %+v, want the precombat main phase of turn %d", g.Turn(), g.Step(), w, turn)
		case w.Kind == engine.WaitKindAttackers:
			if err := g.DeclareAttackers(w.Player, nil); err != nil {
				t.Fatalf("DeclareAttackers() returned unexpected error: %v", err)
			}
		default:
			mustPass(t, g, w.Player)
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

// TestRule716_3b_ATallyCountsASpellCastAsItsCard checks 716.3b: Bonecrusher Giant is cast as Stomp on player 1's turn, and it is the Giant that was cast.
func TestRule716_3b_ATallyCountsASpellCastAsItsCard(t *testing.T) {
	t.Parallel()

	g, tally := tallyAt(t, engine.Start{
		Turn: 4, Active: 1, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20, Hand: []string{"Bonecrusher Giant"}}},
		Battlefield: owned(1, "Mountain", "Mountain"),
	})

	cast(t, g, 1, "Bonecrusher Giant", engine.CastChoices{Way: spellcast.Way{Form: model.FormAdventure}, Targets: [][]model.Target{{model.TargetPlayer(0)}}})

	cards := tally.Players(g)[1].Cards
	if got := cards["Bonecrusher Giant"].Cast; got != 1 || len(cards) != 1 {
		t.Errorf("player 1's cards = %+v, want Bonecrusher Giant cast once, and no other", cards)
	}
}

// TestRule707_12_ATallyDoesntCountTheCastOfACopy checks 707.12: Shiko's copy of Lightning Bolt is cast, and is no card.
func TestRule707_12_ATallyDoesntCountTheCastOfACopy(t *testing.T) {
	t.Parallel()

	g, tally := tallyAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Shiko, Paragon of the Way"}, Graveyard: []string{"Lightning Bolt"}},
			{Life: 20},
		},
		Battlefield: owned(0, "Island", "Mountain", "Plains", "Island", "Mountain"),
	})

	cast(t, g, 0, "Shiko, Paragon of the Way", engine.CastChoices{})
	resolve(t, g)

	if got := mustPlayer(t, g, 1).Life; got != 17 {
		t.Fatalf("player 1 has %d life, want 17: the copy of Lightning Bolt cast and resolved", got)
	}
	if got := tally.Players(g)[0].Cards["Lightning Bolt"].Cast; got != 0 {
		t.Errorf("Lightning Bolt cast %d times, want 0", got)
	}
}

// TestRule108_3_ATallyCreditsACastByAnotherPlayerToTheOwner checks 108.3: player 0 casts the Grizzly Bears player 1 owns, which Hostage Taker exiled.
func TestRule108_3_ATallyCreditsACastByAnotherPlayerToTheOwner(t *testing.T) {
	t.Parallel()

	g, tally := tallyAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Hostage Taker"}}, {Life: 20}},
		Battlefield: append(owned(0, "Island", "Swamp", "Swamp", "Swamp", "Forest", "Forest"), owned(1, "Grizzly Bears")...),
	})

	cast(t, g, 0, "Hostage Taker", engine.CastChoices{})
	resolve(t, g)
	cast(t, g, 0, "Grizzly Bears", engine.CastChoices{})

	players := tally.Players(g)
	if got := players[1].Cards["Grizzly Bears"]; got.Cast != 0 || got.CastByOthers != 1 {
		t.Errorf("player 1's Grizzly Bears = %+v, want one cast by another player", got)
	}
	if got, ok := players[0].Cards["Grizzly Bears"]; ok {
		t.Errorf("player 0's Grizzly Bears = %+v, want none", got)
	}
}

// TestRule800_4a_ATallyKeepsTheHandALoserHeld checks 800.4a: what player 1 held leaves the game with them as they concede, and was in their hand as they lost,
// seven cards of the eight they had on their turn, after they discarded one (514.1). Player 0, who is still in the game, holds the eight of theirs.
func TestRule800_4a_ATallyKeepsTheHandALoserHeld(t *testing.T) {
	t.Parallel()

	g, tally := newTalliedGame(t, opening{}, "Mountain", "Forest")
	passTo(t, g, 3)
	if err := g.Concede(1); err != nil {
		t.Fatalf("Concede(1) returned unexpected error: %v", err)
	}
	if got := g.Hand(1); len(got) != 0 {
		t.Fatalf("Hand(1) = %v, want it empty, as player 1 left", got)
	}

	players := tally.Players(g)
	for p, want := range []struct {
		name string
		held int
	}{{"Mountain", 8}, {"Forest", 7}} {
		if got := players[p].Cards[want.name].InHand; got != want.held {
			t.Errorf("player %d held %d %s, want %d", p, got, want.name, want.held)
		}
	}
}

// outcomes returns how the game ended for each player.
func outcomes(players []sim.PlayerTally) []sim.Outcome {
	ended := make([]sim.Outcome, len(players))
	for p := range players {
		ended[p] = players[p].Outcome
	}
	return ended
}

// TestRule104_2a_ATallyTellsTheWinnerAndTheirWinningTurn checks 104.2a: player 1 concedes on turn 4, the second turn of player 0, who wins on it.
// As the game is left before that, neither has lost.
func TestRule104_2a_ATallyTellsTheWinnerAndTheirWinningTurn(t *testing.T) {
	t.Parallel()

	g, tally := newTalliedGame(t, opening{}, "Mountain", "Forest")
	passTo(t, g, 4)
	left := []sim.Outcome{sim.OutcomeUnfinished, sim.OutcomeUnfinished}
	if got := outcomes(tally.Players(g)); !slices.Equal(got, left) {
		t.Errorf("outcomes of the game under way = %v, want %v", got, left)
	}
	if err := g.Concede(1); err != nil {
		t.Fatalf("Concede(1) returned unexpected error: %v", err)
	}

	players := tally.Players(g)
	if got, want := outcomes(players), []sim.Outcome{sim.OutcomeWon, sim.OutcomeLost}; !slices.Equal(got, want) {
		t.Errorf("outcomes = %v, want %v", got, want)
	}
	if got, want := players[0].WonOn, (sim.Turn{Own: 2, Game: 4}); got != want {
		t.Errorf("player 0 won on turn %+v, want %+v", got, want)
	}
	if got := players[1].WonOn; got != (sim.Turn{}) {
		t.Errorf("player 1 won on turn %+v, want none", got)
	}
}

// TestRule104_4a_ATallyTellsADrawFromTheLossesBeforeIt checks 104.4a: player 2 concedes, then Blood Tyrant has the two players left lose their last life at once,
// which is a draw between them; player 2 lost before it.
func TestRule104_4a_ATallyTellsADrawFromTheLossesBeforeIt(t *testing.T) {
	t.Parallel()

	g, tally := tallyAt(t, engine.Start{
		Turn: 4, Step: model.StepUpkeep,
		Players:     []engine.PlayerStart{{Life: 1}, {Life: 1}, {Life: 20}},
		Battlefield: owned(0, "Blood Tyrant"),
	})
	if err := g.Concede(2); err != nil {
		t.Fatalf("Concede(2) returned unexpected error: %v", err)
	}
	resolve(t, g)

	if _, won := g.Winner(); !g.IsOver() || won {
		t.Fatalf("IsOver() = %t, Winner() ok = %t, want a draw", g.IsOver(), won)
	}
	want := []sim.Outcome{sim.OutcomeDrawn, sim.OutcomeDrawn, sim.OutcomeLost}
	if got := outcomes(tally.Players(g)); !slices.Equal(got, want) {
		t.Errorf("outcomes = %v, want %v", got, want)
	}
}

// TestRule104_4c_ATallyTellsTheWinsAndDrawsOfAnEffect checks 104.2b and 104.4c: as its last omen counter is removed, Celestial Convergence has the player with the most life win,
// the others losing with them still in the game, or makes the game a draw between players tied for the most.
func TestRule104_4c_ATallyTellsTheWinsAndDrawsOfAnEffect(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		lives [2]int
		want  []sim.Outcome
	}{
		{name: "a winner", lives: [2]int{20, 10}, want: []sim.Outcome{sim.OutcomeWon, sim.OutcomeLost}},
		{name: "a draw", lives: [2]int{20, 20}, want: []sim.Outcome{sim.OutcomeDrawn, sim.OutcomeDrawn}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			convergence := owned(0, "Celestial Convergence")
			convergence[0].Counters = model.CountersOf(model.CounterKindOmen, 1)
			g, tally := tallyAt(t, engine.Start{
				Turn: 3, Step: model.StepUpkeep,
				Players:     []engine.PlayerStart{{Life: tc.lives[0]}, {Life: tc.lives[1]}},
				Battlefield: convergence,
			})
			resolve(t, g)

			if got := outcomes(tally.Players(g)); !slices.Equal(got, tc.want) {
				t.Errorf("outcomes = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestATallyTellsTheFirstTurnAPlayerCastACardInTheirOwnTurns is the unit of a turn decided for #608 (D2): the player's own turns first, then the game's.
// Player 0 casts Lightning Bolt on turn 5 and again on turn 6, player 1's, and Brainstorm for the first time.
func TestATallyTellsTheFirstTurnAPlayerCastACardInTheirOwnTurns(t *testing.T) {
	t.Parallel()

	g, tally := tallyAt(t, engine.Start{
		Turn: 5, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Lightning Bolt", "Lightning Bolt", "Brainstorm"}, Library: engine.NewLibrary("Forest", "Forest", "Forest")},
			{Life: 20, Hand: []string{"Lightning Bolt"}, Library: engine.NewLibrary("Forest", "Forest", "Forest")},
		},
		Battlefield: append(owned(0, "Mountain", "Mountain", "Island"), owned(1, "Mountain")...),
	})
	bolt := func(p, at model.PlayerID) {
		cast(t, g, p, "Lightning Bolt", engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(at)}}})
		resolve(t, g)
	}

	bolt(0, 1)
	passTo(t, g, 6)
	bolt(1, 0)
	mustPass(t, g, 1) // player 0 has priority in player 1's turn
	bolt(0, 1)
	mustPass(t, g, g.WaitsOn().Player)
	cast(t, g, 0, "Brainstorm", engine.CastChoices{})

	players := tally.Players(g)
	for _, tc := range []struct {
		player model.PlayerID
		card   string
		want   sim.Turn
	}{
		{0, "Lightning Bolt", sim.Turn{Own: 1, Game: 5}},
		{1, "Lightning Bolt", sim.Turn{Own: 1, Game: 6}},
		{0, "Brainstorm", sim.Turn{Own: 1, Game: 6}},
	} {
		if got := players[tc.player].Cards[tc.card].FirstCast; got != tc.want {
			t.Errorf("player %d first cast %s on turn %+v, want %+v", tc.player, tc.card, got, tc.want)
		}
	}
}
