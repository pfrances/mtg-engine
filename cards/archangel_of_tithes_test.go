package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// mustDeclareTithesAttack has player 0's Grizzly Bears attack player 1's planeswalker, or player 1 for a zero one, with no land to pay with, against an Archangel of Tithes of theirs
// that is tapped or not, and returns what the declaration did.
func mustDeclareTithesAttack(t *testing.T, tapped, atPlaneswalker bool) error {
	t.Helper()

	battlefield := append(permanentsNamed("Grizzly Bears"), theirs("Archangel of Tithes", "Liliana, the Last Hope")...)
	battlefield[1].Tapped = tapped
	battlefield[2].Counters = model.CountersOf(model.CounterKindLoyalty, 3)
	g := mustGameAt(t, engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}}, Battlefield: battlefield})
	mustPassTo(t, g, 3, model.StepDeclareAttackers)

	attack := model.Attack{Attacker: mustPermanentNamed(t, g, 0, "Grizzly Bears").ID, Defender: 1}
	if atPlaneswalker {
		attack.Planeswalker = mustPermanentNamed(t, g, 1, "Liliana, the Last Hope").ID
	}
	return g.DeclareAttackers(0, []model.Attack{attack})
}

// TestArchangelOfTithesHasCreaturesAttackingYouOrYourPlaneswalkersPaidForWhileUntapped checks "As long as this creature is untapped, creatures can't attack you or
// planeswalkers you control unless their controller pays {1} for each of those creatures.".
func TestArchangelOfTithesHasCreaturesAttackingYouOrYourPlaneswalkersPaidForWhileUntapped(t *testing.T) {
	t.Parallel()

	for name, atPlaneswalker := range map[string]bool{"you": false, "your_planeswalker": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if err := mustDeclareTithesAttack(t, false, atPlaneswalker); !errors.Is(err, engine.ErrNotEnoughMana) {
				t.Errorf("DeclareAttackers() with the Archangel untapped = %v, want %v", err, engine.ErrNotEnoughMana)
			}
			if err := mustDeclareTithesAttack(t, true, atPlaneswalker); err != nil {
				t.Errorf("DeclareAttackers() with the Archangel tapped returned unexpected error: %v", err)
			}
		})
	}
}

// TestArchangelOfTithesAsksNothingToAttackAnotherPlayerOrTheirPlaneswalker checks "you or planeswalkers you control": player 0 attacks player 2, who doesn't control the Archangel.
func TestArchangelOfTithesAsksNothingToAttackAnotherPlayerOrTheirPlaneswalker(t *testing.T) {
	t.Parallel()

	liliana := engine.Permanent{Card: "Liliana, the Last Hope", Owner: 2, EnteredUnder: 2, Counters: model.CountersOf(model.CounterKindLoyalty, 3)}
	battlefield := append(permanentsNamed("Grizzly Bears", "Grizzly Bears"), append(theirs("Archangel of Tithes"), liliana)...)
	g := mustGameAt(t, engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}}, Battlefield: battlefield})
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	bears := g.Permanents(0)

	mustDeclareAttackers(t, g, model.Attack{Attacker: bears[0], Defender: 2},
		model.Attack{Attacker: bears[1], Defender: 2, Planeswalker: mustPermanentNamed(t, g, 2, "Liliana, the Last Hope").ID})
}

// TestArchangelOfTithesHasBlockersPaidForWhileItAttacks checks "As long as this creature is attacking, creatures can't block unless their controller pays {1} for each of those
// creatures.": the block of the Grizzly Bears that attack beside it, or without it.
func TestArchangelOfTithesHasBlockersPaidForWhileItAttacks(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		attackers []string
		wantErr   error
	}{
		{name: "attacking", attackers: []string{"Grizzly Bears", "Archangel of Tithes"}, wantErr: engine.ErrNotEnoughMana},
		{name: "staying_home", attackers: []string{"Grizzly Bears"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			battlefield := append(permanentsNamed("Grizzly Bears", "Archangel of Tithes"), theirs("Grizzly Bears")...)
			g := mustGameAt(t, engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}}, Battlefield: battlefield})
			mustPassTo(t, g, 3, model.StepDeclareAttackers)
			var declared []model.Attack
			for _, name := range tc.attackers {
				declared = append(declared, model.Attack{Attacker: mustPermanentNamed(t, g, 0, name).ID, Defender: 1})
			}
			mustDeclareAttackers(t, g, declared...)
			mustPassTo(t, g, 3, model.StepDeclareBlockers)

			err := g.DeclareBlockers(1, []model.Block{{Blocker: mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, Attacker: declared[0].Attacker}})

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareBlockers() = %v, want %v", err, tc.wantErr)
			}
		})
	}
}
