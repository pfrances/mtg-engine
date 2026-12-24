package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// reactorStart is player 0's main phase, with Ambulatory Reactor and the permanents beside it, and the card in their hand.
func reactorStart(t *testing.T, hand string, beside ...string) *engine.Game {
	t.Helper()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{hand}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Ambulatory Reactor"}},
	}
	for _, name := range beside {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name})
	}
	return mustGameAt(t, s)
}

// mustCastAction returns the listed action of player 0 casting the card, and fails the test if there is none.
func mustCastAction(t *testing.T, g *engine.Game, card model.ObjectID) engine.Action {
	t.Helper()

	actions := g.Actions(0)
	i := slices.IndexFunc(actions, func(a engine.Action) bool { return a.Kind == engine.ActionKindCast && a.Object == card })
	if i < 0 {
		t.Fatalf("Actions(0) = %v, want casting %s listed", actions, g.Name(card))
	}
	return actions[i]
}

// TestAmbulatoryReactorsManaCastsArtifactSpellsOnly checks "Artifact creatures you control have "{T}: Add {C}. Spend this mana only to cast an artifact spell or activate
// an ability of an artifact source."": Sol Ring is cast with the Reactor's mana, Grizzly Bears, which needs it for {1} beside a Forest, isn't (106.6).
func TestAmbulatoryReactorsManaCastsArtifactSpellsOnly(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		hand   string
		beside []string
		want   bool
	}{
		{name: "an artifact spell", hand: "Sol Ring", want: true},
		{name: "a creature spell that is no artifact", hand: "Grizzly Bears", beside: []string{"Forest"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := reactorStart(t, tc.hand, tc.beside...)
			if got := mustCastAction(t, g, g.Hand(0)[0]).Payable; got != tc.want {
				t.Errorf("Actions(0) lists casting %s with Payable %t, want %t", tc.hand, got, tc.want)
			}
			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); (err == nil) != tc.want {
				t.Errorf("CastSpell(0, %s) returned error %v, want cast %t", tc.hand, err, tc.want)
			}
		})
	}
}

// TestAmbulatoryReactorsFloatingManaIsSpentFirst checks which {C} of two pays Sol Ring's {1}: the Reactor's, which casts less, so Mind Stone's stays in the pool and casts Grizzly Bears
// beside a Forest.
func TestAmbulatoryReactorsFloatingManaIsSpentFirst(t *testing.T) {
	t.Parallel()

	g := reactorStart(t, "Sol Ring", "Mind Stone", "Forest")
	for i, choice := range []engine.ManaChoice{{Ability: 1}, {}} { // the Reactor's is granted, after the static ability that grants it
		if err := g.TapForMana(0, g.Permanents(0)[i], choice); err != nil {
			t.Fatalf("TapForMana(0, %s) returned unexpected error: %v", g.Name(g.Permanents(0)[i]), err)
		}
	}
	mustCastFromHandAndResolve(t, g)

	if got := g.ManaInPool(0, model.ColorColorless); got != 1 {
		t.Fatalf("ManaInPool(0, Colorless) after casting Sol Ring = %d, want 1", got)
	}
}

// TestAmbulatoryReactorsManaActivatesAbilitiesOfArtifacts checks "... or activate an ability of an artifact source.": Mind Stone's "{1}, {T}, Sacrifice this artifact: Draw a card." is paid with it.
func TestAmbulatoryReactorsManaActivatesAbilitiesOfArtifacts(t *testing.T) {
	t.Parallel()

	g := reactorStart(t, "Sol Ring", "Mind Stone")
	stone := g.Permanents(0)[1]
	if err := g.ActivateAbility(0, stone, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Mind Stone, draw) returned unexpected error: %v", err)
	}
}
