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
	PutCounters(g, walker, model.CounterKindLoyalty, 5) // one with none goes to its owner's graveyard (704.5i)
	for p, ok := DeclaringPlayer(g); !ok || p != 0; p, ok = DeclaringPlayer(g) {
		mustPass(t, g, g.WaitsOn().Player)
	}
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1, Planeswalker: walker}}); err != nil {
		t.Fatalf("DeclareAttackers() returned unexpected error: %v", err)
	}
	Create(g, walker, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{walker}, Mods: []model.Mod{
		model.SetTypes{Types: model.TypeLine{Types: model.NewTypeSet(model.CardTypeArtifact)}},
	}})
	before := g.Fingerprint()

	for range 2 { // a batch with no event still settles the game once the layers are told of a change
		g.world.Layers.Changed()
		g.world.Batch.Begin()
		g.world.End((*asks)(g))
	}

	if after := g.Fingerprint(); after != before {
		t.Errorf("Fingerprint() after settling again = %v, want %v: the planeswalker is already removed from combat", after, before)
	}
}
