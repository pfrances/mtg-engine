package engine_test

// Megrim: "Whenever an opponent discards a card, this enchantment deals 2 damage to that player."
// Marauding Mako: "Whenever you discard one or more cards, put that many +1/+1 counters on this creature."
// Mind Rot: "Target player discards two cards." Careful Study: "Draw two cards, then discard two cards."
// Library of Leng: "If an effect causes you to discard a card, discard it, but you may put it on top of your library instead of into your graveyard."
// Surly Badgersaur: "Whenever you discard a creature card, put a +1/+1 counter on this creature."
// Thrill of Possibility: "As an additional cost to cast this spell, discard a card. Draw two cards."

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule603_2c_AnAbilityTriggersOnceForEachCardDiscarded checks 603.2c, 701.9a: two cards discarded at once by Mind Rot trigger Megrim twice,
// and Megrim's controller discarding none of them, only the opponent is dealt damage.
func TestRule603_2c_AnAbilityTriggersOnceForEachCardDiscarded(t *testing.T) {
	t.Parallel()

	s := discardStart("Mind Rot", nil, nil, []string{"Forest", "Forest"}, nil)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Megrim"})
	g := mustStartAt(t, engine.Config{}, s)

	mustCastDiscardSpell(t, g, engine.CastChoices{Targets: oneEach(model.Target{Player: 1})})

	if got := []int{g.Life(0), g.Life(1)}; got[0] != 20 || got[1] != 16 {
		t.Errorf("life totals = %v, want [20 16]", got)
	}
}

// TestRule603_2_AnAbilityNamingOpponentsIgnoresItsControllersDiscard checks 603.2: Megrim's controller discarding two cards to Mind Rot triggers nothing.
func TestRule603_2_AnAbilityNamingOpponentsIgnoresItsControllersDiscard(t *testing.T) {
	t.Parallel()

	s := discardStart("Mind Rot", []string{"Forest", "Forest"}, nil, nil, nil)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Megrim"})
	g := mustStartAt(t, engine.Config{}, s)

	mustCastDiscardSpell(t, g, engine.CastChoices{Targets: oneEach(model.Target{Player: 0})})

	if got := []int{g.Life(0), g.Life(1)}; got[0] != 20 || got[1] != 20 {
		t.Errorf("life totals = %v, want [20 20]", got)
	}
}

// TestRule603_2c_OneOrMoreCardsDiscardedAtOnceTriggerItOnce checks 603.2c: the two cards Careful Study has its caster discard at once trigger
// Marauding Mako a single time, and both count.
func TestRule603_2c_OneOrMoreCardsDiscardedAtOnceTriggerItOnce(t *testing.T) {
	t.Parallel()

	s := discardStart("Careful Study", nil, []string{"Forest", "Forest"}, nil, nil)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Marauding Mako"})
	g := mustStartAt(t, engine.Config{}, s)

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(Careful Study) returned unexpected error: %v", err)
	}
	passAll(t, g)
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("%d objects on the stack after the discard, want Marauding Mako's ability", got)
	}
	resolveStack(t, g)

	if got := g.Counters(permanentNamed(g, 0, "Marauding Mako"), model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Marauding Mako has %d +1/+1 counters, want 2", got)
	}
}

// TestRule701_9a_ACardDiscardedAsACostIsDiscarded checks 701.9a, 601.2h: the card discarded to cast Thrill of Possibility triggers Marauding Mako
// as it is paid, above the spell.
func TestRule701_9a_ACardDiscardedAsACostIsDiscarded(t *testing.T) {
	t.Parallel()

	s := discardStart("Thrill of Possibility", []string{"Forest"}, []string{"Island", "Island"}, nil, nil)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Marauding Mako"})
	g := mustStartAt(t, engine.Config{}, s)

	if err := g.CastSpell(0, g.Hand(0)[0], naming(g.Hand(0)[1])); err != nil {
		t.Fatalf("CastSpell(Thrill of Possibility) returned unexpected error: %v", err)
	}
	if got := len(g.Stack()); got != 2 {
		t.Fatalf("%d objects on the stack once the cost is paid, want the spell and Marauding Mako's ability", got)
	}
	resolveStack(t, g)

	if got := g.Counters(permanentNamed(g, 0, "Marauding Mako"), model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Marauding Mako has %d +1/+1 counters, want 1", got)
	}
}

// TestRule514_1_ACardDiscardedForHandSizeIsDiscarded checks 514.1, 514.3a: the card its opponent discards in their cleanup step triggers Megrim,
// whose ability is put on the stack then.
func TestRule514_1_ACardDiscardedForHandSizeIsDiscarded(t *testing.T) {
	t.Parallel()

	eight := []string{"Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest"}
	g := mustStartAt(t, engine.Config{}, engine.Start{
		Turn: 4, Active: 1, Step: model.StepEnd,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20, Hand: eight}},
		Battlefield: []engine.Permanent{{Card: "Megrim"}},
	})

	passAll(t, g)
	if got := g.Step(); got != model.StepCleanup || len(g.Stack()) != 1 {
		t.Fatalf("step %v with %d objects on the stack, want Megrim's ability in the cleanup step", got, len(g.Stack()))
	}
	resolveStack(t, g)

	if got := g.Life(1); got != 18 {
		t.Errorf("Life(1) = %d, want 18", got)
	}
}

// TestRule614_1a_ACardDiscardedByAnEffectMayGoElsewhereAndIsStillDiscarded checks 614.1a, 701.9a: player 1, told by Mind Rot to discard, puts the cards
// on top of their library with Library of Leng, and Megrim triggers for each all the same.
func TestRule614_1a_ACardDiscardedByAnEffectMayGoElsewhereAndIsStillDiscarded(t *testing.T) {
	t.Parallel()

	s := discardStart("Mind Rot", nil, nil, []string{"Grizzly Bears", "Hill Giant"}, []string{"Island"})
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Megrim"}, engine.Permanent{Card: "Library of Leng", Owner: 1, EnteredUnder: 1})
	g := mustStartAt(t, engine.Config{Chooser: onTopInstead()}, s)

	mustCastDiscardSpell(t, g, engine.CastChoices{Targets: oneEach(model.Target{Player: 1})})

	if got := names(g, g.Graveyard(1)); len(got) != 0 {
		t.Errorf("Graveyard(1) = %q, want empty", got)
	}
	top := sorted(g, g.Library(1)[1:])
	if want := []string{"Grizzly Bears", "Hill Giant"}; !slices.Equal(top, want) || len(g.Library(1)) != 3 {
		t.Errorf("top of Library(1) = %q of %d cards, want %q of 3", top, len(g.Library(1)), want)
	}
	if got := g.Life(1); got != 16 {
		t.Errorf("Life(1) = %d, want 16", got)
	}
}

// TestRule614_1a_ADiscardThatIsNotAnEffectsGoesToTheGraveyard checks 614.1a, 601.2h: Library of Leng offers nothing for the card its controller
// discards to cast Thrill of Possibility, which is a cost.
func TestRule614_1a_ADiscardThatIsNotAnEffectsGoesToTheGraveyard(t *testing.T) {
	t.Parallel()

	s := discardStart("Thrill of Possibility", []string{"Forest"}, []string{"Island", "Island"}, nil, nil)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Library of Leng"})
	g := mustStartAt(t, engine.Config{Chooser: onTopInstead()}, s)

	if err := g.CastSpell(0, g.Hand(0)[0], naming(g.Hand(0)[1])); err != nil {
		t.Fatalf("CastSpell(Thrill of Possibility) returned unexpected error: %v", err)
	}

	if got, want := names(g, g.Graveyard(0)), []string{"Forest"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

// TestRule701_9c_ACardDiscardedIntoAHiddenZoneHasNoCharacteristics checks 701.9c: Surly Badgersaur doesn't see a creature card in the one Careful Study
// has its controller discard onto their library, as it does in one discarded into the graveyard, while Marauding Mako, which asks nothing of the cards, sees both.
func TestRule701_9c_ACardDiscardedIntoAHiddenZoneHasNoCharacteristics(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		onTop    bool
		counters int // Surly Badgersaur's
	}{
		{name: "put_in_graveyard", counters: 1},
		{name: "put_on_library", onTop: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			chooser := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
				switch {
				case c.Purpose.Action == model.ActionDiscard:
					return pickNamed("Grizzly Bears", "Forest")(v, c)
				case c.Purpose.Action == model.ActionPutDiscardOnTop && !tc.onTop:
					return []int{}
				}
				return nil
			}}
			s := discardStart("Careful Study", []string{"Grizzly Bears"}, []string{"Forest", "Forest"}, nil, nil)
			s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Surly Badgersaur"}, engine.Permanent{Card: "Marauding Mako"}, engine.Permanent{Card: "Library of Leng"})
			g := mustStartAt(t, engine.Config{Chooser: chooser}, s)

			mustCastDiscardSpell(t, g, engine.CastChoices{})

			if got := g.Counters(permanentNamed(g, 0, "Surly Badgersaur"), model.CounterKindPlusOnePlusOne); got != tc.counters {
				t.Errorf("Surly Badgersaur has %d +1/+1 counters, want %d", got, tc.counters)
			}
			if got := g.Counters(permanentNamed(g, 0, "Marauding Mako"), model.CounterKindPlusOnePlusOne); got != 2 {
				t.Errorf("Marauding Mako has %d +1/+1 counters, want 2", got)
			}
		})
	}
}

// TestRule401_4_CardsDiscardedOntoALibraryAtOnceAreArrangedByTheirOwner checks 401.4: of the three cards player 1 discards at random to Burning Inquiry,
// the two they put on top of their library with Library of Leng go there in the order they choose, the reverse of the one offered; no one else is asked.
func TestRule401_4_CardsDiscardedOntoALibraryAtOnceAreArrangedByTheirOwner(t *testing.T) {
	t.Parallel()

	var asked []model.PlayerID
	var offered []model.ObjectID
	put := 0
	chooser := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionPutDiscardOnTop {
			if put++; put > 2 {
				return []int{}
			}
			return []int{0}
		}
		if c.Purpose.Action == model.ActionPutOnTop {
			asked = append(asked, c.Player)
			for _, o := range c.Options {
				offered = append(offered, o.Object)
			}
			return []int{1, 0}
		}
		return nil
	}}
	s := discardStart("Burning Inquiry", nil, []string{"Swamp", "Swamp", "Swamp"}, []string{"Forest", "Island", "Plains"}, []string{"Mountain", "Mountain", "Mountain"})
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Library of Leng", Owner: 1, EnteredUnder: 1})
	g := mustStartAt(t, engine.Config{Chooser: chooser}, s)

	mustCastDiscardSpell(t, g, engine.CastChoices{})

	if want := []model.PlayerID{1}; !slices.Equal(asked, want) || len(offered) != 2 {
		t.Fatalf("players %v asked to arrange %d cards, want %v asked to arrange 2", asked, len(offered), want)
	}
	// The top of a library is its last card, and the first one chosen goes there.
	if got := g.Library(1); !slices.Equal(got[len(got)-2:], offered) {
		t.Errorf("Library(1) = %v, with %v offered for ordering, want those two on top in the reverse order", got, offered)
	}
}

// onTopInstead is a chooser that puts every card it may on top of its library instead of discarding it into the graveyard.
func onTopInstead() picker {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionPutDiscardOnTop {
			return nil
		}
		return []int{0}
	}}
}

// A trigger's intervening "if" that reads the cards discarded this turn counts the one that triggers it (603.4), whether an effect, a cost or the cleanup step discards it.
func TestRule603_4_ADiscardTriggerCountsTheCardThatTriggersIt(t *testing.T) {
	t.Parallel()

	discardedThisTurn := func(v model.View, _ model.List[model.Discarded]) bool { return v.CardsDiscarded(v.You()) >= 1 }
	counter := model.Permanent(model.CopiableValues{
		Name: "Test Tallier", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.Whenever(model.Discards(model.You(), model.A(model.ObjectFilter{})).If(discardedThisTurn), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })),
			model.ActivatedAbility{Cost: model.Cost{Discard: model.NamedCost{N: 1, Filter: &model.ObjectFilter{}}}, Effect: model.Do(func(model.Ctx) {})},
			model.ActivatedAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Discard(model.Discarding{N: 1}, ctx.You()) })},
		},
	})
	for _, how := range []string{"effect", "cost", "hand size"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()

			s := startInMainPhase(engine.Permanent{Card: "Test Tallier"})
			s.Players[0].Hand = []string{"Island"}
			if how == "hand size" {
				s.Players[0].Hand = slices.Repeat([]string{"Island"}, 8)
			}
			g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, counter)}, s)
			tallier := g.Permanents(0)[0]
			var err error
			switch how {
			case "effect":
				err = g.ActivateAbility(0, tallier, 2, engine.CastChoices{})
			case "cost":
				err = g.ActivateAbility(0, tallier, 1, engine.CastChoices{Paid: g.Hand(0)})
			}
			if err != nil {
				t.Fatalf("ActivateAbility(%s) returned unexpected error: %v", how, err)
			}
			for range 30 {
				if player, _ := g.Player(0); player.Life != 20 || g.Turn() != 3 {
					break
				}
				switch q, _ := g.Question(); q.Kind {
				case engine.QuestionKindAttackers:
					err = g.DeclareAttackers(q.Player, nil)
				case engine.QuestionKindBlockers:
					err = g.DeclareBlockers(q.Player, nil)
				case engine.QuestionKindPriority, engine.QuestionKindChoice:
					mustPass(t, g, waitedOn(g))
				}
				if err != nil {
					t.Fatalf("declaring returned unexpected error: %v", err)
				}
			}

			if player, _ := g.Player(0); player.Life != 21 {
				t.Errorf("Player(0).Life = %d after a discard by %s, want 21", player.Life, how)
			}
		})
	}
}
