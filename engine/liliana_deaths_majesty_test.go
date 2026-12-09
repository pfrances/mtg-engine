package engine_test

// Liliana, Death's Majesty: "+1: Create a 2/2 black Zombie creature token. Mill two cards.
// −3: Return target creature card from your graveyard to the battlefield. That creature is a black Zombie in addition to its other colors and types.
// −7: Destroy all non-Zombie creatures." (611.2e, 611.3c, 400.7)

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// Loyalty abilities of Liliana, Death's Majesty by index, in the order they are printed.
const (
	deathsMajestyPlusOne    = 0
	deathsMajestyMinusThree = 1
	deathsMajestyMinusSeven = 2
)

// mustActivateLiliana has player 0 activate the loyalty ability of Liliana, Death's Majesty with the targets, one for each instance of the word "target", and lets the stack resolve.
func mustActivateLiliana(t *testing.T, g *engine.Game, walker engine.ObjectID, ability int, targets ...engine.Target) {
	t.Helper()

	if err := g.ActivateAbility(0, walker, ability, engine.CastChoices{Targets: oneEach(targets...)}); err != nil {
		t.Fatalf("ActivateAbility(0, Liliana, %d) returned unexpected error: %v", ability, err)
	}
	resolveStack(t, g)
}

// mustReturnBearsWithLiliana starts a game of three players in which player 0, in their precombat main phase of turn 1, has Liliana, Death's Majesty with that much loyalty,
// returns the Grizzly Bears from their graveyard with its −3, and returns the game, Liliana and the Bears.
func mustReturnBearsWithLiliana(t *testing.T, loyalty int, before func(g *engine.Game)) (g *engine.Game, walker, bears engine.ObjectID) {
	t.Helper()

	g = newThreePlayerGame(t, nil)
	walker = putWalker(g, 0, "Liliana, Death's Majesty", loyalty)
	engine.PutInGraveyard(g, 0, "Grizzly Bears")
	card := g.Graveyard(0)[0]
	if before != nil {
		before(g)
	}
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)

	mustActivateLiliana(t, g, walker, deathsMajestyMinusThree, engine.TargetObject(card))

	i := slices.IndexFunc(g.Permanents(0), func(id engine.ObjectID) bool { return g.Name(id) == "Grizzly Bears" })
	if i < 0 {
		t.Fatalf("Permanents(0) = %q, want the Grizzly Bears returned by Liliana's −3", permanentNames(g, 0))
	}
	return g, walker, g.Permanents(0)[i]
}

// TestRule611_2e_LilianaDeathsMajestysCreatureIsAZombieAsItEnters checks 611.2e and 611.3c: the Grizzly Bears that Liliana's −3 returns is a Zombie Bear as it enters,
// so Champion of the Perished's "Whenever another Zombie you control enters" triggers on it, and the Champion is a 2/2.
func TestRule611_2e_LilianaDeathsMajestysCreatureIsAZombieAsItEnters(t *testing.T) {
	t.Parallel()

	var champion engine.ObjectID
	g, _, bears := mustReturnBearsWithLiliana(t, 5, func(g *engine.Game) { champion = engine.PutOntoBattlefield(g, 0, "Champion of the Perished") })

	if !engine.HasSubtype(g, bears, "Zombie") || !engine.HasSubtype(g, bears, "Bear") {
		t.Errorf("Grizzly Bears returned by Liliana's −3: Zombie %t, Bear %t, want both", engine.HasSubtype(g, bears, "Zombie"), engine.HasSubtype(g, bears, "Bear"))
	}
	if got := g.Counters(champion, engine.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("+1/+1 counters on Champion of the Perished = %d, want 1: the Bears entered as a Zombie", got)
	}
}

// TestRule400_7_LilianaDeathsMajestysCreatureIsNoZombieOnceItHasLeftTheBattlefield checks 400.7: the Zombie Bears that Liliana's −3 returned dies, and the card in the graveyard
// is a new object, which the effect isn't about: it is no Zombie, and no effect is left about either.
func TestRule400_7_LilianaDeathsMajestysCreatureIsNoZombieOnceItHasLeftTheBattlefield(t *testing.T) {
	t.Parallel()

	g, _, bears := mustReturnBearsWithLiliana(t, 5, nil)
	engine.PutIntoGraveyard(g, bears)

	card := g.Graveyard(0)[len(g.Graveyard(0))-1]
	if engine.HasSubtype(g, card, "Zombie") {
		t.Errorf("HasSubtype(Grizzly Bears in the graveyard, \"Zombie\") = true, want false")
	}
	if got := engine.EffectsAbout(g, bears); got != 0 {
		t.Errorf("EffectsAbout(Grizzly Bears on the battlefield) = %d once it has died, want 0", got)
	}
	if got := engine.EffectsAbout(g, card); got != 0 {
		t.Errorf("EffectsAbout(Grizzly Bears in the graveyard) = %d once it has died, want 0", got)
	}
}

// TestRule701_7a_LilianaDeathsMajestyPlusOneCreatesAZombieToken checks 701.7a: Liliana's +1 gives player 0 a 2/2 black Zombie token, and Liliana has 6 loyalty.
func TestRule701_7a_LilianaDeathsMajestyPlusOneCreatesAZombieToken(t *testing.T) {
	t.Parallel()

	g := newThreePlayerGame(t, nil)
	walker := putWalker(g, 0, "Liliana, Death's Majesty", 5)
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)

	mustActivateLiliana(t, g, walker, deathsMajestyPlusOne)

	i := slices.IndexFunc(g.Permanents(0), func(id engine.ObjectID) bool { return g.Name(id) == "Zombie Token" })
	if i < 0 {
		t.Fatalf("Permanents(0) = %q, want a Zombie token", permanentNames(g, 0))
	}
	token := g.Permanents(0)[i]
	wantPower(t, g, token, 2, 2, "the Zombie token")
	if !engine.HasSubtype(g, token, "Zombie") || engine.Colors(g, token) != model.NewColors(model.ColorBlack) {
		t.Errorf("Zombie token: Zombie %t, colors %v, want a black Zombie", engine.HasSubtype(g, token, "Zombie"), engine.Colors(g, token))
	}
	if got := g.Counters(walker, engine.CounterKindLoyalty); got != 6 {
		t.Errorf("loyalty counters on Liliana = %d, want 6", got)
	}
}

// TestRule701_17a_LilianaDeathsMajestyPlusOneMillsTwoCards checks 701.17a: Liliana's +1 puts two cards from the top of player 0's library into their graveyard.
func TestRule701_17a_LilianaDeathsMajestyPlusOneMillsTwoCards(t *testing.T) {
	t.Parallel()

	g := newThreePlayerGame(t, nil)
	walker := putWalker(g, 0, "Liliana, Death's Majesty", 5)
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	library, graveyard := g.LibrarySize(0), len(g.Graveyard(0))

	mustActivateLiliana(t, g, walker, deathsMajestyPlusOne)

	if got := library - g.LibrarySize(0); got != 2 {
		t.Errorf("cards milled from player 0's library = %d, want 2", got)
	}
	if got := len(g.Graveyard(0)) - graveyard; got != 2 {
		t.Errorf("cards put into player 0's graveyard = %d, want 2", got)
	}
}

// TestRule701_8a_LilianaDeathsMajestyMinusSevenDestroysAllNonZombieCreatures checks 701.8a, and Liliana's −7 and its ruling of 2017-04-18, "A creature that is a Zombie and has other types ... isn't a non-Zombie creature":
// in turn 1 Liliana's −3 returns the Grizzly Bears as a Zombie Bear; in turn 4 its −7 destroys player 1's Hill Giant and leaves the Bears and Champion of the Perished.
func TestRule701_8a_LilianaDeathsMajestyMinusSevenDestroysAllNonZombieCreatures(t *testing.T) {
	t.Parallel()

	var champion, giant engine.ObjectID
	g, walker, bears := mustReturnBearsWithLiliana(t, 10, func(g *engine.Game) {
		champion = engine.PutOntoBattlefield(g, 0, "Champion of the Perished")
		giant = engine.PutOntoBattlefield(g, 1, "Hill Giant")
	})
	mustPassUntil(t, g, 4, engine.StepPrecombatMain)

	mustActivateLiliana(t, g, walker, deathsMajestyMinusSeven)

	if !controls(g, 0, bears) || !controls(g, 0, champion) {
		t.Errorf("Permanents(0) = %q, want the Zombie Bears and Champion of the Perished left", permanentNames(g, 0))
	}
	if controls(g, 1, giant) {
		t.Errorf("Permanents(1) = %q, want the Hill Giant destroyed", permanentNames(g, 1))
	}
}

// TestRule115_1_LilianaDeathsMajestyCantReturnACreatureCardFromAnotherPlayersGraveyard checks 115.1 and 601.2c: "target creature card from your graveyard" can't be
// the Grizzly Bears in player 1's graveyard.
func TestRule115_1_LilianaDeathsMajestyCantReturnACreatureCardFromAnotherPlayersGraveyard(t *testing.T) {
	t.Parallel()

	g := newThreePlayerGame(t, nil)
	walker := putWalker(g, 0, "Liliana, Death's Majesty", 5)
	engine.PutInGraveyard(g, 1, "Grizzly Bears")
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)

	err := g.ActivateAbility(0, walker, deathsMajestyMinusThree, engine.CastChoices{Targets: oneEach(engine.TargetObject(g.Graveyard(1)[0]))})
	if !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("ActivateAbility(0, Liliana, −3) on a card of player 1's graveyard = %v, want %v", err, engine.ErrIllegalTarget)
	}
}

// TestRule611_2e_LilianaDeathsMajestyReturningChampionOfThePerishedDoesntCountItselfAsAnotherZombie checks 611.2e and the word "another" of Champion of the Perished's trigger:
// Liliana's −3 returns a second Champion of the Perished as a Zombie, which the first one on the battlefield counts, and the one that entered doesn't count itself.
func TestRule611_2e_LilianaDeathsMajestyReturningChampionOfThePerishedDoesntCountItselfAsAnotherZombie(t *testing.T) {
	t.Parallel()

	g := newThreePlayerGame(t, nil)
	walker := putWalker(g, 0, "Liliana, Death's Majesty", 5)
	first := engine.PutOntoBattlefield(g, 0, "Champion of the Perished")
	engine.PutInGraveyard(g, 0, "Champion of the Perished")
	card := g.Graveyard(0)[0]
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)

	mustActivateLiliana(t, g, walker, deathsMajestyMinusThree, engine.TargetObject(card))

	i := slices.IndexFunc(g.Permanents(0), func(id engine.ObjectID) bool { return g.Name(id) == "Champion of the Perished" && id != first })
	if i < 0 {
		t.Fatalf("Permanents(0) = %q, want a second Champion of the Perished returned by Liliana's −3", permanentNames(g, 0))
	}
	returned := g.Permanents(0)[i]
	if got := g.Counters(first, engine.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("+1/+1 counters on the first Champion of the Perished = %d, want 1: the returned one entered as a Zombie", got)
	}
	if got := g.Counters(returned, engine.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("+1/+1 counters on the returned Champion of the Perished = %d, want 0: it isn't another Zombie than itself", got)
	}
}
