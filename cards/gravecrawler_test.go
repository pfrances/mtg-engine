package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGravecrawlerCantBlock checks "This creature can't block.".
func TestGravecrawlerCantBlock(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Hill Giant"}, []string{"Gravecrawler", "Grizzly Bears"}) // the Bears can, so the player is asked

	if err := g.DeclareBlockers(1, []model.Block{{Blocker: blockers[0], Attacker: attackers[0]}}); !errors.Is(err, engine.ErrCantBlock) {
		t.Errorf("DeclareBlockers(Gravecrawler) = %v, want %v", err, engine.ErrCantBlock)
	}
}

// TestGravecrawlerIsCastFromYourGraveyardWhileYouControlAZombie checks "You may cast this card from your graveyard as long as you control a Zombie.": a Zombie
// of an opponent's lets no one.
func TestGravecrawlerIsCastFromYourGraveyardWhileYouControlAZombie(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name        string
		battlefield []engine.Permanent
		castable    bool
	}{
		{"your Zombie", with(swamps(1), "Severed Legion"), true},
		{"no Zombie", with(swamps(1), "Hill Giant"), false},
		{"an opponent's Zombie", with(theirs("Severed Legion"), "Swamp"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase(nil, tc.battlefield...)
			s.Players[0].Graveyard = []string{"Gravecrawler"}
			g := mustGameAt(t, s)

			err := g.CastSpell(0, mustCardIn(t, g, 0, "Gravecrawler"), engine.CastChoices{})

			if (err == nil) != tc.castable {
				t.Fatalf("CastSpell(Gravecrawler) = %v, want castable %v", err, tc.castable)
			}
			if !tc.castable {
				return
			}
			mustResolveStack(t, g)
			mustPermanentNamed(t, g, 0, "Gravecrawler")
		})
	}
}
