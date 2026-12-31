package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const hammer = "Hammer of Nazahn"

// TestHammerOfNazahnAttachesAsItEntersAndGivesItsBonus checks "Whenever Hammer of Nazahn or another Equipment you control enters, you may attach that Equipment
// to target creature you control." for the Hammer itself, and "Equipped creature gets +2/+0 and has indestructible.".
func TestHammerOfNazahnAttachesAsItEntersAndGivesItsBonus(t *testing.T) {
	t.Parallel()

	var offered []string
	g := mustGameChoosingAt(t, offeredTargets{&offered}, mainPhase([]string{hammer}, with(append(theirs("Serra Angel"), lands("Forest", 4)...), "Grizzly Bears", "Hill Giant")...))

	mustCastAndResolve(t, g, hammer)

	if !slices.Equal(offered, []string{"Grizzly Bears", "Hill Giant"}) {
		t.Errorf("targets offered = %q, want its controller's creatures alone", offered)
	}

	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if bears.Power != 4 || bears.Toughness != 2 || !bears.Keywords.Has(model.KeywordIndestructible) {
		t.Errorf("Grizzly Bears is %d/%d with %v, want 4/2 and indestructible", bears.Power, bears.Toughness, bears.Keywords)
	}
}

// TestHammerOfNazahnAttachesAnotherEquipmentItsControllerControls checks "or another Equipment you control", not another artifact, and the "may".
func TestHammerOfNazahnAttachesAnotherEquipmentItsControllerControls(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, cast string
		chooser    engine.Chooser
		want       model.Keyword
		has        bool
	}{
		{"an Equipment", "Lightning Greaves", engine.DefaultChooser{}, model.KeywordHaste, true},
		{"declined", "Lightning Greaves", decliner{declined: []model.Action{model.ActionAttach}}, model.KeywordHaste, false},
		{"another artifact", "Sol Ring", engine.DefaultChooser{}, model.KeywordIndestructible, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, test.chooser, mainPhase([]string{test.cast}, with(lands("Forest", 2), hammer, "Grizzly Bears")...))

			mustCastAndResolve(t, g, test.cast)

			if got := mustPermanentNamed(t, g, 0, "Grizzly Bears").Keywords.Has(test.want); got != test.has {
				t.Errorf("Grizzly Bears has %v = %t, want %t", test.want, got, test.has)
			}
		})
	}
}

// TestHammerOfNazahnIgnoresAnOpponentsEquipment checks "you control".
func TestHammerOfNazahnIgnoresAnOpponentsEquipment(t *testing.T) {
	t.Parallel()

	s := opponentsTurn("Lightning Greaves", []string{"Island", "Island"}, hammer, "Grizzly Bears")
	g := mustGameAt(t, s)

	mustOpponentCastAndResolve(t, g)

	if mustPermanentNamed(t, g, 0, "Grizzly Bears").Keywords.Has(model.KeywordHaste) {
		t.Errorf("Grizzly Bears has haste, want the opponent's Lightning Greaves left unattached")
	}
}

// TestHammerOfNazahnEquipsFor4 checks "Equip {4}".
func TestHammerOfNazahnEquipsFor4(t *testing.T) {
	t.Parallel()

	const equip = 2
	g := mustGameAt(t, mainPhase(nil, with(lands("Forest", 3), hammer, "Grizzly Bears")...))
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID
	choices := engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}
	if err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, hammer).ID, equip, choices); err == nil {
		t.Errorf("equip with three lands returned no error, want it refused")
	}

	enough := mustGameAt(t, mainPhase(nil, with(lands("Forest", 4), hammer, "Grizzly Bears")...))
	mustActivateAndResolve(t, enough, hammer, equip, model.TargetObject(mustPermanentNamed(t, enough, 0, "Grizzly Bears").ID))
	if got := mustPermanentNamed(t, enough, 0, "Grizzly Bears").Power; got != 4 {
		t.Errorf("Power = %d, want 4", got)
	}
}
