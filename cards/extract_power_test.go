package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// extractPowerStart is player 0's main phase with Extract Power in hand and the mana for it, each player's library topped by the card given.
func extractPowerStart(tops ...string) engine.Start {
	players := make([]engine.PlayerStart, len(tops))
	for p, top := range tops {
		players[p] = engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Island", "Island", "Island", top)}
	}
	players[0].Hand = []string{"Extract Power"}
	battlefield := []engine.Permanent{{Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}, {Card: "Island"}}
	return engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: players, Battlefield: battlefield}
}

// TestExtractPowerExilesTheTopCardsFaceDownForYourEyes checks "look at the top card of each player's library, then exile those cards face down" (406.3):
// its controller alone may look at them, not even their owners.
func TestExtractPowerExilesTheTopCardsFaceDownForYourEyes(t *testing.T) {
	t.Parallel()

	tops := []string{"Forest", "Hill Giant", "Serra Angel"}
	g := mustGameAt(t, extractPowerStart(tops...))

	mustCastFromHandAndResolve(t, g)

	if got := len(g.Exile()); got != 3 {
		t.Fatalf("len(Exile()) = %d, want the top card of each of the three libraries", got)
	}
	for owner, top := range tops {
		for player := range model.PlayerID(3) {
			want := ""
			if player == 0 {
				want = top
			}
			if got := seenName(g, player, model.PlayerID(owner)); got != want {
				t.Errorf("player %d sees %q on the exiled card of player %d, want %q", player, got, owner, want)
			}
		}
	}
}

// TestExtractPowerPlaysASpellWithoutPayingForAsLongAsItStaysExiled checks "you may play them without paying their mana costs for as long as they remain exiled":
// on a later turn, every land tapped out of it, player 0 casts player 1's Hill Giant, which is theirs to control.
func TestExtractPowerPlaysASpellWithoutPayingForAsLongAsItStaysExiled(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, extractPowerStart("Island", "Hill Giant"))
	mustCastFromHandAndResolve(t, g)
	giant := mustExiledOf(t, g, 1)

	mustPassTo(t, g, 5, model.StepPrecombatMain)

	if err := g.Perform(0, mustCastAction(t, g, giant)); err != nil {
		t.Fatalf("Perform(cast the exiled Hill Giant) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPermanentNamed(t, g, 0, "Hill Giant")
	if got := tappedPermanents(g); got != 0 {
		t.Errorf("%d permanents tapped, want the Giant cast without paying its mana cost", got)
	}
}

// TestExtractPowerPlaysALand checks "play": the land among them is played, which takes the turn's land play (305.2).
func TestExtractPowerPlaysALand(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, extractPowerStart("Forest", "Mountain"))
	mustCastFromHandAndResolve(t, g)

	if _, err := g.PlayLand(0, mustExiledOf(t, g, 1)); err != nil {
		t.Fatalf("PlayLand(0, the exiled Mountain) returned unexpected error: %v", err)
	}
	mustPermanentNamed(t, g, 0, "Mountain")
	if _, err := g.PlayLand(0, mustExiledOf(t, g, 0)); err == nil {
		t.Error("PlayLand(0, the exiled Forest) returned no error, want the turn's land play used")
	}
}

// TestExtractPowerGivesTheOwnerNothing checks "you may play them" and 406.3b: the card's owner, who may not look at it, is refused it, land or not, with the one error.
func TestExtractPowerGivesTheOwnerNothing(t *testing.T) {
	t.Parallel()

	for _, top := range []string{"Hill Giant", "Mountain", "Lightning Bolt"} {
		t.Run(top, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, extractPowerStart("Island", top))
			mustCastFromHandAndResolve(t, g)
			card := mustExiledOf(t, g, 1)
			mustPassTo(t, g, 4, model.StepPrecombatMain)

			if err := g.CastSpell(1, card, engine.CastChoices{}); !errors.Is(err, engine.ErrNoPermission) {
				t.Errorf("CastSpell(1, their exiled %s) = %v, want %v", top, err, engine.ErrNoPermission)
			}
			if _, err := g.PlayLand(1, card); !errors.Is(err, engine.ErrNoPermissionToPlay) {
				t.Errorf("PlayLand(1, their exiled %s) = %v, want %v", top, err, engine.ErrNoPermissionToPlay)
			}
			if o := g.ViewOf(1).CastOptions(card, engine.CastChoices{}); len(o.Modes) != 0 {
				t.Errorf("CastOptions(their exiled %s) = %+v, want none", top, o)
			}
			if listed := slices.ContainsFunc(g.Actions(1), func(a engine.Action) bool { return a.Object == card }); listed {
				t.Errorf("Actions(1) offers their exiled %s", top)
			}
		})
	}
}

// TestExtractPowerLeavesAnOwnerWhoKnewTheirCard checks 406.3 with "the top card of each player's library": the owner who saw their top card, scrying as Temple of
// Mystery entered, still knows which card was exiled face down.
func TestExtractPowerLeavesAnOwnerWhoKnewTheirCard(t *testing.T) {
	t.Parallel()

	s := extractPowerStart("Island", "Island")
	s.Players[1].Hand = []string{"Temple of Mystery"}
	g := mustGameAt(t, s)
	mustPassTo(t, g, 4, model.StepPrecombatMain) // player 1's turn, whose draw leaves an Island on top
	temple := g.Hand(1)[0]
	if _, err := g.PlayLand(1, temple); err != nil {
		t.Fatalf("PlayLand(1, Temple of Mystery) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, 5, model.StepPrecombatMain)

	mustCastFromHandAndResolve(t, g)

	if got := seenName(g, 1, 1); got != "Island" {
		t.Errorf("player 1 sees %q on their exiled card, want the Island they scried", got)
	}
}

// TestExtractPowerAsksTheAdditionalCostOfTheCard checks 406.3a: cast from face down in exile, Embrace Oblivion still asks for the permanent it has its caster sacrifice.
func TestExtractPowerAsksTheAdditionalCostOfTheCard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, extractPowerStart("Island", "Embrace Oblivion"))
	mustCastFromHandAndResolve(t, g)
	card := mustExiledOf(t, g, 1)

	for _, a := range g.Actions(0) {
		if a.Object == card && a.Payable {
			t.Errorf("Actions(0) has %+v, want it unpayable with nothing to sacrifice", a)
		}
	}
}

// TestExtractPowerKeepsTheProhibitionOfTheCard checks 406.3a: Serra Avenger, cast from face down in exile, still can't be cast before your fourth turn.
func TestExtractPowerKeepsTheProhibitionOfTheCard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, extractPowerStart("Island", "Serra Avenger"))
	mustCastFromHandAndResolve(t, g)
	card := mustExiledOf(t, g, 1)

	if slices.ContainsFunc(g.Actions(0), func(a engine.Action) bool { return a.Object == card }) {
		t.Error("Actions(0) offers the exiled Serra Avenger in your second turn")
	}
}
