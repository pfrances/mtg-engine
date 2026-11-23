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

// TestRule107_3a_CasterChoosesXAndPaysIt checks 107.3a, 601.2b, 601.2f, 115.1: the caster of Stroke of Genius, {X}{2}{U}, announces the value of X as they cast it
// and targets a player; X is part of its total cost, and stays the value announced while it resolves: the player it targets draws X cards.
func TestRule107_3a_CasterChoosesXAndPaysIt(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	hand := len(g.Hand(1))
	blue := []engine.Color{engine.ColorBlue, engine.ColorBlue, engine.ColorBlue, engine.ColorBlue, engine.ColorBlue}

	mustCastWith(t, g, 0, "Stroke of Genius", engine.CastChoices{Targets: []engine.Target{engine.TargetPlayer(1)}, X: 2}, blue...)
	if got := g.ManaInPool(0, engine.ColorBlue); got != 0 {
		t.Errorf("ManaInPool(0, %v) = %d, want 0: X=2 adds {2} to the cost", engine.ColorBlue, got)
	}
	passAll(g)

	if got, want := len(g.Hand(1)), hand+2; got != want {
		t.Errorf("len(Hand(1)) = %d, want %d", got, want)
	}
}

// TestRule107_3a_CantPayForX checks 107.3a, 601.2f, 118.3: X is part of the total cost, so a caster can't announce an X they can't pay for, nor a negative X.
func TestRule107_3a_CantPayForX(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		x    int
		want error
	}{
		{name: "too_large", x: 3, want: engine.ErrNotEnoughMana},
		{name: "negative", x: -1, want: engine.ErrIllegalX},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			id := engine.PutInHand(g, 0, "Stroke of Genius")[0]
			for range 5 {
				engine.AddMana(g, 0, engine.ColorBlue)
			}
			choices := engine.CastChoices{Targets: []engine.Target{engine.TargetPlayer(1)}, X: tc.x}

			if err := g.CastSpell(0, id, choices); !errors.Is(err, tc.want) {
				t.Errorf("CastSpell(0, Stroke of Genius, %+v) with 5 mana error = %v, want %v", choices, err, tc.want)
			}
		})
	}
}

// TestRule107_3_NoXForASpellWithoutX checks 107.3, 601.2b: a player announces a value for X only for a spell with {X} in its cost,
// so casting Grizzly Bears with an X other than 0 is illegal, even with the mana it would cost.
func TestRule107_3_NoXForASpellWithoutX(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	id := engine.PutInHand(g, 0, "Grizzly Bears")[0]
	for range 4 {
		engine.AddMana(g, 0, engine.ColorGreen)
	}

	if err := g.CastSpell(0, id, engine.CastChoices{X: 2}); !errors.Is(err, engine.ErrIllegalX) {
		t.Errorf("CastSpell(0, Grizzly Bears, X=2) error = %v, want %v", err, engine.ErrIllegalX)
	}
	if got := g.ManaInPool(0, engine.ColorGreen); got != 4 {
		t.Errorf("ManaInPool(0, G) = %d, want 4", got)
	}
}

// TestRule107_1b_NegativeAmountCountsAsZero checks 107.1b, 208.1: Giant Spider, a 2/4 with three -1/-1 counters, has power -1, so Swords to Plowshares
// has its controller gain 0 life, not lose 1: a calculation that determines the result of an effect and yields a negative number gives 0 instead.
func TestRule107_1b_NegativeAmountCountsAsZero(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	spider := engine.PutOntoBattlefield(g, 1, "Giant Spider")
	engine.PutCounters(g, spider, engine.CounterKindMinusOneMinusOne, 3)
	mustCastWith(t, g, 0, "Swords to Plowshares", engine.CastChoices{Targets: []engine.Target{engine.TargetObject(spider)}}, engine.ColorWhite)

	passAll(g)

	if got := g.Life(1); got != 40 {
		t.Errorf("Life(1) = %d, want 40: Giant Spider's power is -1", got)
	}
}

// twoCreatures is what a test-only spell targeting two creatures targets.
func twoCreatures() []engine.TargetSpec {
	creature := engine.TargetSpec{Kind: engine.TargetKindPermanent, Filter: engine.ObjectFilter{Types: engine.NewTypeSet(engine.CardTypeCreature)}}
	return []engine.TargetSpec{creature, creature}
}

// mustCastTestSpell has player 0 cast a test-only instant, costing nothing, with the ability, targeting the objects.
func mustCastTestSpell(t *testing.T, g *engine.Game, ability engine.Ability, targets ...engine.ObjectID) {
	t.Helper()

	def := &engine.CardDef{Name: "Test Spell", Types: engine.NewTypeSet(engine.CardTypeInstant), Abilities: []engine.Ability{ability}}
	choices := engine.CastChoices{}
	for _, id := range targets {
		choices.Targets = append(choices.Targets, engine.TargetObject(id))
	}
	if err := g.CastSpell(0, engine.PutCardInHand(g, 0, def), choices); err != nil {
		t.Fatalf("CastSpell(0, Test Spell, %+v) returned unexpected error: %v", choices, err)
	}
}

// TestRule608_2b_EffectDoesntActOnItsIllegalTarget checks 608.2b, 400.7: a spell that exiles each of two target creatures, one of which has left the battlefield,
// exiles only the other: the card of the one that left isn't exiled a second time.
func TestRule608_2b_EffectDoesntActOnItsIllegalTarget(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	spider := engine.PutOntoBattlefield(g, 1, "Giant Spider")
	mustCastTestSpell(t, g, engine.Ability{
		Targets: twoCreatures(),
		Effects: []engine.Effect{{Kind: engine.EffectKindExile, Target: 0}, {Kind: engine.EffectKindExile, Target: 1}},
	}, bears, spider)
	engine.ExilePermanent(g, bears)

	passAll(g)

	if got, want := names(g, g.Exile()), []string{"Grizzly Bears", "Giant Spider"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
}

// TestRule608_2b_EffectGetsNoInformationFromItsIllegalTarget checks 608.2b: a spell with two target creatures, one of which has left the battlefield,
// neither has that one's controller gain life, nor uses its power: its caster gains life equal to it, so 0.
func TestRule608_2b_EffectGetsNoInformationFromItsIllegalTarget(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	spider := engine.PutOntoBattlefield(g, 1, "Giant Spider")
	bears := engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	mustCastTestSpell(t, g, engine.Ability{
		Targets: twoCreatures(),
		Effects: []engine.Effect{
			{Kind: engine.EffectKindGainLife, Players: engine.PlayersTargetController, Target: 1, Amount: engine.Fixed(3)},
			{Kind: engine.EffectKindGainLife, Amount: engine.PowerOfTarget(1)},
		},
	}, spider, bears)
	engine.ExilePermanent(g, bears)

	passAll(g)

	if got := g.Life(2); got != 40 {
		t.Errorf("Life(2) = %d, want 40: Grizzly Bears' controller gains no life", got)
	}
	if got := g.Life(0); got != 40 {
		t.Errorf("Life(0) = %d, want 40: Grizzly Bears' power isn't used", got)
	}
}

// TestRule400_7_ObjectThatLeftItsZoneDoesntMoveAgain checks 400.7, 608.2b: a spell that destroys its target creature, then exiles it,
// exiles nothing: the creature it targeted, legal as the spell began to resolve, became a new object as it went to the graveyard, which the spell doesn't know.
func TestRule400_7_ObjectThatLeftItsZoneDoesntMoveAgain(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastTestSpell(t, g, engine.Ability{
		Targets: twoCreatures()[:1],
		Effects: []engine.Effect{{Kind: engine.EffectKindDestroy}, {Kind: engine.EffectKindExile}},
	}, bears)

	passAll(g)

	if got, want := names(g, g.Graveyard(1)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
	if got := names(g, g.Exile()); len(got) != 0 {
		t.Errorf("Exile() = %q, want empty", got)
	}
}
