package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestKangPrimeSuspendsTheFirstNonlandCardOfYourLibrary checks "Flying" and "Whenever Kang Prime enters or attacks, exile cards from the top of your library until you
// exile a nonland card. Put two time counters on that card. If it doesn't have suspend, it gains suspend.".
func TestKangPrimeSuspendsTheFirstNonlandCardOfYourLibrary(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Swamp", "Night's Whisper", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Kang Prime"}},
	})
	if kang := mustObject(t, g, g.Permanents(0)[0]); !kang.Keywords.Has(model.KeywordFlying) {
		t.Errorf("Kang Prime has keywords %v, want flying", kang.Keywords)
	}
	mustAttackWithFirstAndResolve(t, g)

	exiled := g.Exile()
	if got := names(g, exiled); !slices.Equal(got, []string{"Island", "Night's Whisper"}) {
		t.Fatalf("Exile() = %q, want the Island and Night's Whisper", got)
	}
	if land := mustObject(t, g, exiled[0]); land.Counters.Of(model.CounterKindTime) != 0 || land.Keywords.Has(model.KeywordSuspend) {
		t.Errorf("the Island has %d time counters and keywords %v, want neither", land.Counters.Of(model.CounterKindTime), land.Keywords)
	}
	if card := mustObject(t, g, exiled[1]); card.Counters.Of(model.CounterKindTime) != 2 || !card.Keywords.Has(model.KeywordSuspend) {
		t.Errorf("Night's Whisper has %d time counters and keywords %v, want 2 and suspend", card.Counters.Of(model.CounterKindTime), card.Keywords)
	}
}

// TestKangPrimeGivesNoSuspendToACardThatHasIt checks "If it doesn't have suspend, it gains suspend": Chronomantic Escape loses one time counter at your upkeep,
// not one for each of two upkeep abilities. It also triggers as Kang Prime enters.
func TestKangPrimeGivesNoSuspendToACardThatHasIt(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Kang Prime"}, Library: engine.NewLibrary("Swamp", "Swamp", "Chronomantic Escape")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
		},
		Battlefield: slices.Concat(lands("Island", 3), lands("Swamp", 2)),
	})
	mustCastFromHandAndResolve(t, g)
	mustPassTo(t, g, 5, model.StepUpkeep)
	mustResolveStack(t, g)

	exiled := g.Exile()
	if len(exiled) != 1 || mustObject(t, g, exiled[0]).Counters.Of(model.CounterKindTime) != 1 {
		t.Errorf("Exile() = %q, want Chronomantic Escape with 1 time counter", names(g, exiled))
	}
}
