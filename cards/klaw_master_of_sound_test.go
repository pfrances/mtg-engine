package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const klaw = "Klaw, Master of Sound"

// klawStart is player 0's main phase with Klaw first among their permanents, then three Swamps, and player 1's library topped by the card.
func klawStart(top string, hand ...string) engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: hand, Library: engine.NewLibrary("Island", "Island", "Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island", top)},
		},
		Battlefield: []engine.Permanent{{Card: klaw}, {Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"}},
	}
}

// TestKlawMasterOfSoundHasDeathtouch checks "Deathtouch": the 6/6 it blocks or is blocked by dies.
func TestKlawMasterOfSoundHasDeathtouch(t *testing.T) {
	t.Parallel()

	g, attacking, defending := mustAttackedGame(t, []string{klaw}, []string{"Colossal Dreadmaw"})
	mustDeclareBlockers(t, g, model.Block{Blocker: defending[0], Attacker: attacking[0]})
	passRound(g)

	if got := names(g, g.Graveyard(1)); len(got) != 1 {
		t.Errorf("Graveyard(1) = %v, want the Dreadmaw dealt damage by a deathtouch creature", got)
	}
}

// TestKlawMasterOfSoundExilesTheTopCardFaceDown checks "whenever Klaw deals combat damage to a player, look at the top card of that player's library, then exile
// it face down": Klaw's controller alone sees it.
func TestKlawMasterOfSoundExilesTheTopCardFaceDown(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, klawStart("Hill Giant"))

	mustConnectWithFirst(t, g)

	if got := len(g.Exile()); got != 1 {
		t.Fatalf("len(Exile()) = %d, want the top card of player 1's library", got)
	}
	if mine, theirs := seenName(g, 0, 1), seenName(g, 1, 1); mine != "Hill Giant" || theirs != "" {
		t.Errorf("the players see %q and %q on the exiled card, want %q and %q", mine, theirs, "Hill Giant", "")
	}
}

// TestKlawMasterOfSoundPlaysTheCardWithManaOfAnyType checks "you may play it for as long as it remains exiled. Mana of any type can be spent to cast a spell this
// way", on a later turn, with black mana only: a green spell, and one that asks colorless mana (609.4b).
func TestKlawMasterOfSoundPlaysTheCardWithManaOfAnyType(t *testing.T) {
	t.Parallel()

	for _, card := range []string{"Llanowar Elves", "Matter Reshaper"} {
		t.Run(card, func(t *testing.T) {
			t.Parallel()

			g, exiled := mustKlawHit(t, card)

			if err := g.Perform(0, mustCastAction(t, g, exiled)); err != nil {
				t.Fatalf("Perform(cast the exiled %s) returned unexpected error: %v", card, err)
			}
			mustResolveStack(t, g)

			mustPermanentNamed(t, g, 0, card)
		})
	}
}

// TestKlawMasterOfSoundPlaysTheCardAsItself checks "you may play it": the card, face down until it is played (406.3a), is cast with the cost reduction, the
// additional cost, the kicker and the overload of its own text.
func TestKlawMasterOfSoundPlaysTheCardAsItself(t *testing.T) {
	t.Parallel()

	t.Run("cost_reduction", func(t *testing.T) {
		t.Parallel()

		g, card := mustKlawHit(t, "Blasphemous Act")

		cost, err := g.ViewOf(0).CastCost(card, engine.CastChoices{})
		if err != nil || cost.Cost.Mana.Generic != 7 {
			t.Errorf("CastCost(the exiled Blasphemous Act) = %+v, %v, want {7}{R} with one creature on the battlefield", cost.Cost.Mana, err)
		}
	})
	t.Run("additional_cost", func(t *testing.T) {
		t.Parallel()

		g, card := mustKlawHit(t, "Thrill of Possibility")
		before := len(g.Hand(0))

		if err := g.Perform(0, mustCastAction(t, g, card)); err != nil {
			t.Fatalf("Perform(cast the exiled Thrill of Possibility) returned unexpected error: %v", err)
		}
		if got := len(g.Hand(0)); got != before-1 {
			t.Errorf("len(Hand(0)) = %d after %d, want a card discarded", got, before)
		}
	})
	for _, tc := range []struct{ name, card string }{{name: "kicker", card: "Blood-Sport Champion"}, {name: "overload", card: "Vandalblast"}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := klawStart(tc.card)
			for range 6 {
				s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Mountain"})
			}
			s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Sol Ring", Owner: 1, EnteredUnder: 1}) // for Vandalblast
			g := mustGameAt(t, s)
			mustConnectWithFirst(t, g)
			card := mustExiledOf(t, g, 1)
			mustPassTo(t, g, 5, model.StepPrecombatMain)

			ways := 0
			for _, a := range g.Actions(0) {
				if a.Object == card {
					ways++
				}
			}
			if ways != 2 {
				t.Errorf("Actions(0) offers %d ways to cast the exiled %s, want 2", ways, tc.card)
			}
		})
	}
}

// TestKlawMasterOfSoundIsIndestructibleAfterYouPlayACardFromExile checks "whenever you play a card from exile, Klaw gains indestructible until end of turn": a
// spell cast from there, and a land played from there (701.18b), but not past the turn.
func TestKlawMasterOfSoundIsIndestructibleAfterYouPlayACardFromExile(t *testing.T) {
	t.Parallel()

	t.Run("spell", func(t *testing.T) {
		t.Parallel()

		g, exiled := mustKlawHit(t, "Llanowar Elves")
		if mustBeIndestructible(t, g) {
			t.Fatal("Klaw is indestructible before a card was played from exile")
		}
		if err := g.Perform(0, mustCastAction(t, g, exiled)); err != nil {
			t.Fatalf("Perform(cast the exiled Llanowar Elves) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)
		if !mustBeIndestructible(t, g) {
			t.Error("Klaw isn't indestructible, want it after a spell cast from exile")
		}
		mustPassTo(t, g, 6, model.StepUpkeep)
		if mustBeIndestructible(t, g) {
			t.Error("Klaw is still indestructible on the next turn")
		}
	})
	t.Run("land", func(t *testing.T) {
		t.Parallel()

		g, exiled := mustKlawHit(t, "Mountain")
		if _, err := g.PlayLand(0, exiled); err != nil {
			t.Fatalf("PlayLand(0, the exiled Mountain) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)
		if !mustBeIndestructible(t, g) {
			t.Error("Klaw isn't indestructible, want it after a land played from exile")
		}
	})
}

// TestKlawMasterOfSoundIgnoresOtherPlays checks "you", "a card" and "from exile": a card cast or played from hand, a copy of a card cast from exile, as Shiko casts
// one (707.12), and what an opponent plays from exile give Klaw nothing.
func TestKlawMasterOfSoundIgnoresOtherPlays(t *testing.T) {
	t.Parallel()

	t.Run("from_hand", func(t *testing.T) {
		t.Parallel()

		g := mustGameAt(t, klawStart("Island", "Typhoid Rats", "Swamp"))
		mustCast(t, g, "Typhoid Rats")
		mustResolveStack(t, g)
		if _, err := g.PlayLand(0, mustInHand(t, g, "Swamp")); err != nil {
			t.Fatalf("PlayLand(0, Swamp) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)
		if mustBeIndestructible(t, g) {
			t.Error("Klaw is indestructible after cards played from hand")
		}
	})
	t.Run("copy_of_a_card", func(t *testing.T) {
		t.Parallel()

		s := klawStart("Island", "Shiko, Paragon of the Way")
		s.Players[0].Graveyard = []string{"Llanowar Elves"}
		for _, land := range []string{"Island", "Mountain", "Plains"} {
			s.Battlefield = append(s.Battlefield, engine.Permanent{Card: land})
		}
		g := mustGameAt(t, s)
		mustCast(t, g, "Shiko, Paragon of the Way")
		mustResolveStack(t, g)
		mustPermanentNamed(t, g, 0, "Llanowar Elves")
		if mustBeIndestructible(t, g) {
			t.Error("Klaw is indestructible after a copy of a card was cast from exile")
		}
	})
	t.Run("by_an_opponent", func(t *testing.T) {
		t.Parallel()

		s := klawStart("Island")
		s.Active = 1
		s.Players[1].Hand = []string{"Extract Power"}
		s.Players[1].Library = engine.NewLibrary("Island", "Island", "Island", "Mountain")
		for range 6 {
			s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Island", Owner: 1, EnteredUnder: 1})
		}
		g := mustGameAt(t, s)
		mustOpponentCastAndResolve(t, g)
		if _, err := g.PlayLand(1, mustExiledOf(t, g, 1)); err != nil {
			t.Fatalf("PlayLand(1, the exiled Mountain) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)
		if mustBeIndestructible(t, g) {
			t.Error("Klaw is indestructible after an opponent played a card from exile")
		}
	})
}

// mustKlawHit is a game in which Klaw has dealt combat damage to player 1 and exiled the card, at player 0's main phase of their next turn.
func mustKlawHit(t *testing.T, top string) (g *engine.Game, card model.ObjectID) {
	t.Helper()

	g = mustGameAt(t, klawStart(top))
	mustConnectWithFirst(t, g)
	card = mustExiledOf(t, g, 1)
	mustPassTo(t, g, 5, model.StepPrecombatMain)
	return g, card
}

// mustBeIndestructible reports whether player 0's Klaw is indestructible.
func mustBeIndestructible(t *testing.T, g *engine.Game) bool {
	t.Helper()

	return mustPermanentNamed(t, g, 0, klaw).Keywords.Has(model.KeywordIndestructible)
}
