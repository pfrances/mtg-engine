package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const zemo = "Helmut Zemo, Mastermind"

// TestHelmutZemoCastsAnInstantOrSorceryOfYourGraveyard checks "Whenever Helmut Zemo attacks, you may cast target instant or sorcery card with mana value less than
// or equal to his power from your graveyard. If that spell would be put into your graveyard, exile it instead. If you cast a spell this way, put a +1/+1 counter on
// Helmut Zemo.": the spell is cast as the ability resolves, its cost paid (608.2g).
func TestHelmutZemoCastsAnInstantOrSorceryOfYourGraveyard(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, slices.Concat(permanentsNamed(zemo), lands("Swamp", 2))...)
	s.Players[0].Graveyard = []string{"Night's Whisper"}
	g := mustGameAt(t, s)
	mustAttackWithFirstAndResolve(t, g)
	mustResolveStack(t, g)

	if player, _ := g.Player(0); player.Life != 18 || len(g.Hand(0)) != 2 {
		t.Errorf("Player(0) has %d life and %d cards, want 18 and 2: Night's Whisper resolved", player.Life, len(g.Hand(0)))
	}
	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Night's Whisper"}) {
		t.Errorf("Exile() = %q, want Night's Whisper exiled instead of put into the graveyard", got)
	}
	if got := mustPermanentNamed(t, g, 0, zemo).Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("+1/+1 counters on Helmut Zemo = %d, want 1", got)
	}
}

// TestHelmutZemoPutsNoCounterIfYouCantCastTheSpell checks "If you cast a spell this way".
func TestHelmutZemoPutsNoCounterIfYouCantCastTheSpell(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed(zemo)...)
	s.Players[0].Graveyard = []string{"Night's Whisper"}
	g := mustGameAt(t, s)
	mustAttackWithFirstAndResolve(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Night's Whisper"}) {
		t.Errorf("Graveyard(0) = %q, want Night's Whisper", got)
	}
	if got := mustPermanentNamed(t, g, 0, zemo).Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("+1/+1 counters on Helmut Zemo = %d, want none", got)
	}
}

// TestHelmutZemoTargetsOnlyWhatHisPowerAllowsInYourGraveyard checks "target instant or sorcery card with mana value less than or equal to his power from your
// graveyard": not a creature card, not a sorcery of a greater mana value, and not an opponent's card.
func TestHelmutZemoTargetsOnlyWhatHisPowerAllowsInYourGraveyard(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, slices.Concat(permanentsNamed(zemo), lands("Swamp", 6), lands("Forest", 2))...)
	s.Players[0].Graveyard = []string{"Grizzly Bears", "All Is Dust"}
	s.Players[1] = engine.PlayerStart{Life: 20, Graveyard: []string{"Night's Whisper"}, Library: engine.NewLibrary("Forest")}
	g := mustGameAt(t, s)
	mustAttackWithFirstAndResolve(t, g)
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 0, zemo).Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 || len(g.Graveyard(0)) != 2 || len(g.Graveyard(1)) != 1 {
		t.Errorf("Helmut Zemo has %d counters, the graveyards %q and %q, want nothing cast", got, names(g, g.Graveyard(0)), names(g, g.Graveyard(1)))
	}
}

// TestHelmutZemoCastsAnInstant checks "instant or sorcery card".
func TestHelmutZemoCastsAnInstant(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, slices.Concat(permanentsNamed(zemo), lands("Island", 1))...)
	s.Players[0].Graveyard = []string{"Opt"}
	s.Players[0].Library = engine.NewLibrary("Forest", "Forest")
	g := mustGameAt(t, s)
	mustAttackWithFirstAndResolve(t, g)
	mustResolveStack(t, g)

	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Opt"}) {
		t.Errorf("Exile() = %q, want Opt, cast and exiled", got)
	}
}
