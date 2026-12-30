package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// wantCounters checks the +1/+1 counters of player 0's permanent of the name.
func wantCounters(t *testing.T, g *engine.Game, name string, want int) {
	t.Helper()

	if got := mustPermanentNamed(t, g, 0, name).Counters.Of(model.CounterKindPlusOnePlusOne); got != want {
		t.Errorf("%s has %d +1/+1 counters, want %d", name, got, want)
	}
}

// TestGiadaGivesAnAngelACounterForEachAngelYouAlreadyControl checks "Each other Angel you control enters with an additional +1/+1 counter on it for each
// Angel you already control.": Giada included, not an opponent's Angel.
func TestGiadaGivesAnAngelACounterForEachAngelYouAlreadyControl(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Dazzling Angel"},
		with(theirs("Serra Angel"), "Giada, Font of Hope", "Segovian Angel", "Grizzly Bears", "Plains", "Plains", "Plains")...))

	mustCastAndResolve(t, g, "Dazzling Angel")

	wantCounters(t, g, "Dazzling Angel", 2)
}

// TestGiadaGivesNothingToHerselfACreatureThatIsNoAngelNorAnOpponentsAngel checks "other", "Angel" and "you control".
func TestGiadaGivesNothingToHerselfACreatureThatIsNoAngelNorAnOpponentsAngel(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Giada, Font of Hope"}, permanentsNamed("Segovian Angel", "Plains", "Plains")...))
	mustCastAndResolve(t, g, "Giada, Font of Hope")
	wantCounters(t, g, "Giada, Font of Hope", 0)

	g = mustGameAt(t, mainPhase([]string{"Grizzly Bears"}, permanentsNamed("Giada, Font of Hope", "Forest", "Forest")...))
	mustCastAndResolve(t, g, "Grizzly Bears")
	wantCounters(t, g, "Grizzly Bears", 0)

	g = mustGameAt(t, opponentsTurn("Segovian Angel", []string{"Plains"}, "Giada, Font of Hope"))
	mustOpponentCastAndResolve(t, g)
	if got := mustPermanentNamed(t, g, 1, "Segovian Angel").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("the opponent's Angel has %d +1/+1 counters, want none", got)
	}
}

// TestGiadasManaCastsAngelSpellsAlone checks "{T}: Add {W}. Spend this mana only to cast an Angel spell.": not another spell, nor an Angel's ability.
func TestGiadasManaCastsAngelSpellsAlone(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Segovian Angel"}, permanentsNamed("Giada, Font of Hope")...))
	mustCastAndResolve(t, g, "Segovian Angel")
	wantCounters(t, g, "Segovian Angel", 1)

	g = mustGameAt(t, mainPhase([]string{"Swords to Plowshares"}, with(theirs("Serra Angel"), "Giada, Font of Hope")...))
	target := model.TargetObject(mustPermanentNamed(t, g, 1, "Serra Angel").ID)
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{target}}}); err == nil {
		t.Error("CastSpell(Swords to Plowshares) with Giada's mana returned no error, want one")
	}

	g = mustGameAt(t, mainPhase([]string{"Angel of the Ruins"}, permanentsNamed("Giada, Font of Hope", "Forest")...))
	if err := g.ActivateAbility(0, g.Hand(0)[0], 1, engine.CastChoices{}); err == nil {
		t.Error("ActivateAbility(plainscycling) with Giada's mana returned no error, want one")
	}
}

// TestGiadaGivesHerCountersBesidesThoseOfAnotherGiada checks "an additional +1/+1 counter": with a Colossal Clone Master copying Giada, each of the two
// gives an Angel one for each of the two Angels.
func TestGiadaGivesHerCountersBesidesThoseOfAnotherGiada(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Colossal Clone Master", "Segovian Angel"},
		permanentsNamed("Giada, Font of Hope", "Island", "Island", "Island", "Forest", "Forest", "Forest", "Plains")...)
	g := mustGameChoosingAt(t, copying{}, s)

	mustCastAndResolve(t, g, "Colossal Clone Master")
	mustCastAndResolve(t, g, "Segovian Angel")

	wantCounters(t, g, "Segovian Angel", 4)
}
