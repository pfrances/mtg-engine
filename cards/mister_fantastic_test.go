package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

func TestMisterFantasticHasReachAndVigilance(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Mister Fantastic")...))

	got := mustPermanentNamed(t, g, 0, "Mister Fantastic").Keywords
	if !got.Has(model.KeywordReach) || !got.Has(model.KeywordVigilance) {
		t.Errorf("Keywords = %v, want reach and vigilance", got)
	}
}

// TestMisterFantasticDrawsAtYourCombatIfYouveCastANoncreatureSpell: the card is drawn at the beginning of combat on your turn, after a noncreature spell.
func TestMisterFantasticDrawsAtYourCombatIfYouveCastANoncreatureSpell(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		opt  bool
		want int // the cards in hand at the beginning of combat
	}{
		{"after a noncreature spell", true, 2},
		{"without one", false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustPassToCombatAfterOpt(t, nil, tc.opt, permanentsNamed("Mister Fantastic")...)

			if got := len(g.Hand(0)); got != tc.want {
				t.Errorf("len(Hand(0)) = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestMisterFantasticDrawsNothingAtAnOpponentsCombat(t *testing.T) {
	t.Parallel()

	g := mustPassToOpponentsCombatAfterOpt(t, permanentsNamed("Mister Fantastic")...)

	if got := len(g.Hand(0)); got != 1 {
		t.Errorf("len(Hand(0)) = %d, want the card of Opt alone", got)
	}
}

// fantasticCopy is the mana Mister Fantastic's ability needs, with him, and what else is on the battlefield.
func fantasticCopy(others ...engine.Permanent) []engine.Permanent {
	return with(others, "Mister Fantastic", "Mountain", "Forest", "Plains", "Island")
}

// TestMisterFantasticCopiesATriggeredAbilityYouControlTwice: Inspiring Overseer's enters ability, with its two copies, gains 3 life and draws 3 cards.
func TestMisterFantasticCopiesATriggeredAbilityYouControlTwice(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Inspiring Overseer"}, fantasticCopy(permanentsNamed("Plains", "Sol Ring")...)...))
	mustFloatManaOf(t, g, "Sol Ring", "Plains")
	mustCast(t, g, "Inspiring Overseer")
	passRound(g)

	mustActivateAndResolve(t, g, "Mister Fantastic", 1, model.Target{Object: g.Stack()[0]})

	if got := lifeOfEach(g)[0]; got != 23 {
		t.Errorf("Life(0) = %d, want 23", got)
	}
	if got := len(g.Hand(0)); got != 3 {
		t.Errorf("len(Hand(0)) = %d, want 3", got)
	}
}

// targetsInTurn chooses, each time a target is asked for, the object of the next name.
type targetsInTurn struct{ names []string }

func (c *targetsInTurn) Choose(v engine.PlayerView, q choices.Choice) ([]int, bool) {
	if q.Purpose.Action != model.ActionTarget || len(c.names) == 0 {
		return engine.DefaultChooser{}.Choose(v, q)
	}
	name := c.names[0]
	c.names = c.names[1:]
	return targeting{name}.Choose(v, q)
}

// TestMisterFantasticMayChooseNewTargetsForEachCopy: Annie Joins Up's ability, aimed at one creature, and its copies, aimed at two others, destroy all three.
func TestMisterFantasticMayChooseNewTargetsForEachCopy(t *testing.T) {
	t.Parallel()

	creatures := []string{"Wall of Omens", "Solemn Simulacrum", "Inspiring Overseer"}
	g := mustGameChoosingAt(t, &targetsInTurn{names: creatures}, mainPhase([]string{"Annie Joins Up"},
		fantasticCopy(with(opponents(creatures...), "Mountain", "Forest", "Plains", "Sol Ring")...)...))
	mustFloatManaOf(t, g, "Sol Ring", "Mountain", "Forest", "Plains")
	mustCast(t, g, "Annie Joins Up")
	passRound(g)

	mustActivateAndResolve(t, g, "Mister Fantastic", 1, model.Target{Object: g.Stack()[0]})

	for _, name := range creatures {
		if got := countNamed(g, 1, name); got != 0 {
			t.Errorf("player 1 has %d %s, want 0", got, name)
		}
	}
}

// TestMisterFantasticCopiesNeitherAnActivatedAbilityNorAnOpponentsAbility: its target is a triggered ability you control.
func TestMisterFantasticCopiesNeitherAnActivatedAbilityNorAnOpponentsAbility(t *testing.T) {
	t.Parallel()

	t.Run("an activated ability", func(t *testing.T) {
		t.Parallel()

		g := mustGameAt(t, mainPhase(nil, fantasticCopy(permanentsNamed("Loran of the Third Path")...)...))
		mustActivate(t, g, "Loran of the Third Path", 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}})

		err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, "Mister Fantastic").ID, 1, engine.CastChoices{Targets: [][]model.Target{{{Object: g.Stack()[0]}}}})

		if err == nil {
			t.Error("ActivateAbility() on an activated ability returned no error")
		}
	})
	t.Run("an opponent's triggered ability", func(t *testing.T) {
		t.Parallel()

		s := mainPhase(nil, fantasticCopy(opponents("Howling Mine")...)...)
		s.Active, s.Step = 1, model.StepUpkeep
		g := mustGameAt(t, s)
		mustPassTo(t, g, g.Turn(), model.StepDraw)
		g.PassPriority()

		err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, "Mister Fantastic").ID, 1, engine.CastChoices{Targets: [][]model.Target{{{Object: g.Stack()[0]}}}})

		if err == nil {
			t.Error("ActivateAbility() on an opponent's ability returned no error")
		}
	})
}

// mustFloatManaOf has player 0 tap the first permanent of each name for mana, so that the spell cast next is paid with it and leaves what else could pay untapped.
func mustFloatManaOf(t *testing.T, g *engine.Game, names ...string) {
	t.Helper()

	for _, name := range names {
		if err := g.TapForMana(0, mustPermanentNamed(t, g, 0, name).ID, engine.ManaChoice{}); err != nil {
			t.Fatalf("TapForMana(0, %s) returned unexpected error: %v", name, err)
		}
	}
}
