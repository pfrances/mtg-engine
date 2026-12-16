package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule103_3_LibrariesAreShuffledFromTheSeed checks 103.3: each player's library is shuffled as the game starts,
// from the game's seed, so that the same seed shuffles the same way and another seed differently.
func TestRule103_3_LibrariesAreShuffledFromTheSeed(t *testing.T) {
	t.Parallel()

	library := []string{"Plains", "Island", "Swamp", "Mountain", "Forest", "Sol Ring", "Opt", "Ponder", "Mana Leak", "Hill Giant"}
	config := func(seed uint64) (engine.Config, []engine.Deck) {
		return engine.Config{Seed: seed}, []engine.Deck{{Library: library}, {Library: library}}
	}
	order := func(seed uint64) []string {
		cfg, decks := config(seed)
		g := mustNewGameFrom(t, cfg, decks)
		return names(g, g.Library(0))
	}

	first, again, other := order(1), order(1), order(2)

	if !slices.Equal(first, again) {
		t.Errorf("library order with seed 1 = %q, then %q, want the same", first, again)
	}
	if slices.Equal(first, other) {
		t.Errorf("library order with seeds 1 and 2 = %q for both, want different orders", first)
	}
	sorted, want := slices.Sorted(slices.Values(first)), slices.Sorted(slices.Values(library))
	if !slices.Equal(sorted, want) {
		t.Errorf("library cards = %q, want %q in some order", first, library)
	}
}

// TestRule103_3_EachPlayersDeckIsShuffled checks 103.3: each player's deck is shuffled into their own library, not the starting player's alone.
func TestRule103_3_EachPlayersDeckIsShuffled(t *testing.T) {
	t.Parallel()

	deck := distinctCards()
	g := mustNewGameFrom(t, engine.Config{}, slices.Repeat([]engine.Deck{{Library: deck}}, 3))

	for p := range engine.PlayerID(3) {
		library := names(g, g.Library(p))
		if slices.Equal(library, deck) {
			t.Errorf("player %d's library = %q, the order of their deck: it wasn't shuffled", p, library)
		}
		if !slices.Equal(sortedCopy(library), sortedCopy(deck)) {
			t.Errorf("player %d's library = %q, want the cards of their deck, %q", p, library, deck)
		}
	}
}

// TestCloneSharesNothingWithTheOriginal checks that what happens in a game's clone doesn't happen in the game.
func TestCloneSharesNothingWithTheOriginal(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t) // player 0 holds the Island they drew
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	clone := g.Clone()

	island := mustPlayIsland(t, clone)
	mustTapForMana(t, clone, 0, island)
	mustCastWithFloatingMana(t, clone, 0, "Opt")

	if got, want := permanentNames(g, 0), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) of the original = %q, want %q", got, want)
	}
	if got, want := names(g, g.Hand(0)), []string{"Island"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) of the original = %q, want %q", got, want)
	}
	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() of the original = %q, want empty", names(g, got))
	}
	if got, want := names(clone, clone.Stack()), []string{"Opt"}; !slices.Equal(got, want) {
		t.Errorf("Stack() of the clone = %q, want %q", got, want)
	}
	if got, want := permanentNames(clone, 0), []string{"Grizzly Bears", "Island"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) of the clone = %q, want %q", got, want)
	}
}

// TestCloneSharesNoZoneWithTheOriginal checks that what changes a command zone, a graveyard, exile or combat in a game doesn't change them in its clones, nor the other way around.
func TestCloneSharesNoZoneWithTheOriginal(t *testing.T) {
	t.Parallel()

	commander := func(name string) *model.OracleCard {
		return model.Permanent(model.CopiableValues{
			Name: name, Types: engine.NewTypeSet(engine.CardTypeCreature), Supertypes: engine.NewSupertypeSet(engine.SupertypeLegendary),
			Keywords: engine.NewKeywordSet(engine.KeywordFirstStrike), Power: 1, Toughness: 1,
		})
	}
	g := mustNewGameInMainPhase(t)
	first := engine.PutCommanderInCommandZone(g, 0, commander("First"))
	engine.PutCommanderInCommandZone(g, 0, commander("Second"))
	for range 2 {
		engine.PutInGraveyard(g, 0, "Grizzly Bears")
		engine.ExilePermanent(g, engine.PutOntoBattlefield(g, 0, "Grizzly Bears"))
	}
	clone := g.Clone()
	want := clone.Fingerprint()

	if err := g.CastCommander(0, first, engine.CastChoices{}); err != nil {
		t.Fatalf("CastCommander() returned unexpected error: %v", err)
	}
	engine.ReturnFromExile(g, g.Exile()[0])
	engine.ReturnToHand(g, g.Graveyard(0)[0])
	passAll(g)
	if got := clone.Fingerprint(); got != want {
		t.Errorf("clone became\n%s, want it as it was:\n%s", got, want)
	}

	striker := g.Permanents(0)[1]
	engine.PutCounters(g, striker, engine.CounterKindPlusOnePlusOne, 1)
	mustPassUntil(t, g, 5, engine.StepPrecombatMain)
	mustAttackUnblocked(t, g, engine.Attack{Attacker: striker, Defender: 1})
	mustDealCombatDamage(t, g) // the first combat damage step
	striking := g.Clone()
	want = striking.Fingerprint()
	mustPassUntil(t, g, 6, engine.StepDraw)
	if got := striking.Fingerprint(); got != want {
		t.Errorf("clone made in combat became\n%s, want it as it was:\n%s", got, want)
	}
	mustPassUntil(t, striking, 5, engine.StepPostcombatMain)
	if got := striking.Life(1); got != 38 {
		t.Errorf("Life(1) in the clone made in combat = %d, want 38: first strike deals damage once", got)
	}
}

// TestCloneKeepsTheLastKnownInformationOfItsOwn checks 608.2h: what a permanent was as it left the battlefield, kept as its last known information, is a game's own, so that
// a clone's permanent leaving afterwards doesn't overwrite it. The game exiles a Hill Giant before it is cloned, so that it has room left for what leaves next;
// then it exiles its Grizzly Bears and the clone its Llanowar Elves.
func TestCloneKeepsTheLastKnownInformationOfItsOwn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.ExilePermanent(g, engine.PutOntoBattlefield(g, 0, "Hill Giant"))
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	elves := engine.PutOntoBattlefield(g, 0, "Llanowar Elves")
	clone := g.Clone()

	engine.ExilePermanent(g, bears)
	engine.ExilePermanent(clone, elves)

	if got := g.Name(bears); got != "Grizzly Bears" {
		t.Errorf("Name(the exiled Grizzly Bears) = %q in the game, want %q, as it last existed", got, "Grizzly Bears")
	}
	if got := clone.Name(elves); got != "Llanowar Elves" {
		t.Errorf("Name(the exiled Llanowar Elves) = %q in the clone, want %q, as it last existed", got, "Llanowar Elves")
	}
}

// TestCloneKeepsTheDesignationsOfItsOwn checks #103, #123: what ends a designation in a game doesn't end it in its clones. The list of designations is copied by hand, as every zone is, and it ends
// by closing up over the entries that end, so a clone that shared it with its original would see them move. In a game of three players, player 1's Grenzo, Havoc Raiser goads player 0's Hill Giant
// and player 2's goads player 1's, with player 1's Grenzo after it: the game is cloned, then the original reaches turn 5, where the goad of player 1 ends and that of player 2 moves up.
func TestCloneKeepsTheDesignationsOfItsOwn(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	x := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	y := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	first, second := engine.PutOntoBattlefield(g, 1, "Grenzo, Havoc Raiser"), engine.PutOntoBattlefield(g, 2, "Grenzo, Havoc Raiser")
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	attackWithGrenzo(t, g, first, 0)
	mustPassUntil(t, g, 3, engine.StepPrecombatMain)
	attackWithGrenzo(t, g, second, 1)
	if !g.IsGoaded(x) || !g.IsGoaded(y) {
		t.Fatalf("IsGoaded() = %t, %t after the two goads, want true, true", g.IsGoaded(x), g.IsGoaded(y))
	}
	clone := g.Clone()

	mustPassUntil(t, g, 5, engine.StepUpkeep)

	if g.IsGoaded(x) || !g.IsGoaded(y) {
		t.Fatalf("IsGoaded() of the original on turn 5 = %t, %t, want false, true: the goad of player 1 ended as their turn began", g.IsGoaded(x), g.IsGoaded(y))
	}
	if !clone.IsGoaded(x) || !clone.IsGoaded(y) {
		t.Errorf("IsGoaded() of the clone = %t, %t, want true, true: it was made before turn 5", clone.IsGoaded(x), clone.IsGoaded(y))
	}
}
