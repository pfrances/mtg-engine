package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCovetedJewelDrawsThreeAndAddsThreeManaOfOneColor checks "When this artifact enters, draw three cards." and "{T}: Add three mana of any one color.".
func TestCovetedJewelDrawsThreeAndAddsThreeManaOfOneColor(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Coveted Jewel"}, forests(6)...))

	mustCastAndResolve(t, g, "Coveted Jewel")

	if got := len(g.Hand(0)); got != 3 {
		t.Errorf("len(Hand(0)) = %d, want 3", got)
	}
	if err := g.TapForMana(0, mustPermanentNamed(t, g, 0, "Coveted Jewel").ID, engine.ManaChoice{Ability: 1, Color: model.ColorRed}); err != nil {
		t.Fatalf("TapForMana(Coveted Jewel) returned unexpected error: %v", err)
	}
	if got := mustPlayer(t, g, 0).ManaPool[model.ColorRed]; got != 3 {
		t.Errorf("Player(0).ManaPool[Red] = %d, want 3", got)
	}
}

// TestCovetedJewelGoesToTheOpponentWhoseCreaturesAttackYouUnblocked checks "Whenever one or more creatures an opponent controls attack you and aren't
// blocked, that player draws three cards and gains control of this artifact. Untap it.".
func TestCovetedJewelGoesToTheOpponentWhoseCreaturesAttackYouUnblocked(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		defender model.PlayerID
		atWalker bool
		alone    bool // Grizzly Bears attacks alone
		blocked  bool // Grizzly Bears is blocked
		taken    bool
	}{
		{"two unblocked", 0, false, false, false, true},
		{"one of two blocked", 0, false, false, true, true},
		{"all blocked", 0, false, true, true, false},
		{"attacking your planeswalker", 0, true, false, false, false},
		{"attacking another opponent", 2, false, false, false, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			battlefield := with(opponents("Grizzly Bears", "Hill Giant"), "Coveted Jewel", "Liliana, the Last Hope", "Colossal Dreadmaw")
			for i := range battlefield {
				switch battlefield[i].Card {
				case "Coveted Jewel":
					battlefield[i].Tapped = true
				case "Liliana, the Last Hope":
					battlefield[i].Counters = model.CountersOf(model.CounterKindLoyalty, 4)
				}
			}
			library := engine.NewLibrary("Forest", "Forest", "Forest", "Forest")
			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain, Active: 1,
				Players:     []engine.PlayerStart{{Life: 20, Library: library}, {Life: 20, Library: library}, {Life: 20, Library: library}},
				Battlefield: battlefield,
			})
			jewel := mustPermanentNamed(t, g, 0, "Coveted Jewel").ID
			mustPassTo(t, g, 3, model.StepDeclareAttackers)
			attacks := []model.Attack{
				{Attacker: mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, Defender: test.defender},
				{Attacker: mustPermanentNamed(t, g, 1, "Hill Giant").ID, Defender: test.defender},
			}
			if test.alone {
				attacks = attacks[:1]
			}
			if test.atWalker {
				for i := range attacks {
					attacks[i].Planeswalker = mustPermanentNamed(t, g, 0, "Liliana, the Last Hope").ID
				}
			}
			mustDeclareAttackersOf(t, g, 1, attacks...)
			mustPassTo(t, g, 3, model.StepDeclareBlockers)
			if test.blocked {
				dreadmaw := mustPermanentNamed(t, g, 0, "Colossal Dreadmaw").ID
				if err := g.DeclareBlockers(0, []model.Block{{Blocker: dreadmaw, Attacker: attacks[0].Attacker}}); err != nil {
					t.Fatalf("DeclareBlockers(0) returned unexpected error: %v", err)
				}
			}
			mustPassTo(t, g, 3, model.StepPostcombatMain)

			o := mustObject(t, g, jewel)
			wantController, wantHand := model.PlayerID(0), 0
			if test.taken {
				wantController, wantHand = 1, 3
			}
			if o.Controller != wantController {
				t.Errorf("Coveted Jewel controller = %d, want %d", o.Controller, wantController)
			}
			if got := len(g.Hand(1)); got != wantHand {
				t.Errorf("len(Hand(1)) = %d, want %d", got, wantHand)
			}
			if o.Tapped == test.taken {
				t.Errorf("Coveted Jewel tapped = %t, want %t", o.Tapped, !test.taken)
			}
		})
	}
}
