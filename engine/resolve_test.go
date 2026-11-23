package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestRule608_2c_InstantFollowsItsInstructionsThenGoesToTheGraveyard checks 608.2c, 608.2n: an instant spell resolving follows its instructions in order
// (Steady Progress: proliferate, then draw a card), then is put into its owner's graveyard.
func TestRule608_2c_InstantFollowsItsInstructionsThenGoesToTheGraveyard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.GivePoisonCounters(g, 1, 1)
	hand := len(g.Hand(0))
	mustCastWithFloatingMana(t, g, 0, "Steady Progress", engine.ColorBlue, engine.ColorBlue, engine.ColorBlue)

	passAll(g)

	if got := g.PoisonCounters(1); got != 2 {
		t.Errorf("PoisonCounters(1) after Steady Progress proliferated = %d, want 2", got)
	}
	if got, want := len(g.Hand(0)), hand+1; got != want {
		t.Errorf("len(Hand(0)) after Steady Progress resolved = %d, want %d: it drew a card", got, want)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Steady Progress"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

// TestRule601_2c_SpellTargetsWhatItsCasterChooses checks 601.2c, 115.1a, 608.2c: the caster of Swords to Plowshares chooses its target as they cast it,
// and as it resolves it exiles that creature, whose controller gains life equal to its power.
func TestRule601_2c_SpellTargetsWhatItsCasterChooses(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 2, "Grizzly Bears")

	spell := mustCastWith(t, g, 0, "Swords to Plowshares", engine.CastChoices{Targets: []engine.Target{engine.TargetObject(bears)}}, engine.ColorWhite)

	if got, want := g.Targets(spell), []engine.Target{engine.TargetObject(bears)}; !slices.Equal(got, want) {
		t.Errorf("Targets(Swords to Plowshares) = %v, want %v", got, want)
	}
	passAll(g)
	if got := permanentNames(g, 1); len(got) != 0 {
		t.Errorf("Permanents(1) = %q, want empty: Grizzly Bears is exiled", got)
	}
	if got, want := names(g, g.Exile()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
	if got := g.Life(1); got != 42 {
		t.Errorf("Life(1) = %d, want 42: its controller gains life equal to its power", got)
	}
	if got := permanentNames(g, 2); len(got) != 1 {
		t.Errorf("Permanents(2) = %q, want the Grizzly Bears that wasn't targeted", got)
	}
}

// TestRule601_2c_CantCastWithoutLegalTargets checks 601.2c, 115.1, 601.2: the caster must choose one legal target for each instance of the word "target",
// here a creature on the battlefield for Swords to Plowshares; otherwise the casting is illegal and the game returns to the moment before it (734): the card stays in hand and no mana is spent.
func TestRule601_2c_CantCastWithoutLegalTargets(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		targets func(g *engine.Game) []engine.Target
		want    error
	}{
		{name: "no_target", targets: func(*engine.Game) []engine.Target { return nil }, want: engine.ErrWrongNumberOfTargets},
		{name: "two_targets", targets: func(g *engine.Game) []engine.Target {
			bears := engine.TargetObject(engine.PutOntoBattlefield(g, 1, "Grizzly Bears"))
			return []engine.Target{bears, bears}
		}, want: engine.ErrWrongNumberOfTargets},
		{name: "not_a_creature", targets: func(g *engine.Game) []engine.Target {
			return []engine.Target{engine.TargetObject(engine.PutOntoBattlefield(g, 1, "Sol Ring"))}
		}, want: engine.ErrIllegalTarget},
		{name: "creature_card_in_hand", targets: func(g *engine.Game) []engine.Target {
			return []engine.Target{engine.TargetObject(engine.PutInHand(g, 1, "Grizzly Bears")[0])}
		}, want: engine.ErrIllegalTarget},
		{name: "a_player", targets: func(*engine.Game) []engine.Target { return []engine.Target{engine.TargetPlayer(1)} }, want: engine.ErrIllegalTarget},
		{name: "no_such_object", targets: func(*engine.Game) []engine.Target { return []engine.Target{engine.TargetObject(9999)} }, want: engine.ErrIllegalTarget},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			targets := tc.targets(g)
			id := engine.PutInHand(g, 0, "Swords to Plowshares")[0]
			engine.AddMana(g, 0, engine.ColorWhite)

			if err := g.CastSpell(0, id, engine.CastChoices{Targets: targets}); !errors.Is(err, tc.want) {
				t.Errorf("CastSpell(0, Swords to Plowshares, %v) error = %v, want %v", targets, err, tc.want)
			}
			if got := names(g, g.Hand(0)); !slices.Contains(got, "Swords to Plowshares") {
				t.Errorf("Hand(0) = %q, want it to hold Swords to Plowshares", got)
			}
			if got := g.ManaInPool(0, engine.ColorWhite); got != 1 {
				t.Errorf("ManaInPool(0, %v) = %d, want 1", engine.ColorWhite, got)
			}
		})
	}
}

// TestRule608_2b_SpellWithAllItsTargetsIllegalDoesntResolve checks 608.2b, 400.7: Swords to Plowshares' target leaves the battlefield before it resolves,
// so its only target is illegal: it doesn't resolve, and is put into its owner's graveyard without its controller gaining life.
func TestRule608_2b_SpellWithAllItsTargetsIllegalDoesntResolve(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastWith(t, g, 0, "Swords to Plowshares", engine.CastChoices{Targets: []engine.Target{engine.TargetObject(bears)}}, engine.ColorWhite)
	engine.ExilePermanent(g, bears)

	passAll(g)

	if got := g.Life(1); got != 40 {
		t.Errorf("Life(1) = %d, want 40: Swords to Plowshares didn't resolve", got)
	}
	if got, want := names(g, g.Exile()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Swords to Plowshares"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

// TestRule701_6a_CounteredSpellGoesToItsOwnersGraveyard checks 701.6a: Counterspell counters the spell it targets, which is removed from the stack
// and put into its owner's graveyard without resolving.
func TestRule701_6a_CounteredSpellGoesToItsOwnersGraveyard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	ring := mustCastWith(t, g, 0, "Sol Ring", engine.CastChoices{}, engine.ColorColorless)
	g.PassPriority() // player 1 receives priority
	mustCastWith(t, g, 1, "Counterspell", engine.CastChoices{Targets: []engine.Target{engine.TargetObject(ring)}}, engine.ColorBlue, engine.ColorBlue)

	passAll(g) // Counterspell resolves

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %q, want empty", got)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	if got, want := names(g, g.Graveyard(1)), []string{"Counterspell"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
	if got := permanentNames(g, 0); len(got) != 0 {
		t.Errorf("Permanents(0) = %q, want empty", got)
	}
}

// TestRule115_1_TargetRestrictedByWhoControlsIt checks 115.1, 601.2c, 109.5: Infectious Bite's first target must be a creature its caster controls,
// and its second one a creature they don't control.
func TestRule115_1_TargetRestrictedByWhoControlsIt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		mine, your engine.PlayerID // the controllers of the first and the second creature targeted
		want       error
	}{
		{name: "legal", mine: 0, your: 1},
		{name: "first_not_controlled_by_the_caster", mine: 2, your: 1, want: engine.ErrIllegalTarget},
		{name: "second_controlled_by_the_caster", mine: 0, your: 0, want: engine.ErrIllegalTarget},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			targets := []engine.Target{
				engine.TargetObject(engine.PutOntoBattlefield(g, tc.mine, "Grizzly Bears")),
				engine.TargetObject(engine.PutOntoBattlefield(g, tc.your, "Grizzly Bears")),
			}
			id := engine.PutInHand(g, 0, "Infectious Bite")[0]
			engine.AddMana(g, 0, engine.ColorGreen)
			engine.AddMana(g, 0, engine.ColorGreen)

			if err := g.CastSpell(0, id, engine.CastChoices{Targets: targets}); !errors.Is(err, tc.want) {
				t.Errorf("CastSpell(0, Infectious Bite, %v) error = %v, want %v", targets, err, tc.want)
			}
		})
	}
}
