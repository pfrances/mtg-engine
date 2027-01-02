package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const (
	tobias     = "Tobias Andrion"        // a legendary creature
	avacynHope = "Avacyn, Angel of Hope" // a legendary creature that gives indestructible to the other permanents of its controller
)

// keepChooser keeps the permanent *keep when the legend rule asks which one stays; the others of a choice are left to DefaultChooser.
func keepChooser(keep *model.ObjectID) picker {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionKeepLegendary {
			return nil
		}
		return indexes(c, *keep)
	}}
}

// TestRule704_5j_TheRestOfTwoLegendaryPermanentsWithTheSameNameGoToTheGraveyard checks 704.5j, 205.4d: a player who controls two legendary permanents with the same name
// keeps the one they choose, and the other is put into its owner's graveyard.
func TestRule704_5j_TheRestOfTwoLegendaryPermanentsWithTheSameNameGoToTheGraveyard(t *testing.T) {
	t.Parallel()

	var keep model.ObjectID
	g := mustNewGameInMainPhaseWith(t, keepChooser(&keep))
	first := engine.PutOntoBattlefield(g, 0, tobias)
	second := engine.PutOntoBattlefield(g, 0, tobias)
	keep = second

	passAll(t, g)

	if !controls(g, 0, second) || controls(g, 0, first) {
		t.Errorf("Permanents(0) = %v, want only the second Tobias Andrion, the one chosen", g.Permanents(0))
	}
	if got, want := names(g, g.Graveyard(0)), []string{tobias}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

// TestRule704_5j_TheChoiceIsTheirs checks 704.5j: the player chooses which one stays, so the first one can be the one put into the graveyard and the second can be kept,
// as well as the other way round.
func TestRule704_5j_TheChoiceIsTheirs(t *testing.T) {
	t.Parallel()

	var keep model.ObjectID
	g := mustNewGameInMainPhaseWith(t, keepChooser(&keep))
	first := engine.PutOntoBattlefield(g, 0, tobias)
	second := engine.PutOntoBattlefield(g, 0, tobias)
	keep = first

	passAll(t, g)

	if !controls(g, 0, first) || controls(g, 0, second) {
		t.Errorf("Permanents(0) = %v, want only the first Tobias Andrion, the one chosen", g.Permanents(0))
	}
}

// TestRule704_5j_AllOfThreeAreOneChoice checks 704.5j: of three legendary permanents with the same name, the player chooses one once, and the other two go to the graveyard.
func TestRule704_5j_AllOfThreeAreOneChoice(t *testing.T) {
	t.Parallel()

	var keep model.ObjectID
	asked := 0
	keeping := keepChooser(&keep)
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionKeepLegendary {
			asked++
		}
		return keeping.pick(v, c)
	}})
	first := engine.PutOntoBattlefield(g, 0, tobias)
	engine.Simultaneously(g, func() {
		engine.PutOntoBattlefield(g, 0, tobias)
		engine.PutOntoBattlefield(g, 0, tobias)
	})
	keep = first

	passAll(t, g)

	if got := g.Permanents(0); !slices.Equal(got, []model.ObjectID{first}) {
		t.Errorf("Permanents(0) = %v, want only %d, the one chosen", got, first)
	}
	if asked != 1 {
		t.Errorf("asked %d times which to keep, want once", asked)
	}
}

// TestRule704_5j_PermanentsOfDifferentPlayersStay checks 704.5j: the rule counts what one player controls, so two with the same name under two players both stay.
func TestRule704_5j_PermanentsOfDifferentPlayersStay(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mine := engine.PutOntoBattlefield(g, 0, tobias)
	theirs := engine.PutOntoBattlefield(g, 1, tobias)

	passAll(t, g)

	if !controls(g, 0, mine) || !controls(g, 1, theirs) {
		t.Errorf("Permanents = %v and %v, want a Tobias Andrion each", g.Permanents(0), g.Permanents(1))
	}
}

// TestRule704_5j_TheRestGoToTheirOwnersGraveyards checks 704.5j: the rest are put into their owners' graveyards, not their controller's.
func TestRule704_5j_TheRestGoToTheirOwnersGraveyards(t *testing.T) {
	t.Parallel()

	var keep model.ObjectID
	g := mustNewGameInMainPhaseWith(t, keepChooser(&keep))
	mine := engine.PutOntoBattlefield(g, 0, tobias)
	taken := engine.PutOntoBattlefieldOwnedBy(g, 1, 0, tobias)
	keep = mine

	passAll(t, g)

	if got, want := names(g, g.Graveyard(1)), []string{tobias}; !slices.Equal(got, want) || controls(g, 0, taken) {
		t.Errorf("Graveyard(1) = %q, want %q, the one player 1 owns and 0 controls", got, want)
	}
}

// TestRule704_5j_ACopyOfALegendaryPermanentIsSubjectToTheLegendRule checks 704.5j, 707.2, 707.9b: two Chameleons that entered as copies of a legendary creature are legendary
// permanents with the same name, Chameleon's, and one of them is put into the graveyard.
func TestRule704_5j_ACopyOfALegendaryPermanentIsSubjectToTheLegendRule(t *testing.T) {
	t.Parallel()

	var of model.ObjectID
	g := mustNewGameInMainPhaseWith(t, copyChooser(&of))
	of = engine.PutOntoBattlefield(g, 0, tobias)
	mustEnterChameleon(t, g)
	mustEnterChameleon(t, g)

	if got, want := names(g, g.Graveyard(0)), []string{chameleon}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	if got, want := len(g.Permanents(0)), 2; got != want {
		t.Errorf("len(Permanents(0)) = %d, want %d: Tobias Andrion and one Chameleon", got, want)
	}
}

// TestRule704_5j_ATokenAndACardWithTheSameNameAreSubjectToTheLegendRule checks 704.5j: a token is a legendary permanent too, and ceases to exist in the graveyard (704.5d).
func TestRule704_5j_ATokenAndACardWithTheSameNameAreSubjectToTheLegendRule(t *testing.T) {
	t.Parallel()

	var keep model.ObjectID
	g := mustNewGameInMainPhaseWith(t, keepChooser(&keep))
	card := engine.PutOntoBattlefield(g, 0, tobias)
	token := engine.PutTokenCopyOntoBattlefield(g, 0, tobias)
	keep = card

	passAll(t, g)

	if controls(g, 0, token) || !controls(g, 0, card) {
		t.Errorf("Permanents(0) = %v, want only the card, the one chosen", g.Permanents(0))
	}
}

// TestRule704_5j_IndestructiblePermanentsArePutIntoTheGraveyardNotDestroyed checks 704.5j, 701.8b, 702.12b: indestructible doesn't keep a permanent from being put into the graveyard:
// two Avacyn, Angel of Hope, each indestructible by itself and by the other, are still one too many.
func TestRule704_5j_IndestructiblePermanentsArePutIntoTheGraveyardNotDestroyed(t *testing.T) {
	t.Parallel()

	var keep model.ObjectID
	g := mustNewGameInMainPhaseWith(t, keepChooser(&keep))
	first := engine.PutOntoBattlefield(g, 0, avacynHope)
	second := engine.PutOntoBattlefield(g, 0, avacynHope)
	keep = first

	passAll(t, g)

	if !engine.HasKeyword(g, first, model.KeywordIndestructible) {
		t.Fatal("HasKeyword(indestructible) = false for the one kept, want it")
	}
	if controls(g, 0, second) || !controls(g, 0, first) {
		t.Errorf("Permanents(0) = %v, want only the first Avacyn, the one chosen", g.Permanents(0))
	}
	if got, want := names(g, g.Graveyard(0)), []string{avacynHope}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

// TestRule704_5j_OneIsKeptOfThree checks 704.5j: of three legendary permanents with the same name, the player keeps one and the other two are put into the graveyard.
func TestRule704_5j_OneIsKeptOfThree(t *testing.T) {
	t.Parallel()

	var keep model.ObjectID
	g := mustNewGameInMainPhaseWith(t, keepChooser(&keep))
	engine.PutOntoBattlefield(g, 0, tobias)
	middle := engine.PutOntoBattlefield(g, 0, tobias)
	engine.PutOntoBattlefield(g, 0, tobias)
	keep = middle

	passAll(t, g)

	if got, want := g.Permanents(0), []model.ObjectID{middle}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %v, want only %v, the one chosen", got, want)
	}
	if got, want := names(g, g.Graveyard(0)), []string{tobias, tobias}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

// TestRule704_5j_LegendaryPermanentsWithDifferentNamesStay checks 704.5j, 205.4d: the rule is about the same name, so two legendary permanents of one player with two names both stay.
func TestRule704_5j_LegendaryPermanentsWithDifferentNamesStay(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	one := engine.PutOntoBattlefield(g, 0, tobias)
	other := engine.PutOntoBattlefield(g, 0, "Lurrus of the Dream-Den")

	passAll(t, g)

	if !controls(g, 0, one) || !controls(g, 0, other) {
		t.Errorf("Permanents(0) = %v, want both legendary permanents", g.Permanents(0))
	}
}

// TestRule704_5j_PermanentsThatAreNotLegendaryStay checks 704.5j, 205.4d: only legendary permanents are subject to the rule, so two Grizzly Bears both stay.
func TestRule704_5j_PermanentsThatAreNotLegendaryStay(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	one := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	other := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	passAll(t, g)

	if !controls(g, 0, one) || !controls(g, 0, other) {
		t.Errorf("Permanents(0) = %v, want both Grizzly Bears", g.Permanents(0))
	}
}

// TestRule101_4_PlayersChooseWhichLegendToKeepInAPNAPOrder checks 101.4, 704.5j: in player 2's turn, player 2 chooses which of their two legendary permanents stays
// before player 0, who has priority.
func TestRule101_4_PlayersChooseWhichLegendToKeepInAPNAPOrder(t *testing.T) {
	t.Parallel()

	var asked []model.PlayerID
	g := newStockedGameWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionKeepLegendary {
			asked = append(asked, c.Player)
		}
		return nil
	}})
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	for _, p := range []model.PlayerID{0, 2} {
		engine.PutOntoBattlefield(g, p, tobias)
		engine.PutOntoBattlefield(g, p, tobias)
	}

	engine.PerformStateBasedActions(g)

	if want := []model.PlayerID{2, 0}; !slices.Equal(asked, want) {
		t.Errorf("players who chose the legend to keep = %v, want %v", asked, want)
	}
}

// TestRule101_4_APlayerMakesAllTheirStateBasedActionChoicesBeforeTheNextPlayer checks 101.4, 704.3, 704.5j, 903.9a: each player of a game has a commander exiled
// and two Tobias Andrion, so the state-based actions, one event, ask each about both. The active player, player 0, makes their two choices, then player 1.
func TestRule101_4_APlayerMakesAllTheirStateBasedActionChoicesBeforeTheNextPlayer(t *testing.T) {
	t.Parallel()

	var asked []model.PlayerID
	g := mustNewAtraxaGameInTurn1(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		asked = append(asked, c.Player)
		return nil
	}})
	for p := range model.PlayerID(2) {
		engine.ExilePermanent(g, engine.PutCommanderOntoBattlefield(g, p, p))
		engine.PutOntoBattlefield(g, p, tobias)
		engine.PutOntoBattlefield(g, p, tobias)
	}
	asked = nil

	engine.PerformStateBasedActions(g)

	if want := []model.PlayerID{0, 0, 1, 1}; !slices.Equal(asked, want) {
		t.Errorf("players who choose = %v, want %v", asked, want)
	}
}

// TestRule704_3_ALegendaryCreatureTheLegendRuleAndToughnessZeroBothPutIntoTheGraveyardGoesOnce checks 704.3, 704.5j, 704.5f: player 0 controls two Tobias Andrion (4/4),
// each with four -1/-1 counters, as the state-based actions are checked. Both have toughness 0, and the legend rule puts one of them into the graveyard too:
// that one is put into its owner's graveyard once, so the graveyard holds the two cards.
func TestRule704_3_ALegendaryCreatureTheLegendRuleAndToughnessZeroBothPutIntoTheGraveyardGoesOnce(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	for range 2 {
		engine.PutCounters(g, engine.PutOntoBattlefield(g, 0, tobias), model.CounterKindMinusOneMinusOne, 4)
	}

	engine.PerformStateBasedActions(g)

	if got, want := names(g, g.Graveyard(0)), []string{tobias, tobias}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}
