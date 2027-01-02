package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule305_6_BasicLandTapsForItsColor checks 305.6, 605.3b: a basic land has "{T}: Add [its mana symbol]"; activating it taps the land
// and adds the mana right away, without using the stack.
func TestRule305_6_BasicLandTapsForItsColor(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	island := mustPlayIsland(t, g)

	if err := g.TapForMana(0, island, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Island) returned unexpected error: %v", err)
	}

	if tapped, ok := g.IsTapped(island); !tapped || !ok {
		t.Errorf("IsTapped(Island) = %t, %t, want true, true", tapped, ok)
	}
	if got := g.ManaInPool(0, model.ColorBlue); got != 1 {
		t.Errorf("ManaInPool(0, %v) = %d, want 1", model.ColorBlue, got)
	}
	if got, ok := engine.PriorityPlayer(g); !ok || got != 0 {
		t.Errorf("PriorityPlayer() = %d, %t, want 0, true: a mana ability doesn't pass priority", got, ok)
	}
}

// TestRule107_5_TappedLandCantTapAgain checks 107.5, 118.3: a permanent that's already tapped can't be tapped again to pay a {T} cost.
func TestRule107_5_TappedLandCantTapAgain(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	island := mustPlayIsland(t, g)
	if err := g.TapForMana(0, island, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Island) returned unexpected error: %v", err)
	}

	if err := g.TapForMana(0, island, engine.ManaChoice{}); !errors.Is(err, engine.ErrTapped) {
		t.Errorf("second TapForMana(0, Island) error = %v, want %v", err, engine.ErrTapped)
	}
	if got := g.ManaInPool(0, model.ColorBlue); got != 1 {
		t.Errorf("ManaInPool(0, %v) = %d, want 1", model.ColorBlue, got)
	}
}

// TestRule500_5_ManaPoolEmptiesAtEndOfStep checks 106.4, 500.5: unspent mana empties from every mana pool as a step or phase ends.
func TestRule500_5_ManaPoolEmptiesAtEndOfStep(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	island := mustPlayIsland(t, g)
	if err := g.TapForMana(0, island, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Island) returned unexpected error: %v", err)
	}

	passAll(t, g) // the precombat main phase ends

	if got := g.ManaInPool(0, model.ColorBlue); got != 0 {
		t.Errorf("ManaInPool(0, %v) after the main phase ended = %d, want 0", model.ColorBlue, got)
	}
}

// TestRule502_3_ActivePlayerUntapsTheirPermanents checks 502.3: in their untap step the active player untaps their permanents, and only theirs.
func TestRule502_3_ActivePlayerUntapsTheirPermanents(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	island := mustPlayIsland(t, g)
	if err := g.TapForMana(0, island, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Island) returned unexpected error: %v", err)
	}

	for g.ActivePlayer() == 0 {
		passAll(t, g)
	}
	if tapped, ok := g.IsTapped(island); !tapped || !ok {
		t.Fatalf("IsTapped(Island) on player 1's turn = %t, %t, want true, true: player 1's untap step doesn't untap player 0's permanents", tapped, ok)
	}

	for g.ActivePlayer() != 0 {
		passAll(t, g)
	}
	if tapped, ok := g.IsTapped(island); tapped || !ok {
		t.Errorf("IsTapped(Island) on player 0's next turn = %t, %t, want false, true", tapped, ok)
	}
}

// TestRule605_3a_ManaAbilitiesNeedPriority checks 605.3a: a player may activate a mana ability whenever they have priority; with no spell to cast yet, only then.
func TestRule605_3a_ManaAbilitiesNeedPriority(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	island := mustPlayIsland(t, g)
	mustPass(t, g, 0) // player 1 has priority

	if err := g.TapForMana(0, island, engine.ManaChoice{}); !errors.Is(err, engine.ErrNoPriority) {
		t.Errorf("TapForMana(0, Island) without priority error = %v, want %v", err, engine.ErrNoPriority)
	}
	if got := g.ManaInPool(0, model.ColorBlue); got != 0 {
		t.Errorf("ManaInPool(0, %v) = %d, want 0", model.ColorBlue, got)
	}
}

// TestRule117_4_ActivatingAManaAbilityRestartsThePasses checks 117.3c, 117.4: a step ends only once all players pass in succession,
// so a player who activates a mana ability between two passes makes the passes count again from them.
func TestRule117_4_ActivatingAManaAbilityRestartsThePasses(t *testing.T) {
	t.Parallel()

	g := newStockedGame(t)
	forest := engine.PutOntoBattlefield(g, 1, "Forest")

	mustPass(t, g, 0) // player 0 passes in their upkeep
	if err := g.TapForMana(1, forest, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(1, Forest) returned unexpected error: %v", err)
	}
	mustPass(t, g, 1) // player 1
	mustPass(t, g, 2) // player 2
	mustPass(t, g, 3) // player 3

	if got := g.Step(); got != model.StepUpkeep {
		t.Errorf("Step() = %v, want %v: player 0 hasn't passed since player 1 acted", got, model.StepUpkeep)
	}
	if got, ok := engine.PriorityPlayer(g); !ok || got != 0 {
		t.Errorf("PriorityPlayer() = %d, %t, want 0, true", got, ok)
	}
}

// TestRule605_1a_ArtifactTapsForMana checks 605.1a, 106.1b: a nonland permanent can have a mana ability too; Sol Ring's "{T}: Add {C}{C}" adds two colorless mana.
func TestRule605_1a_ArtifactTapsForMana(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustCastWithManaInPool(t, g, 0, "Sol Ring", model.ColorColorless)
	passAll(t, g) // Sol Ring resolves
	solRing := mustFindPermanent(t, g, 0, "Sol Ring")

	if err := g.TapForMana(0, solRing, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Sol Ring) returned unexpected error: %v", err)
	}

	if tapped, ok := g.IsTapped(solRing); !tapped || !ok {
		t.Errorf("IsTapped(Sol Ring) = %t, %t, want true, true", tapped, ok)
	}
	if got := g.ManaInPool(0, model.ColorColorless); got != 2 {
		t.Errorf("ManaInPool(0, %v) = %d, want 2", model.ColorColorless, got)
	}
}

// mustFindPermanent returns the ID of a permanent with the name that the player controls.
func mustFindPermanent(t *testing.T, g *engine.Game, p model.PlayerID, name string) model.ObjectID {
	t.Helper()

	for _, id := range g.Permanents(p) {
		if g.Name(id) == name {
			return id
		}
	}
	t.Fatalf("Permanents(%d) = %q, want a %s", p, permanentNames(g, p), name)
	return 0
}

// TestRule605_1a_ManaChoiceNamesAManaAbility checks 605.1a, 605.3a: a mana ability is activated by naming it among the permanent's abilities,
// so naming one the permanent doesn't have is illegal and is undone (605.3a, 734); the permanent stays untapped.
func TestRule605_1a_ManaChoiceNamesAManaAbility(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	island := mustPlayIsland(t, g)

	for _, ability := range []int{1, -1} {
		if err := g.TapForMana(0, island, engine.ManaChoice{Ability: ability}); !errors.Is(err, engine.ErrNoManaAbility) {
			t.Errorf("TapForMana(0, Island, {Ability: %d}) error = %v, want %v", ability, err, engine.ErrNoManaAbility)
		}
	}
	if tapped, _ := g.IsTapped(island); tapped {
		t.Errorf("IsTapped(Island) after an illegal activation = true, want false")
	}
}

// TestRule106_1a_AnyColorAddsTheChosenColor checks 106.1a, 605.3b: Birds of Paradise's "{T}: Add one mana of any color" adds one mana of the color its controller chooses.
func TestRule106_1a_AnyColorAddsTheChosenColor(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	birds := engine.PutOntoBattlefield(g, 0, "Birds of Paradise")

	if err := g.TapForMana(0, birds, engine.ManaChoice{Color: model.ColorRed}); err != nil {
		t.Fatalf("TapForMana(0, Birds of Paradise, {Color: %v}) returned unexpected error: %v", model.ColorRed, err)
	}

	if got := g.ManaInPool(0, model.ColorRed); got != 1 {
		t.Errorf("ManaInPool(0, %v) = %d, want 1", model.ColorRed, got)
	}
}

// TestRule106_1a_AnyColorIsOneOfTheFive checks 106.1a, 106.1b, 605.3b: the color Birds of Paradise's controller chooses for its mana is one of the five colors:
// colorless isn't a color, and a color must be chosen.
func TestRule106_1a_AnyColorIsOneOfTheFive(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		color   model.Color
		wantErr error
	}{
		{name: "colorless", color: model.ColorColorless, wantErr: engine.ErrColorCantBeAdded},
		{name: "no_choice", wantErr: engine.ErrNoColorChosen},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			birds := engine.PutOntoBattlefield(g, 0, "Birds of Paradise")

			if err := g.TapForMana(0, birds, engine.ManaChoice{Color: tc.color}); !errors.Is(err, tc.wantErr) {
				t.Errorf("TapForMana(0, Birds of Paradise, {Color: %v}) error = %v, want %v", tc.color, err, tc.wantErr)
			}
		})
	}
}

// TestRule106_7_ManaOfAColorALandAnOpponentControlsCouldProduce checks 106.7, 605.3b: Fellwar Stone's "{T}: Add one mana of any color that a land an opponent controls could produce"
// adds one mana of a color the mana abilities of those lands could add, which its controller chooses: an opponent's Swamp lets it add {B}.
func TestRule106_7_ManaOfAColorALandAnOpponentControlsCouldProduce(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	stone := engine.PutOntoBattlefield(g, 0, "Fellwar Stone")
	engine.PutOntoBattlefield(g, 3, "Swamp")

	if err := g.TapForMana(0, stone, engine.ManaChoice{Color: model.ColorBlack}); err != nil {
		t.Fatalf("TapForMana(0, Fellwar Stone, {Color: %v}) returned unexpected error: %v", model.ColorBlack, err)
	}

	if got := g.ManaInPool(0, model.ColorBlack); got != 1 {
		t.Errorf("ManaInPool(0, %v) = %d, want 1", model.ColorBlack, got)
	}
}

// TestRule106_7_OnlyAColorALandAnOpponentControlsCouldProduce checks 106.7, 605.3b: Fellwar Stone's controller chooses among the colors their opponents' lands could produce,
// not those of their own lands, and must choose one. Player 0 controls a Mountain, and its opponents an Island and a Swamp.
func TestRule106_7_OnlyAColorALandAnOpponentControlsCouldProduce(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		color   model.Color
		wantErr error
	}{
		{name: "color_of_your_own_land", color: model.ColorRed, wantErr: engine.ErrColorCantBeAdded},
		{name: "no_choice", wantErr: engine.ErrNoColorChosen},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			stone := engine.PutOntoBattlefield(g, 0, "Fellwar Stone")
			engine.PutOntoBattlefield(g, 0, "Mountain")
			engine.PutOntoBattlefield(g, 1, "Island")
			engine.PutOntoBattlefield(g, 3, "Swamp")

			if err := g.TapForMana(0, stone, engine.ManaChoice{Color: tc.color}); !errors.Is(err, tc.wantErr) {
				t.Errorf("TapForMana(0, Fellwar Stone, {Color: %v}) error = %v, want %v", tc.color, err, tc.wantErr)
			}
		})
	}
}

// TestRule106_7_NoColorALandAnOpponentControlsCouldProduce checks 106.7: when no land an opponent controls could produce a color, Fellwar Stone adds no mana.
func TestRule106_7_NoColorALandAnOpponentControlsCouldProduce(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	stone := engine.PutOntoBattlefield(g, 0, "Fellwar Stone")
	engine.PutOntoBattlefield(g, 0, "Swamp")

	if err := g.TapForMana(0, stone, engine.ManaChoice{Color: model.ColorBlack}); err != nil {
		t.Fatalf("TapForMana(0, Fellwar Stone, {Color: %v}) returned unexpected error: %v", model.ColorBlack, err)
	}

	if got := g.ManaInPool(0, model.ColorBlack); got != 0 {
		t.Errorf("ManaInPool(0, %v) = %d, want 0", model.ColorBlack, got)
	}
}
