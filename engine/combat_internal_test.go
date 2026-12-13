package engine

import (
	"testing"

	"mtg-engine/model"
)

// TestRule506_4_APlaneswalkerThatStaysRemovedFromCombatIsListedOnceHoweverOftenTheGameSettles checks 506.4: a Vraska, Betrayal's Sting that is no longer a planeswalker is removed from combat
// once, so settling again changes nothing the fingerprint reads.
func TestRule506_4_APlaneswalkerThatStaysRemovedFromCombatIsListedOnceHoweverOftenTheGameSettles(t *testing.T) {
	t.Parallel()

	g := mustFingerprintedGame(t)
	bears := PutOntoBattlefield(g, 0, "Grizzly Bears")
	walker := PutOntoBattlefield(g, 1, "Vraska, Betrayal's Sting")
	g.combat.attacks = []Attack{{Attacker: bears, Defender: 1, Planeswalker: walker}}
	Create(g, walker, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{walker}, Mods: []model.Mod{
		model.SetTypes{Types: model.TypeLine{Types: model.NewTypeSet(model.CardTypeArtifact)}},
	}})
	before := g.Fingerprint()

	g.settling.settle((*settlingPort)(g))
	g.settling.settle((*settlingPort)(g))

	if after := g.Fingerprint(); after != before {
		t.Errorf("Fingerprint() after settling again = %v, want %v: the planeswalker is already removed from combat", after, before)
	}
}
