package engine_test

// Careful Study: "Draw two cards, then discard two cards." Mind Rot: "Target player discards two cards."
// Burning Inquiry: "Each player draws three cards, then discards three cards at random." Delirium Skeins: "Each player discards three cards."

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// discardStart is a game in player 0's main phase, where player 0 has the spell in hand before the other cards, and lands to cast it with.
func discardStart(spell string, hand, library, opponentHand, opponentLibrary []string) engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: append([]string{spell}, hand...), Library: library},
			{Life: 20, Hand: opponentHand, Library: opponentLibrary},
		},
		Battlefield: []engine.Permanent{{Card: "Island"}, {Card: "Swamp"}, {Card: "Swamp"}, {Card: "Mountain"}},
	}
}

// pickNamed is the pick of a [discardRecorder] that discards one card of each name.
func pickNamed(wanted ...string) func(g *engine.Game, c engine.Choice) []int {
	return func(g *engine.Game, c engine.Choice) []int {
		var chosen []int
		for _, name := range wanted {
			i := slices.IndexFunc(c.Options, func(o engine.Option) bool { return g.Name(o.Object) == name })
			chosen = append(chosen, i)
		}
		return chosen
	}
}

// mustCastDiscardSpell has player 0 cast the first card of their hand with the choices, and everyone pass until it has resolved.
func mustCastDiscardSpell(t *testing.T, g *engine.Game, choices engine.CastChoices) {
	t.Helper()

	if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
		t.Fatalf("CastSpell() returned unexpected error: %v", err)
	}
	resolveStack(t, g)
}

// sorted returns the names of the objects, sorted.
func sorted(g *engine.Game, ids []model.ObjectID) []string {
	out := names(g, ids)
	slices.Sort(out)
	return out
}

// TestRule701_9b_ThePlayerWhoDiscardsChoosesWhichCards checks 701.9a-b: the player told to discard chooses the cards, among all of their hand,
// and the cards go from it to their graveyard, whoever's spell it is.
func TestRule701_9b_ThePlayerWhoDiscardsChoosesWhichCards(t *testing.T) {
	t.Parallel()

	asked := new([]engine.Choice)
	g := mustStartAt(t, engine.Config{Chooser: discardRecorder{asked: asked, pick: pickNamed("Hill Giant", "Forest")}},
		discardStart("Mind Rot", nil, nil, []string{"Grizzly Bears", "Hill Giant", "Forest"}, nil))

	hand := g.Hand(1)

	mustCastDiscardSpell(t, g, engine.CastChoices{Targets: oneEach(model.Target{Player: 1})})

	if len(*asked) != 1 {
		t.Fatalf("%d discards were asked, want 1", len(*asked))
	}
	if c := (*asked)[0]; c.Player != 1 || c.Least != 2 || c.Most != 2 || !slices.Equal(c.Options, objectOptions(hand)) {
		t.Errorf("the discard asked was %+v, want player 1 choosing 2 of their 3 cards", c)
	}
	if got, want := sorted(g, g.Graveyard(1)), []string{"Forest", "Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
	if got, want := names(g, g.Hand(1)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Hand(1) = %q, want %q", got, want)
	}
}

// TestRule101_4_EachPlayerChoosesInAPNAPOrderBeforeAnyCardIsDiscarded checks 101.4, 608.2f: told to discard by Delirium Skeins, the active player chooses first, then
// the other, each asked about the spell while every card is still in hand; then all the cards are discarded.
func TestRule101_4_EachPlayerChoosesInAPNAPOrderBeforeAnyCardIsDiscarded(t *testing.T) {
	t.Parallel()

	held := []string{"Grizzly Bears", "Hill Giant", "Forest", "Island"}
	swamp := engine.Permanent{Card: "Swamp", Owner: 1, EnteredUnder: 1}
	asked := new([]engine.Choice)
	chooser := discardRecorder{asked: asked, during: func(g *engine.Game) {
		c := (*asked)[len(*asked)-1]
		if stack := g.Stack(); len(stack) != 1 || c.Object != stack[0] {
			t.Errorf("player %d is asked about object %d, want the spell on the stack %v", c.Player, c.Object, stack)
		}
		if len(g.Graveyard(0)) != 0 || len(g.Graveyard(1)) != 0 {
			t.Errorf("player %d is asked with graveyards %q and %q, want both empty", c.Player, names(g, g.Graveyard(0)), names(g, g.Graveyard(1)))
		}
	}}
	g := mustStartAt(t, engine.Config{Chooser: chooser}, engine.Start{
		Turn: 4, Active: 1, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: held},
			{Life: 20, Hand: append([]string{"Delirium Skeins"}, held...)},
		},
		Battlefield: []engine.Permanent{swamp, swamp, swamp},
	})

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(1, Delirium Skeins) returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	var players []model.PlayerID
	for _, c := range *asked {
		players = append(players, c.Player)
	}
	if want := []model.PlayerID{1, 0}; !slices.Equal(players, want) {
		t.Errorf("asked players %v, want %v", players, want)
	}
	for p, want := range []int{3, 4} {
		if got := len(g.Graveyard(model.PlayerID(p))); got != want {
			t.Errorf("Graveyard(%d) holds %d cards, want %d", p, got, want)
		}
	}
}

// TestRule609_3_APlayerWhoHoldsFewerCardsThanTheyAreToDiscardDiscardsThemAll checks 609.3, 701.9b: a player with one card, told to discard two,
// discards it, and one with none does nothing; neither is asked.
func TestRule609_3_APlayerWhoHoldsFewerCardsThanTheyAreToDiscardDiscardsThemAll(t *testing.T) {
	t.Parallel()

	for _, hand := range [][]string{{"Forest"}, nil} {
		asked := new([]engine.Choice)
		g := mustStartAt(t, engine.Config{Chooser: discardRecorder{asked: asked}}, discardStart("Mind Rot", nil, nil, hand, nil))

		mustCastDiscardSpell(t, g, engine.CastChoices{Targets: oneEach(model.Target{Player: 1})})

		if len(*asked) != 0 || len(g.Hand(1)) != 0 || !slices.Equal(names(g, g.Graveyard(1)), hand) {
			t.Errorf("holding %q: asked %v, Hand(1) = %q, Graveyard(1) = %q, want no question and the cards in the graveyard",
				hand, *asked, names(g, g.Hand(1)), names(g, g.Graveyard(1)))
		}
	}
}

// TestRule608_2c_ACardDrawnCanBeDiscardedByTheSameSpell checks 608.2c: Careful Study draws, then has its caster discard from the hand the draws made.
func TestRule608_2c_ACardDrawnCanBeDiscardedByTheSameSpell(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Chooser: discardRecorder{asked: new([]engine.Choice), pick: pickNamed("Hill Giant", "Grizzly Bears")}},
		discardStart("Careful Study", []string{"Grizzly Bears"}, []string{"Forest", "Hill Giant"}, nil, nil))

	mustCastDiscardSpell(t, g, engine.CastChoices{})

	if got, want := sorted(g, g.Graveyard(0)), []string{"Careful Study", "Grizzly Bears", "Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	if got, want := names(g, g.Hand(0)), []string{"Forest"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}

// TestRule701_9b_CardsDiscardedAtRandomAreChosenByNoPlayer checks 701.9b: each player discards three of their cards, none of them asked which;
// the games of different seeds discard different ones, and a game of one seed the same ones each time it is played.
func TestRule701_9b_CardsDiscardedAtRandomAreChosenByNoPlayer(t *testing.T) {
	t.Parallel()

	library := []string{"Grizzly Bears", "Hill Giant", "Forest"}
	held := []string{"Island", "Swamp", "Mountain"}
	discardsOf := func(seed uint64) []string {
		asked := new([]engine.Choice)
		g := mustStartAt(t, engine.Config{Seed: seed, Chooser: discardRecorder{asked: asked}}, discardStart("Burning Inquiry", held, library, held, library))
		mustCastDiscardSpell(t, g, engine.CastChoices{})
		if len(*asked) != 0 || len(g.Hand(0)) != 3 || len(g.Hand(1)) != 3 || len(g.Graveyard(0)) != 4 || len(g.Graveyard(1)) != 3 {
			t.Fatalf("seed %d: asked %v, hands of %d and %d cards, graveyards of %d and %d, want no question, 3, 3, 4 and 3",
				seed, *asked, len(g.Hand(0)), len(g.Hand(1)), len(g.Graveyard(0)), len(g.Graveyard(1)))
		}
		return append(sorted(g, g.Hand(0)), sorted(g, g.Hand(1))...)
	}

	different := false
	first := discardsOf(1)
	for seed := range uint64(8) {
		kept := discardsOf(seed)
		different = different || !slices.Equal(kept, first)
		if again := discardsOf(seed); !slices.Equal(again, kept) {
			t.Errorf("seed %d keeps %q, then %q", seed, kept, again)
		}
	}
	if !different {
		t.Errorf("eight seeds all keep %q", first)
	}
}
