package cards_test

import (
	"slices"
	"strings"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// sacrificedGiant is player 0's main phase after Heroic Sacrifice has resolved on their Hill Giant, which has three +1/+1 counters, beside their Grizzly Bears and
// the Giant Spider of player 1, with three Lightning Bolts left in hand. Player 0 chooses the Bears as the target of what it triggers.
func sacrificedGiant(t *testing.T) *engine.Game {
	t.Helper()

	return sacrificedGiantChoosing(t, targeting{"Grizzly Bears"})
}

// sacrificedGiantChoosing is [sacrificedGiant] with player 0 making their choices with the chooser.
func sacrificedGiantChoosing(t *testing.T, c engine.Chooser) *engine.Game {
	t.Helper()

	mine := permanentsNamed("Hill Giant", "Grizzly Bears", "Plains", "Plains", "Mountain", "Mountain", "Mountain")
	mine[0].Counters = model.CountersOf(model.CounterKindPlusOnePlusOne, 3)
	theirs := engine.Permanent{Card: "Giant Spider", Owner: 1, EnteredUnder: 1}
	g := mustGameChoosingAt(t, c, mainPhase([]string{"Heroic Sacrifice", "Lightning Bolt", "Lightning Bolt", "Lightning Bolt"}, append(mine, theirs)...))
	mustCast(t, g, "Heroic Sacrifice", model.TargetObject(mustPermanentNamed(t, g, 0, "Hill Giant").ID))
	mustResolveStack(t, g)
	return g
}

// mustBoltSacrificed has player 0 cast a Lightning Bolt at the target, and resolves it and what it triggers.
func mustBoltSacrificed(t *testing.T, g *engine.Game, target model.Target) {
	t.Helper()

	mustCast(t, g, "Lightning Bolt", target)
	mustResolveStack(t, g)
}

// TestHeroicSacrificeTargetsACreatureYouControl checks "Choose target creature you control.".
func TestHeroicSacrificeTargetsACreatureYouControl(t *testing.T) {
	t.Parallel()

	theirs := engine.Permanent{Card: "Giant Spider", Owner: 1, EnteredUnder: 1}
	g := mustGameAt(t, mainPhase([]string{"Heroic Sacrifice"}, append(permanentsNamed("Hill Giant", "Plains", "Plains"), theirs)...))

	if got := targetNames(g, g.Hand(0)[0]); !slices.Equal(got, []string{"Hill Giant"}) {
		t.Errorf("targets of Heroic Sacrifice = %q, want the Hill Giant only", got)
	}
}

// TestHeroicSacrificeDealsYourDamageAndThatOfYourCreaturesToTheChosenOne checks "Until end of turn, all damage that would be dealt to you and creatures you
// control is dealt to the chosen creature instead".
func TestHeroicSacrificeDealsYourDamageAndThatOfYourCreaturesToTheChosenOne(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		target func(t *testing.T, g *engine.Game) model.Target
		dealt  int
		lives  [2]int
	}{
		{name: "to_you", target: func(*testing.T, *engine.Game) model.Target { return model.TargetPlayer(0) }, dealt: 3, lives: [2]int{20, 20}},
		{name: "to_your_creature", target: func(t *testing.T, g *engine.Game) model.Target {
			t.Helper()

			return model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID)
		}, dealt: 3, lives: [2]int{20, 20}},
		{name: "to_your_opponent", target: func(*testing.T, *engine.Game) model.Target { return model.TargetPlayer(1) }, dealt: 0, lives: [2]int{20, 17}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := sacrificedGiant(t)
			mustBoltSacrificed(t, g, tc.target(t, g))

			if got := mustPermanentNamed(t, g, 0, "Hill Giant").Damage; got != tc.dealt {
				t.Errorf("Hill Giant has %d damage, want %d", got, tc.dealt)
			}
			if got := [2]int{mustPlayer(t, g, 0).Life, mustPlayer(t, g, 1).Life}; got != tc.lives {
				t.Errorf("life totals = %v, want %v", got, tc.lives)
			}
			mustPermanentNamed(t, g, 0, "Grizzly Bears")
		})
	}
}

// TestHeroicSacrificeRedirectsUntilEndOfTurn checks "Until end of turn": on the next turn the damage is dealt to you.
func TestHeroicSacrificeRedirectsUntilEndOfTurn(t *testing.T) {
	t.Parallel()

	g := sacrificedGiant(t)
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	mustPassTo(t, g, 5, model.StepPrecombatMain)
	mustBoltSacrificed(t, g, model.TargetPlayer(0))

	if got := mustPlayer(t, g, 0).Life; got != 17 {
		t.Errorf("life = %d, want 17", got)
	}
}

// TestHeroicSacrificeMovesTheCountersOfTheChosenCreatureAsItDies checks "When that creature dies this turn, put its counters on up to one target creature you
// control and draw a card.", and "(if it's still on the battlefield)": once it has left, the damage is dealt to you.
func TestHeroicSacrificeMovesTheCountersOfTheChosenCreatureAsItDies(t *testing.T) {
	t.Parallel()

	g := sacrificedGiant(t)
	mustBoltSacrificed(t, g, model.TargetPlayer(0))
	mustBoltSacrificed(t, g, model.TargetPlayer(0)) // the Giant is a 6/6

	if n := countNamed(g, 0, "Hill Giant"); n != 0 {
		t.Fatalf("Hill Giant is on the battlefield %d times, want it destroyed", n)
	}
	if got := mustPermanentNamed(t, g, 0, "Grizzly Bears").Counters.Of(model.CounterKindPlusOnePlusOne); got != 3 {
		t.Errorf("Bears have %d +1/+1 counters, want the Giant's 3", got)
	}
	if got := len(g.Hand(0)); got != 2 {
		t.Errorf("hand = %q, want a Bolt and the card drawn", names(g, g.Hand(0)))
	}

	mustBoltSacrificed(t, g, model.TargetPlayer(0))

	if got := mustPlayer(t, g, 0).Life; got != 17 {
		t.Errorf("life = %d, want 17: the chosen creature is gone", got)
	}
}

// TestHeroicSacrificeDoesNothingAsAnotherCreatureDies checks "that creature".
func TestHeroicSacrificeDoesNothingAsAnotherCreatureDies(t *testing.T) {
	t.Parallel()

	g := sacrificedGiant(t)
	spider := mustPermanentNamed(t, g, 1, "Giant Spider").ID
	mustBoltSacrificed(t, g, model.TargetObject(spider))
	mustBoltSacrificed(t, g, model.TargetObject(spider))

	if got := len(g.Hand(0)); got != 1 {
		t.Errorf("hand = %q, want the third Bolt only", names(g, g.Hand(0)))
	}
}

// TestHeroicSacrificeLetsItsControllerDrawWithNoHeir checks "up to one": the card is drawn though no creature is chosen for the counters.
func TestHeroicSacrificeLetsItsControllerDrawWithNoHeir(t *testing.T) {
	t.Parallel()

	g := sacrificedGiantChoosing(t, targeting{})
	mustBoltSacrificed(t, g, model.TargetPlayer(0))
	mustBoltSacrificed(t, g, model.TargetPlayer(0))

	if got := mustPermanentNamed(t, g, 0, "Grizzly Bears").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Bears have %d +1/+1 counters, want none", got)
	}
	if got := len(g.Hand(0)); got != 2 {
		t.Errorf("hand = %q, want a Bolt and the card drawn", names(g, g.Hand(0)))
	}
}

// TestHeroicSacrificeMovesTheCountersToACreatureYouControlOnly checks "target creature you control" of the delayed trigger.
func TestHeroicSacrificeMovesTheCountersToACreatureYouControlOnly(t *testing.T) {
	t.Parallel()

	g := sacrificedGiantChoosing(t, targeting{"Giant Spider"})
	mustBoltSacrificed(t, g, model.TargetPlayer(0))
	mustBoltSacrificed(t, g, model.TargetPlayer(0))

	if got := mustPermanentNamed(t, g, 1, "Giant Spider").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Spider of the opponent has %d +1/+1 counters, want none", got)
	}
}

// TestHeroicSacrificeDoesNothingAsTheCreatureDiesOnALaterTurn checks "this turn" of "When that creature dies this turn".
func TestHeroicSacrificeDoesNothingAsTheCreatureDiesOnALaterTurn(t *testing.T) {
	t.Parallel()

	g := sacrificedGiant(t)
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	mustPassTo(t, g, 5, model.StepPrecombatMain)
	mustBoltSacrificed(t, g, model.TargetObject(mustPermanentNamed(t, g, 0, "Hill Giant").ID))
	mustBoltSacrificed(t, g, model.TargetObject(mustPermanentNamed(t, g, 0, "Hill Giant").ID))

	if n := countNamed(g, 0, "Hill Giant"); n != 0 {
		t.Fatalf("Hill Giant is on the battlefield %d times, want it destroyed", n)
	}
	if got := mustPermanentNamed(t, g, 0, "Grizzly Bears").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Bears have %d +1/+1 counters, want none", got)
	}
}

// TestHeroicSacrificeStillDrawsAsTheChosenCreatureDiesAfterItStoppedBeingOne checks that "that creature" is the object chosen, whatever it is as it dies (603.7c):
// a Hill Giant made a Treasure by Vraska, then sacrificed for mana, is put into a graveyard from the battlefield (700.4).
func TestHeroicSacrificeStillDrawsAsTheChosenCreatureDiesAfterItStoppedBeingOne(t *testing.T) {
	t.Parallel()

	vraska := engine.Permanent{Card: "Vraska, Betrayal's Sting", Counters: model.CountersOf(model.CounterKindLoyalty, 6)}
	g := mustGameAt(t, mainPhase([]string{"Heroic Sacrifice"}, append(permanentsNamed("Hill Giant", "Grizzly Bears", "Plains", "Plains"), vraska)...))
	giant := mustPermanentNamed(t, g, 0, "Hill Giant").ID
	mustCast(t, g, "Heroic Sacrifice", model.TargetObject(giant))
	mustResolveStack(t, g)
	mustActivateAndResolve(t, g, "Vraska, Betrayal's Sting", 1, model.TargetObject(giant))
	before := len(g.Hand(0))
	if err := g.TapForMana(0, giant, engine.ManaChoice{Color: model.ColorRed}); err != nil {
		t.Fatalf("TapForMana(0, the Treasure) returned unexpected error: %v", err)
	}
	passRound(g)

	if got := len(g.Hand(0)); got != before+1 {
		t.Errorf("hand = %q, want one card drawn", names(g, g.Hand(0)))
	}
}

// redirectingFirst chooses, of the replacement and prevention effects that apply to damage, the redirection of "all damage" first.
type redirectingFirst struct{}

func (redirectingFirst) Choose(v engine.PlayerView, q choices.Choice) ([]int, bool) {
	if q.Purpose.Action == model.ActionApplyReplacement {
		for i, o := range q.Options {
			if strings.HasPrefix(o.Text, "All damage") {
				return []int{i}, true
			}
		}
	}
	return engine.DefaultChooser{}.Choose(v, q)
}

// TestHeroicSacrificeRedirectedDamageIsTheNewRecipientsToPrevent checks that once redirected, damage has the effects that apply to the chosen creature, and no longer
// those of what it would have been dealt to (614.9, 616.1f).
func TestHeroicSacrificeRedirectedDamageIsTheNewRecipientsToPrevent(t *testing.T) {
	t.Parallel()

	const (
		sacrifice = "Heroic Sacrifice"
		shield    = "Shieldmate's Blessing"
		bolt      = "Lightning Bolt"
	)
	// boltYou has the shield cast on its target and then a Bolt deal its damage to player 0, with Heroic Sacrifice on the Giant.
	boltYou := func(t *testing.T, shielded func(giant model.ObjectID) model.Target) *engine.Game {
		t.Helper()

		mine := permanentsNamed("Hill Giant", "Plains", "Plains", "Plains", "Plains", "Plains", "Mountain")
		g := mustGameChoosingAt(t, redirectingFirst{}, mainPhase([]string{sacrifice, shield, bolt}, mine...))
		giant := mustPermanentNamed(t, g, 0, "Hill Giant").ID
		mustCast(t, g, sacrifice, model.TargetObject(giant))
		mustResolveStack(t, g)
		mustCast(t, g, shield, shielded(giant))
		mustResolveStack(t, g)
		mustCast(t, g, bolt, model.TargetPlayer(0))
		mustResolveStack(t, g)
		return g
	}
	// attacked has player 1's Youthful Knight attack player 0, who casts Heroic Sacrifice on the Giant before any block, and then block as given.
	attacked := func(t *testing.T, s engine.Start, blocker string) *engine.Game {
		t.Helper()

		s.Active, s.Step = 1, model.StepDeclareAttackers
		g := mustGameChoosingAt(t, redirectingFirst{}, s)
		knight := mustPermanentNamed(t, g, 1, "Youthful Knight").ID
		mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: knight, Defender: 0})
		g.PassPriority()
		mustCast(t, g, sacrifice, model.TargetObject(mustPermanentNamed(t, g, 0, "Hill Giant").ID))
		mustResolveStack(t, g)
		g.PassPriority()
		g.PassPriority()
		var blocks []model.Block
		if blocker != "" {
			blocks = []model.Block{{Blocker: mustPermanentNamed(t, g, 0, blocker).ID, Attacker: knight}}
		}
		if err := g.DeclareBlockers(0, blocks); err != nil {
			t.Fatalf("DeclareBlockers(0, %+v) returned unexpected error: %v", blocks, err)
		}
		mustPassTo(t, g, g.Turn(), model.StepEndOfCombat)
		return g
	}
	knight := engine.Permanent{Card: "Youthful Knight", Owner: 1, EnteredUnder: 1}

	// doubled has player 1, who controls Twinflame Tyrant, deal a Bolt's damage to player 0, who chooses with the chooser, and returns the damage the Giant is dealt.
	doubled := func(t *testing.T, c engine.Chooser) int {
		t.Helper()

		giant := engine.Permanent{Card: "Hill Giant", Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 5)}
		s := mainPhase([]string{sacrifice}, append(permanentsNamed("Plains", "Plains"), append(opponents("Twinflame Tyrant", "Mountain"), giant)...)...)
		s.Players[1].Hand = []string{bolt}
		g := mustGameChoosingAt(t, c, s)
		mustCast(t, g, sacrifice, model.TargetObject(mustPermanentNamed(t, g, 0, "Hill Giant").ID))
		mustResolveStack(t, g)
		g.PassPriority()
		if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(0)}}}); err != nil {
			t.Fatalf("CastSpell(1, Lightning Bolt) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)

		return mustPermanentNamed(t, g, 0, "Hill Giant").Damage
	}
	t.Run("an_effect_applied_before_the_redirection_applies_no_more", func(t *testing.T) { // 614.5
		t.Parallel()

		if got := doubled(t, engine.DefaultChooser{}); got != 6 {
			t.Errorf("Hill Giant has %d damage, want the Bolt's 3 doubled once", got)
		}
	})
	t.Run("an_effect_not_yet_applied_still_applies_after_the_redirection", func(t *testing.T) { // 616.1f
		t.Parallel()

		if got := doubled(t, redirectingFirst{}); got != 6 {
			t.Errorf("Hill Giant has %d damage, want the Bolt's 3 doubled", got)
		}
	})
	t.Run("a_shield_on_the_chosen_creature_applies", func(t *testing.T) {
		t.Parallel()

		g := boltYou(t, model.TargetObject)

		if got := mustPermanentNamed(t, g, 0, "Hill Giant").Damage; got != 0 {
			t.Errorf("Hill Giant has %d damage, want it prevented", got)
		}
	})
	t.Run("a_shield_on_you_no_longer_applies", func(t *testing.T) {
		t.Parallel()

		g := boltYou(t, func(model.ObjectID) model.Target { return model.TargetPlayer(0) })

		if n := countNamed(g, 0, "Hill Giant"); n != 0 {
			t.Errorf("Hill Giant is on the battlefield %d times, want it destroyed by the Bolt", n)
		}
	})
	t.Run("the_protection_of_the_chosen_creature_applies", func(t *testing.T) {
		t.Parallel()

		s := mainPhase([]string{sacrifice}, append(permanentsNamed("Hill Giant", "Holy Mantle", "Plains", "Plains"), knight)...)
		s.Battlefield[1].AttachedTo = 1
		g := attacked(t, s, "")

		if got := mustPermanentNamed(t, g, 0, "Hill Giant").Damage; got != 0 {
			t.Errorf("Hill Giant has %d damage, want the Knight's prevented", got)
		}
	})
	t.Run("the_protection_of_the_first_recipient_no_longer_applies", func(t *testing.T) {
		t.Parallel()

		g := attacked(t, mainPhase([]string{sacrifice}, append(permanentsNamed("Black Knight", "Hill Giant", "Plains", "Plains"), knight)...), "Black Knight")

		if got := mustPermanentNamed(t, g, 0, "Hill Giant").Damage; got != 2 {
			t.Errorf("Hill Giant has %d damage, want the Youthful Knight's 2", got)
		}
	})
}
