package cards_test

import (
	"slices"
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

// TestDoomsTimePlatformSuspendedCreatureHasHasteUntilYouLoseControlOfIt checks that a creature spell cast with suspend gains haste until you lose control of
// the spell or the permanent it becomes (702.62a): it may attack the turn it is cast, and no longer has haste once an opponent controls it.
func TestDoomsTimePlatformSuspendedCreatureHasHasteUntilYouLoseControlOfIt(t *testing.T) {
	t.Parallel()

	library := []string{"Island", "Island", "Island", "Island", "Island"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Graveyard: []string{"Kurn, Son of Mogh"}, Library: engine.NewLibrary(library...)},
			{Life: 20, Hand: []string{"Control Magic"}, Library: engine.NewLibrary(library...)},
		},
		Battlefield: slices.Concat(
			[]engine.Permanent{{Card: "Grizzly Bears"}, {Card: platform}},
			slices.Repeat([]engine.Permanent{{Card: "Island", Owner: 1, EnteredUnder: 1}}, 4),
		),
	})
	mustAttackWithFirstAndResolve(t, g)
	mustPassTo(t, g, 7, model.StepUpkeep)
	mustResolveStack(t, g) // the last time counter is removed
	mustResolveStack(t, g) // Kurn, cast without paying its mana cost

	kurn := mustPermanentNamed(t, g, 0, "Kurn, Son of Mogh")
	if !kurn.Keywords.Has(model.KeywordHaste) {
		t.Fatalf("Kurn has keywords %v, want haste", kurn.Keywords)
	}
	mustPassTo(t, g, 7, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: kurn.ID, Defender: 1})

	mustPassTo(t, g, 8, model.StepPrecombatMain)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(kurn.ID)}}}); err != nil {
		t.Fatalf("CastSpell(1, Control Magic) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	if stolen := mustPermanentNamed(t, g, 1, "Kurn, Son of Mogh"); stolen.Keywords.Has(model.KeywordHaste) {
		t.Errorf("Kurn controlled by an opponent has keywords %v, want no haste", stolen.Keywords)
	}
}

// suspendedWithThePlatform exiles the card from seat's graveyard with Doom's Time Platform and passes to the upkeep that removes its last time counter, with that
// ability on the stack. The seat has also the card in hand and four Plains.
func suspendedWithThePlatform(t *testing.T, seat model.PlayerID, card string, hand ...string) *engine.Game {
	t.Helper()

	library := []string{"Island", "Island", "Island", "Island", "Island"}
	players := []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(library...)}, {Life: 20, Library: engine.NewLibrary(library...)}}
	players[seat].Graveyard = []string{card}
	players[seat].Hand = hand
	battlefield := slices.Concat([]engine.Permanent{{Card: "Grizzly Bears"}, {Card: platform}}, lands("Plains", 4))
	for i := range battlefield {
		battlefield[i].Owner, battlefield[i].EnteredUnder = seat, seat
	}
	turn := 3 + int(seat)
	g := mustGameAt(t, engine.Start{Turn: turn, Active: seat, Step: model.StepPrecombatMain, Players: players, Battlefield: battlefield})
	mustPassTo(t, g, turn, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(seat, []model.Attack{{Attacker: g.Permanents(seat)[0], Defender: 1 - seat}}); err != nil {
		t.Fatalf("DeclareAttackers(%d) returned unexpected error: %v", seat, err)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, turn+4, model.StepUpkeep)
	return g
}

// TestDoomsTimePlatformSuspendedCreatureKeepsHasteThroughPhasing checks that phasing out and in changes no control (702.26d), so the haste of a creature cast with
// suspend stays (702.62a), whichever seat controls it.
func TestDoomsTimePlatformSuspendedCreatureKeepsHasteThroughPhasing(t *testing.T) {
	t.Parallel()

	for _, seat := range []model.PlayerID{0, 1} {
		g := suspendedWithThePlatform(t, seat, "Kurn, Son of Mogh", "Teferi's Protection")
		mustResolveStack(t, g) // the last time counter is removed
		mustResolveStack(t, g) // Kurn
		turn := g.Turn()
		mustPassTo(t, g, turn, model.StepPrecombatMain)
		protection := slices.IndexFunc(g.Hand(seat), func(id model.ObjectID) bool { return mustObject(t, g, id).Name == "Teferi's Protection" })
		if err := g.CastSpell(seat, g.Hand(seat)[protection], engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(%d, Teferi's Protection) returned unexpected error: %v", seat, err)
		}
		mustResolveStack(t, g)
		mustPassTo(t, g, turn+2, model.StepUpkeep) // Kurn phased in during the untap step

		if kurn := mustPermanentNamed(t, g, seat, "Kurn, Son of Mogh"); !kurn.Keywords.Has(model.KeywordHaste) {
			t.Errorf("seat %d: Kurn has keywords %v after phasing in, want haste", seat, kurn.Keywords)
		}
	}
}

// TestDoomsTimePlatformSuspendedArtifactHasNoHaste checks "If you cast a creature spell this way" (702.62a).
func TestDoomsTimePlatformSuspendedArtifactHasNoHaste(t *testing.T) {
	t.Parallel()

	g := suspendedWithThePlatform(t, 0, "Gilded Lotus")
	mustResolveStack(t, g)
	mustResolveStack(t, g)

	if lotus := mustPermanentNamed(t, g, 0, "Gilded Lotus"); lotus.Keywords.Has(model.KeywordHaste) {
		t.Errorf("Gilded Lotus has keywords %v, want no haste", lotus.Keywords)
	}
}

// TestDoomsTimePlatformSuspendedCardMayBePlayedAsALand checks "you may play it without paying its mana cost" (702.62a): a modal double-faced card may be played as
// its land face, even with no target for its spell face.
func TestDoomsTimePlatformSuspendedCardMayBePlayedAsALand(t *testing.T) {
	t.Parallel()

	g := suspendedWithThePlatform(t, 0, "Sink into Stupor")
	mustResolveStack(t, g)

	mustPermanentNamed(t, g, 0, "Soporific Springs")
}
