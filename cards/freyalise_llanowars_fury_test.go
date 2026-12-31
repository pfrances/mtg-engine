package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// freyalise is a game in which player 0 has Freyalise, Llanowar's Fury with that much loyalty, then the permanents.
func freyalise(t *testing.T, loyalty int, permanents ...engine.Permanent) *engine.Game {
	t.Helper()

	walker := engine.Permanent{Card: "Freyalise, Llanowar's Fury", Counters: model.CountersOf(model.CounterKindLoyalty, loyalty)}
	return mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest", "Forest", "Forest")}, {Life: 20, Library: engine.NewLibrary("Forest", "Forest", "Forest")}},
		Battlefield: append([]engine.Permanent{walker}, permanents...),
	})
}

// TestFreyaliseCreatesAnElfDruidThatAddsGreenMana checks "+2: Create a 1/1 green Elf Druid creature token with "{T}: Add {G}."".
func TestFreyaliseCreatesAnElfDruidThatAddsGreenMana(t *testing.T) {
	t.Parallel()

	g := freyalise(t, 3)

	mustActivateAndResolve(t, g, "Freyalise, Llanowar's Fury", 0)

	elf := mustPermanentNamed(t, g, 0, "Elf Druid Token")
	if elf.Power != 1 || elf.Toughness != 1 || elf.Colors != model.NewColors(model.ColorGreen) {
		t.Errorf("the token is a %d/%d of colors %v, want a 1/1 green", elf.Power, elf.Toughness, elf.Colors)
	}
	mustPassTo(t, g, 5, model.StepPrecombatMain)
	if err := g.TapForMana(0, elf.ID, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Elf Druid) returned unexpected error: %v", err)
	}
	if got := mustPlayer(t, g, 0).ManaPool[model.ColorGreen]; got != 1 {
		t.Errorf("Player(0).ManaPool[Green] = %d, want 1", got)
	}
}

// TestFreyaliseDestroysAnArtifactOrEnchantment checks "−2: Destroy target artifact or enchantment.".
func TestFreyaliseDestroysAnArtifactOrEnchantment(t *testing.T) {
	t.Parallel()

	g := freyalise(t, 3, theirs("Sol Ring")...)

	mustActivateAndResolve(t, g, "Freyalise, Llanowar's Fury", 1, model.TargetObject(mustPermanentNamed(t, g, 1, "Sol Ring").ID))

	if got := countNamed(g, 1, "Sol Ring"); got != 0 {
		t.Errorf("player 1 controls %d Sol Ring, want it destroyed", got)
	}
}

// TestFreyaliseDrawsACardForEachGreenCreatureYouControl checks "−6: Draw a card for each green creature you control.": neither a red creature of yours nor a green one of your opponent's counts.
func TestFreyaliseDrawsACardForEachGreenCreatureYouControl(t *testing.T) {
	t.Parallel()

	g := freyalise(t, 6, append(permanentsNamed("Grizzly Bears", "Llanowar Elves", "Hill Giant"), theirs("Grizzly Bears")...)...)

	mustActivateAndResolve(t, g, "Freyalise, Llanowar's Fury", 2)

	if got := len(g.Hand(0)); got != 2 {
		t.Errorf("Hand(0) has %d cards, want 2", got)
	}
}

// TestFreyaliseCanBeYourCommander checks "Freyalise, Llanowar's Fury can be your commander.".
func TestFreyaliseCanBeYourCommander(t *testing.T) {
	t.Parallel()

	catalog, err := sharedCatalog()
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}

	if err := engine.CheckCommanders(model.FormatCommander, []string{"Freyalise, Llanowar's Fury"}, catalog); err != nil {
		t.Errorf("CheckCommanders(Commander, Freyalise) = %v, want nil", err)
	}
}
