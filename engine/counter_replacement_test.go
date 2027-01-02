package engine_test

// Replacement effects that modify the counters put on permanents and players (614.1a, 122.6), and those that modify proliferating (701.34): Vorinclex, Monstrous Raider and Tekuthal, Inquiry Dominus.

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const (
	vorinclex          = "Vorinclex, Monstrous Raider"
	eerieUltimatumName = "Eerie Ultimatum"
)

// choosingAll chooses, in a choice of a card to put onto the battlefield, the first of those offered, as long as there is one, and everything else as DefaultChooser does:
// Eerie Ultimatum's caster then returns every card it may, in the order of their graveyard.
func choosingAll() engine.Chooser {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionPutOntoBattlefield || len(c.Options) == 0 {
			return nil
		}
		return []int{0}
	}}
}

// mustCastEerieUltimatum has player 0 cast Eerie Ultimatum, returning every permanent card with a different name from their graveyard, in the order of their graveyard,
// and lets the stack resolve. The game's chooser is [choosingAll].
func mustCastEerieUltimatum(t *testing.T, g *engine.Game) {
	t.Helper()

	mustCastWithManaInPool(t, g, 0, eerieUltimatumName, model.ColorWhite, model.ColorWhite, model.ColorBlack, model.ColorBlack, model.ColorBlack, model.ColorGreen, model.ColorGreen)
	mustResolveStack(t, g)
}

// mustProliferateWithAtraxa has Atraxa of player 0, who has put it onto the battlefield, proliferate as player 0's end step begins, and resolves what that put on the stack.
func mustProliferateWithAtraxa(t *testing.T, g *engine.Game) {
	t.Helper()

	mustPassUntil(t, g, 1, model.StepEnd)
	passAll(t, g)
}

// mustDestroyBears has player 0 destroy their Grizzly Bears with Heartless Act, which makes Vengeful Townsfolk's ability put a +1/+1 counter on it as it resolves: player 0 puts it.
func mustDestroyBears(t *testing.T, g *engine.Game, bears model.ObjectID) {
	t.Helper()

	mustCastWith(t, g, 0, "Heartless Act", engine.CastChoices{Modes: []int{0}, Targets: oneEach(model.TargetObject(bears))}, model.ColorBlack, model.ColorBlack)
	for len(g.Stack()) > 0 {
		passAll(t, g)
	}
}

// TestRule614_1a_VorinclexDoublesTheCountersItsControllerPuts checks 614.1a, 122.6: with Vorinclex, Monstrous Raider on the battlefield, the +1/+1 counter that
// Vengeful Townsfolk's controller puts on it is twice as many.
func TestRule614_1a_VorinclexDoublesTheCountersItsControllerPuts(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, vorinclex)
	townsfolk := engine.PutOntoBattlefield(g, 0, "Vengeful Townsfolk")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	mustDestroyBears(t, g, bears)

	if got := g.Counters(townsfolk, model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Counters(Vengeful Townsfolk, +1/+1) = %d, want 2", got)
	}
}

// TestRule614_1a_VorinclexDoublesThePoisonCountersOfItsControllersCreatures checks 614.1a, 120.3b, 120.3g, 702.164c, 702.90b: the poison counters that combat damage from
// the creatures of Vorinclex's controller gives, as they put them (the controller of the source gives them), are twice as many, for toxic and for infect.
func TestRule614_1a_VorinclexDoublesThePoisonCountersOfItsControllersCreatures(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, vorinclex)
	syphoner := engine.PutOntoBattlefield(g, 0, "Pestilent Syphoner")
	elf := engine.PutOntoBattlefield(g, 0, "Glistener Elf")

	mustAttackUnblocked(t, g, model.Attack{Attacker: syphoner, Defender: 1}, model.Attack{Attacker: elf, Defender: 2})
	mustDealCombatDamage(t, g)

	for p, want := range []int{0, 2, 2, 0} {
		if got := g.PoisonCounters(model.PlayerID(p)); got != want {
			t.Errorf("PoisonCounters(%d) = %d, want %d", p, got, want)
		}
	}
}

// TestRule614_1a_VorinclexDoublesTheMinusOneCountersOfInfect checks 614.1a, 120.3d, 702.90c: the -1/-1 counters that infect damage from a creature of Vorinclex's
// controller puts on a creature are twice as many.
func TestRule614_1a_VorinclexDoublesTheMinusOneCountersOfInfect(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, vorinclex)
	elf := engine.PutOntoBattlefield(g, 0, "Glistener Elf")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: elf, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: giant, Attacker: elf})
	mustPassUntil(t, g, 2, model.StepUpkeep)

	if got := g.Counters(giant, model.CounterKindMinusOneMinusOne); got != 2 {
		t.Errorf("Counters(Hill Giant, -1/-1) = %d, want 2", got)
	}
}

// TestRule614_1a_VorinclexHalvesTheCountersAnOpponentPutsRoundedDown checks 614.1a: with an opponent's Vorinclex on the battlefield, the player who would put counters
// puts half as many, rounded down: the one +1/+1 counter and the one poison counter from toxic aren't put at all, two poison counters from Fynn are one.
func TestRule614_1a_VorinclexHalvesTheCountersAnOpponentPutsRoundedDown(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, vorinclex)
	townsfolk := engine.PutOntoBattlefield(g, 0, "Vengeful Townsfolk")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	syphoner := engine.PutOntoBattlefield(g, 0, "Pestilent Syphoner")
	fynn := engine.PutOntoBattlefield(g, 0, "Fynn, the Fangbearer")
	mustDestroyBears(t, g, bears)

	mustAttackUnblocked(t, g, model.Attack{Attacker: syphoner, Defender: 2}, model.Attack{Attacker: fynn, Defender: 3})
	mustDealCombatDamage(t, g)
	passAll(t, g) // Fynn's ability

	if got := g.Counters(townsfolk, model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Counters(Vengeful Townsfolk, +1/+1) = %d, want 0", got)
	}
	for p, want := range []int{0, 0, 0, 1} {
		if got := g.PoisonCounters(model.PlayerID(p)); got != want {
			t.Errorf("PoisonCounters(%d) = %d, want %d", p, got, want)
		}
	}
}

// TestRule701_34a_VorinclexDoublesTheCountersProliferateGives checks 701.34a, 614.1a: the player who proliferates gives the counters, so with their Vorinclex on the battlefield
// each counter proliferate adds is twice as many, on permanents and on players.
func TestRule701_34a_VorinclexDoublesTheCountersProliferateGives(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, atraxa)
	engine.PutOntoBattlefield(g, 0, vorinclex)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCounters(g, bears, model.CounterKindPlusOnePlusOne, 1)
	engine.GivePoisonCounters(g, 1, 1)

	mustProliferateWithAtraxa(t, g)

	if got := g.Counters(bears, model.CounterKindPlusOnePlusOne); got != 3 {
		t.Errorf("Counters(Grizzly Bears, +1/+1) = %d, want 3", got)
	}
	if got := g.PoisonCounters(1); got != 3 {
		t.Errorf("PoisonCounters(1) = %d, want 3", got)
	}
}

// TestRule701_34a_AnOpponentsVorinclexHalvesTheCountersProliferateGives checks 701.34a, 614.1a: with an opponent's Vorinclex, the one counter of each kind that
// proliferate adds is none.
func TestRule701_34a_AnOpponentsVorinclexHalvesTheCountersProliferateGives(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, atraxa)
	engine.PutOntoBattlefield(g, 1, vorinclex)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCounters(g, bears, model.CounterKindPlusOnePlusOne, 1)
	engine.GivePoisonCounters(g, 2, 1)

	mustProliferateWithAtraxa(t, g)

	if got := g.Counters(bears, model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Counters(Grizzly Bears, +1/+1) = %d, want 1", got)
	}
	if got := g.PoisonCounters(2); got != 1 {
		t.Errorf("PoisonCounters(2) = %d, want 1", got)
	}
}

// TestRule616_1_TheAffectedPermanentsControllerOrdersTheCounterReplacements checks 616.1, 616.1e, 122.6: player 0 would put one +1/+1 counter on their Vengeful Townsfolk with
// their own Vorinclex and player 1's on the battlefield. Both apply, and player 0, who controls the permanent, chooses the order, which decides the result: doubled then
// halved is one counter, halved then doubled none.
func TestRule616_1_TheAffectedPermanentsControllerOrdersTheCounterReplacements(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		ownFirst bool
		want     int
	}{
		{name: "the doubling first", ownFirst: true, want: 1},
		{name: "the halving first", want: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var first model.ObjectID
			var asked []choices.Choice
			g := mustNewGameInMainPhaseWith(t, replacementChooser(&first, &asked))
			own := engine.PutOntoBattlefield(g, 0, vorinclex)
			opponents := engine.PutOntoBattlefield(g, 1, vorinclex)
			first = opponents
			if tc.ownFirst {
				first = own
			}
			townsfolk := engine.PutOntoBattlefield(g, 0, "Vengeful Townsfolk")
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

			mustDestroyBears(t, g, bears)

			if len(asked) != 1 {
				t.Fatalf("replacement choices = %d, want 1: the second applies with nothing to choose", len(asked))
			}
			if c := asked[0]; c.Player != 0 || c.Object != townsfolk || len(c.Options) != 2 {
				t.Errorf("choice = %+v, want player 0 choosing one of two for Vengeful Townsfolk (%d)", c, townsfolk)
			}
			if got := g.Counters(townsfolk, model.CounterKindPlusOnePlusOne); got != tc.want {
				t.Errorf("Counters(Vengeful Townsfolk, +1/+1) = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestRule614_12_APlaneswalkerEnteringWithVorinclexEntersWithItsPrintedLoyalty checks 614.12, 614.4, 306.5b, 122.6: Eerie Ultimatum returns Vorinclex, Monstrous Raider
// and Liliana, Death's Majesty to the battlefield at once. Liliana enters with loyalty counters, a replacement effect of her entering (306.5b, 614.1c), which counts
// as counters put on her (122.6); Vorinclex's doubling isn't one of the continuous effects that already exist as she enters (614.12), so she has her printed loyalty, 5,
// whichever of the two is moved first.
func TestRule614_12_APlaneswalkerEnteringWithVorinclexEntersWithItsPrintedLoyalty(t *testing.T) {
	t.Parallel()

	const liliana = "Liliana, Death's Majesty"
	for _, tc := range []struct {
		name      string
		graveyard []string
	}{
		{name: "Vorinclex moved first", graveyard: []string{vorinclex, liliana}},
		{name: "Liliana moved first", graveyard: []string{liliana, vorinclex}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, choosingAll())
			for _, name := range tc.graveyard {
				engine.PutInGraveyard(g, 0, name)
			}

			mustCastEerieUltimatum(t, g)

			walker, ok := hasCardNamed(g, g.Permanents(0), liliana)
			if _, entered := hasCardNamed(g, g.Permanents(0), vorinclex); !ok || !entered {
				t.Fatalf("Permanents(0) = %q, want Vorinclex and Liliana", names(g, g.Permanents(0)))
			}
			if got := g.Counters(walker, model.CounterKindLoyalty); got != 5 {
				t.Errorf("Counters(Liliana, loyalty) = %d, want 5: Vorinclex entered at the same time", got)
			}
		})
	}
}

// TestRule616_1_TheAffectedPlayerOrdersTheCounterReplacements checks 616.1: for poison counters that player 0's Pestilent Syphoner gives player 2, with both players' Vorinclex
// on the battlefield, it is player 2, the affected player, who chooses the order.
func TestRule616_1_TheAffectedPlayerOrdersTheCounterReplacements(t *testing.T) {
	t.Parallel()

	var first model.ObjectID
	var asked []choices.Choice
	g := mustNewGameInMainPhaseWith(t, replacementChooser(&first, &asked))
	engine.PutOntoBattlefield(g, 0, vorinclex)
	first = engine.PutOntoBattlefield(g, 1, vorinclex)
	syphoner := engine.PutOntoBattlefield(g, 0, "Pestilent Syphoner")

	mustAttackUnblocked(t, g, model.Attack{Attacker: syphoner, Defender: 2})
	mustDealCombatDamage(t, g)

	if len(asked) != 1 || asked[0].Player != 2 {
		t.Fatalf("replacement choices = %+v, want one, made by player 2", asked)
	}
	if got := g.PoisonCounters(2); got != 0 {
		t.Errorf("PoisonCounters(2) = %d, want 0: halved to nothing, then doubled", got)
	}
}
