package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// The abilities of Unstable Molecule Suit, after the static ability printed before them.
const (
	suitEquipCommander = 1
	suitEquip          = 2
)

// TestUnstableMoleculeSuitEquipCommanderTargetsOnlyACommanderYouControl checks "Equip commander {2}": neither another creature nor an opponent's commander can be targeted.
func TestUnstableMoleculeSuitEquipCommanderTargetsOnlyACommanderYouControl(t *testing.T) {
	t.Parallel()

	g := suitGame(t)
	suit := mustPermanentNamed(t, g, 0, "Unstable Molecule Suit").ID
	for _, target := range []engine.Object{mustPermanentNamed(t, g, 0, "Grizzly Bears"), mustPermanentNamed(t, g, 1, "Franklin Richards, Ascendant")} {
		err := g.ActivateAbility(0, suit, suitEquipCommander, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(target.ID)}}})
		if !errors.Is(err, engine.ErrIllegalTarget) {
			t.Errorf("ActivateAbility(0, equip commander, %s) error = %v, want %v", target.Name, err, engine.ErrIllegalTarget)
		}
	}

	commander := mustPermanentNamed(t, g, 0, "Human Torch").ID
	mustActivateAndResolve(t, g, "Unstable Molecule Suit", suitEquipCommander, model.TargetObject(commander))

	if got := mustObject(t, g, suit).AttachedTo; got != commander {
		t.Errorf("AttachedTo(Unstable Molecule Suit) = %d, want Human Torch", got)
	}
	o := mustPermanentNamed(t, g, 0, "Human Torch")
	if o.Power != 5 || o.Toughness != 4 || !o.Keywords.Has(model.KeywordIndestructible) {
		t.Errorf("Human Torch equipped is %d/%d, indestructible %t, want 5/4 indestructible", o.Power, o.Toughness, o.Keywords.Has(model.KeywordIndestructible))
	}
}

// TestUnstableMoleculeSuitEquipTargetsAnyCreatureYouControl checks "Equip {4}", which has no quality.
func TestUnstableMoleculeSuitEquipTargetsAnyCreatureYouControl(t *testing.T) {
	t.Parallel()

	g := suitGame(t)
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID

	mustActivateAndResolve(t, g, "Unstable Molecule Suit", suitEquip, model.TargetObject(bears))

	if got := powerToughness(t, g, "Grizzly Bears"); got != [2]int{4, 4} {
		t.Errorf("Grizzly Bears equipped is %v, want [4 4]", got)
	}
}

// suitGame is a Commander game where player 0 has the Suit, Human Torch as their commander, Grizzly Bears and four Forests, and player 1 a commander of their own.
func suitGame(t *testing.T) *engine.Game {
	t.Helper()

	s := mainPhase(nil, with(lands("Forest", 4), "Unstable Molecule Suit", "Human Torch", "Grizzly Bears")...)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Franklin Richards, Ascendant", Owner: 1, EnteredUnder: 1})
	s.Players[0].Commanders = []engine.Commander{{Card: "Human Torch"}}
	s.Players[1].Commanders = []engine.Commander{{Card: "Franklin Richards, Ascendant"}}
	return mustGameOfFormatAt(t, model.FormatCommander, nil, s)
}
