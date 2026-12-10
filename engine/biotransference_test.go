package engine_test

// Biotransference: "Creatures you control are artifacts in addition to their other types. The same is true for creature spells you control and creature cards you own that aren't on the
// battlefield. Whenever you cast an artifact spell, you lose 1 life and create a 2/2 black Necron Warrior artifact creature token." (603.2, 613.1d)

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule603_2_BiotransferenceTriggersOnAnArtifactSpellYouCast checks 603.2, 613.1d: with Biotransference, player 0 casting Sol Ring, an artifact, or Grizzly Bears, a creature spell
// that is an artifact on the stack only because of Biotransference, loses 1 life and creates a Necron Warrior, a 2/2 black artifact creature token.
func TestRule603_2_BiotransferenceTriggersOnAnArtifactSpellYouCast(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		spell string
		mana  []engine.Color
	}{
		{"Sol Ring", []engine.Color{engine.ColorColorless}},
		{"Grizzly Bears", []engine.Color{engine.ColorGreen, engine.ColorColorless}},
	} {
		t.Run(tc.spell, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 0, "Biotransference")
			life := g.Life(0)

			mustCastWith(t, g, 0, tc.spell, engine.CastChoices{}, tc.mana...)
			resolveStack(t, g)

			if got := g.Life(0); got != life-1 {
				t.Errorf("Life(0) after casting %s = %d, want %d", tc.spell, got, life-1)
			}
			var warrior engine.ObjectID
			for _, id := range g.Permanents(0) {
				if g.Name(id) == "Necron Warrior Token" {
					warrior = id
				}
			}
			if warrior == 0 {
				t.Fatalf("Permanents(0) = %q after casting %s, want a Necron Warrior token", permanentNames(g, 0), tc.spell)
			}
			wantPower(t, g, warrior, 2, 2, "the Necron Warrior")
			if !engine.HasType(g, warrior, engine.CardTypeArtifact) || !engine.HasType(g, warrior, engine.CardTypeCreature) || !engine.HasSubtype(g, warrior, "Warrior") || engine.Colors(g, warrior) != model.NewColors(model.ColorBlack) {
				t.Errorf("the Necron Warrior is an artifact = %t, a creature = %t, a Warrior = %t, black = %t, want a black Warrior artifact creature", engine.HasType(g, warrior, engine.CardTypeArtifact),
					engine.HasType(g, warrior, engine.CardTypeCreature), engine.HasSubtype(g, warrior, "Warrior"), engine.Colors(g, warrior) == model.NewColors(model.ColorBlack))
			}
		})
	}
}

// TestRule608_2h_ACardThatLeftAHandOrTheStackKeepsWhatItLastWas checks 608.2h, 400.7, 613.1d: under Biotransference, player 0's Grizzly Bears is an artifact in their hand
// and as a spell. Cast, it leaves the hand; resolved, it leaves the stack. Once Anguished Unmaking exiles Biotransference, the card that was in the hand and the spell
// are still the artifacts they last were, as nothing applies to an object that has ceased to exist.
func TestRule608_2h_ACardThatLeftAHandOrTheStackKeepsWhatItLastWas(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	biotransference := engine.PutOntoBattlefield(g, 0, "Biotransference")
	card := engine.PutInHand(g, 0, "Grizzly Bears")[0]
	if !engine.HasType(g, card, engine.CardTypeArtifact) {
		t.Fatalf("Grizzly Bears in player 0's hand isn't an artifact, want Biotransference to make it one")
	}
	engine.AddMana(g, 0, engine.ColorGreen)
	engine.AddMana(g, 0, engine.ColorGreen)
	if err := g.CastSpell(0, card, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Grizzly Bears) returned unexpected error: %v", err)
	}
	spell := g.Stack()[0] // under Biotransference's trigger
	resolveStack(t, g)
	mustCastWith(t, g, 0, "Anguished Unmaking", engine.CastChoices{Targets: oneEach(engine.TargetObject(biotransference))},
		engine.ColorColorless, engine.ColorWhite, engine.ColorBlack)
	resolveStack(t, g)

	if !engine.HasType(g, card, engine.CardTypeArtifact) {
		t.Errorf("the Grizzly Bears card that left player 0's hand is an artifact = false, want true, as it last was")
	}
	if !engine.HasType(g, spell, engine.CardTypeArtifact) {
		t.Errorf("the Grizzly Bears spell that resolved is an artifact = false, want true, as it last was")
	}
}

// TestRule608_2h_AnEffectThatBeginsLaterDoesntChangeAnObjectThatCeasedToExist checks 608.2h, 400.7, 611.3a: Grizzly Bears is cast and resolves, then Biotransference enters.
// The spell that resolved is no artifact: it ceased to exist before the effect began.
func TestRule608_2h_AnEffectThatBeginsLaterDoesntChangeAnObjectThatCeasedToExist(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	spell := mustCastWith(t, g, 0, "Grizzly Bears", engine.CastChoices{}, engine.ColorGreen, engine.ColorGreen)
	resolveStack(t, g)
	engine.PutOntoBattlefield(g, 0, "Biotransference")

	if engine.HasType(g, spell, engine.CardTypeArtifact) {
		t.Errorf("the Grizzly Bears spell that resolved before Biotransference entered is an artifact = true, want false")
	}
}
