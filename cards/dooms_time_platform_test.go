package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const platform = "Doom's Time Platform"

// TestDoomsTimePlatformSuspendsACardOfYourGraveyard checks "Whenever you attack, exile target nonland card from your graveyard with two time counters on it. If it
// doesn't have suspend, it gains suspend.": the card gains the abilities of suspend in exile (702.62a), so it loses a time counter at each of your upkeeps and you
// may play it without paying its mana cost as the last is removed.
func TestDoomsTimePlatformSuspendsACardOfYourGraveyard(t *testing.T) {
	t.Parallel()

	library := []string{"Island", "Island", "Island", "Island"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Graveyard: []string{"Night's Whisper"}, Library: engine.NewLibrary(library...)},
			{Life: 20, Library: engine.NewLibrary(library...)},
		},
		Battlefield: []engine.Permanent{{Card: "Grizzly Bears"}, {Card: platform}},
	})
	mustAttackWithFirstAndResolve(t, g)

	exiled := g.Exile()
	if len(exiled) != 1 {
		t.Fatalf("Exile() = %q, want Night's Whisper", names(g, exiled))
	}
	card := mustObject(t, g, exiled[0])
	if !card.Keywords.Has(model.KeywordSuspend) || card.Counters.Of(model.CounterKindTime) != 2 {
		t.Fatalf("%s has keywords %v and %d time counters, want suspend and 2", card.Name, card.Keywords, card.Counters.Of(model.CounterKindTime))
	}

	mustPassTo(t, g, 5, model.StepUpkeep)
	mustResolveStack(t, g)
	if got := mustObject(t, g, exiled[0]).Counters.Of(model.CounterKindTime); got != 1 {
		t.Fatalf("time counters after your next upkeep = %d, want 1", got)
	}
	mustPassTo(t, g, 7, model.StepUpkeep)
	hand := len(g.Hand(0))
	mustResolveStack(t, g)

	if player, _ := g.Player(0); player.Life != 18 || len(g.Hand(0)) != hand+2 {
		t.Errorf("Player(0) has %d life and %d cards, want 18 and %d: Night's Whisper cast without paying", player.Life, len(g.Hand(0)), hand+2)
	}
}

// TestDoomsTimePlatformTargetsOnlyANonlandCardOfYourGraveyard checks "target nonland card from your graveyard".
func TestDoomsTimePlatformTargetsOnlyANonlandCardOfYourGraveyard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Graveyard: []string{"Island"}},
			{Life: 20, Graveyard: []string{"Night's Whisper"}},
		},
		Battlefield: []engine.Permanent{{Card: "Grizzly Bears"}, {Card: platform}},
	})
	mustAttackWithFirstAndResolve(t, g)

	if exiled := g.Exile(); len(exiled) != 0 {
		t.Errorf("Exile() = %q, want nothing", names(g, exiled))
	}
}
