package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSaiCreatesAThopterAsItsControllerCastsAnArtifactSpell checks "Whenever you cast an artifact spell, create a 1/1 colorless Thopter artifact creature token with flying.".
func TestSaiCreatesAThopterAsItsControllerCastsAnArtifactSpell(t *testing.T) {
	t.Parallel()

	artifactSpell, other, opponents := mustCastAnArtifactASpellAndAnOpponents(t, "Sai, Master Thopterist", func(g *engine.Game) int { return permanentsCount(g, "Thopter Token") })

	if artifactSpell != 1 || other != 0 || opponents != 0 {
		t.Errorf("Thopters for an artifact spell, another and an opponent's = %d, %d, %d, want 1, 0, 0", artifactSpell, other, opponents)
	}
}

// TestSaiSacrificesTwoArtifactsOfItsControllerForACard checks "{1}{U}, Sacrifice two artifacts: Draw a card.".
func TestSaiSacrificesTwoArtifactsOfItsControllerForACard(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name       string
		sacrificed []string
		activated  bool
	}{
		{name: "two artifacts", sacrificed: []string{"Sol Ring", "Darksteel Plate"}, activated: true},
		{name: "one artifact", sacrificed: []string{"Sol Ring"}},
		{name: "an artifact and a creature", sacrificed: []string{"Sol Ring", "Grizzly Bears"}},
		{name: "an artifact and an opponent's", sacrificed: []string{"Sol Ring", "Howling Mine"}},
	} {
		g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Sai, Master Thopterist", "Island", "Island", "Sol Ring", "Darksteel Plate", "Grizzly Bears"),
			engine.Permanent{Card: "Howling Mine", Owner: 1, EnteredUnder: 1})...))
		var paid []model.ObjectID
		for _, name := range test.sacrificed {
			owner := model.PlayerID(0)
			if name == "Howling Mine" {
				owner = 1
			}
			paid = append(paid, mustPermanentNamed(t, g, owner, name).ID)
		}

		err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, "Sai, Master Thopterist").ID, 1, engine.CastChoices{Paid: paid})

		if got := err == nil; got != test.activated {
			t.Errorf("%s: ActivateAbility() returned error %v, want an activated ability: %t", test.name, err, test.activated)
			continue
		}
		if test.activated {
			mustResolveStack(t, g)
			if got := handSize(g); got != 1 {
				t.Errorf("hand = %d cards, want 1", got)
			}
		}
	}
}
