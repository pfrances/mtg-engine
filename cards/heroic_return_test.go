package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestHeroicReturnPutsTwoCountersOnAHero checks "Return target creature card from your graveyard to the battlefield. If a Hero enters this way, it enters with
// two additional +1/+1 counters on it.": whether a Hero enters is read of the permanent as it would exist (614.12), so that Spark Double entering as a copy of one has them too.
func TestHeroicReturnPutsTwoCountersOnAHero(t *testing.T) {
	t.Parallel()

	const heroicReturn, wolfsbane, sparkDouble = "Heroic Return", "Wolfsbane, Highland Hero", "Spark Double"
	for _, c := range []struct {
		name     string
		card     string // the card returned
		yours    []string
		entered  string
		counters int
	}{
		{name: "hero", card: wolfsbane, entered: wolfsbane, counters: 2},
		{name: "no_hero", card: "Grizzly Bears", entered: "Grizzly Bears"},
		{name: "copy_of_a_hero", card: sparkDouble, yours: []string{wolfsbane}, entered: wolfsbane, counters: 3},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{heroicReturn}, Graveyard: []string{c.card}}, {Life: 20}},
				Battlefield: permanentsNamed(append([]string{"Plains", "Plains", "Plains", "Plains", "Plains", "Plains"}, c.yours...)...),
			}
			g := mustGameAt(t, s)

			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(g.Graveyard(0)[0])}}}); err != nil {
				t.Fatalf("CastSpell(Heroic Return) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			entered := g.Permanents(0)[len(g.Permanents(0))-1]
			got := mustPermanent(t, g, entered)
			if got.Name != c.entered || got.Counters.Of(model.CounterKindPlusOnePlusOne) != c.counters {
				t.Errorf("the permanent that entered is %s with %d +1/+1 counters, want %s with %d", got.Name, got.Counters.Of(model.CounterKindPlusOnePlusOne), c.entered, c.counters)
			}
		})
	}
}

// TestHeroicReturnCostsTwoLessIfACreatureIsAttackingYou checks "This spell costs {2} less to cast if a creature is attacking you.": four lands pay for it
// only while a creature attacks you, not one attacking another player.
func TestHeroicReturnCostsTwoLessIfACreatureIsAttackingYou(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name     string
		attacked model.PlayerID
		cast     bool
	}{
		{name: "you", attacked: 0, cast: true},
		{name: "another_player", attacked: 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{
				Turn: 2, Active: 1, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Heroic Return"}, Graveyard: []string{"Grizzly Bears"}}, {Life: 20}, {Life: 20}},
				Battlefield: append(permanentsNamed("Plains", "Plains", "Plains", "Plains"),
					engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1}),
			}
			g := mustGameAt(t, s)
			passRound(g) // precombat main
			passRound(g) // beginning of combat
			mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: mustPermanentNamed(t, g, 1, "Hill Giant").ID, Defender: c.attacked})
			g.PassPriority() // player 1
			g.PassPriority() // player 2

			err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(g.Graveyard(0)[0])}}})

			if (err == nil) != c.cast {
				t.Errorf("CastSpell(Heroic Return) with four lands returned error %v, want it cast: %t", err, c.cast)
			}
		})
	}
}

// TestHeroicReturnsCountersAreASelfReplacement checks 616.1a: with Metallic Mimic, which has a Hero enter with a counter too, Heroic Return's counters apply
// first, so that its controller isn't asked for an order.
func TestHeroicReturnsCountersAreASelfReplacement(t *testing.T) {
	t.Parallel()

	const heroicReturn, wolfsbane, mimic = "Heroic Return", "Wolfsbane, Highland Hero", "Metallic Mimic"
	var orders int
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{heroicReturn, mimic}, Graveyard: []string{wolfsbane}}, {Life: 20}},
		Battlefield: permanentsNamed("Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains"),
	}
	g := mustGameChoosingAt(t, orderCounter{inner: naming("Hero"), orders: &orders}, s)
	mustCastAndResolve(t, g, mimic)

	if err := g.CastSpell(0, mustInHand(t, g, heroicReturn), engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(g.Graveyard(0)[0])}}}); err != nil {
		t.Fatalf("CastSpell(Heroic Return) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 0, wolfsbane).Counters.Of(model.CounterKindPlusOnePlusOne); got != 3 {
		t.Errorf("%s has %d +1/+1 counters, want 3", wolfsbane, got)
	}
	if orders != 0 {
		t.Errorf("asked %d times which replacement effect to apply, want none", orders)
	}
}

// TestHeroicReturnTargetsACreatureCardInYourGraveyard checks "target creature card from your graveyard": not one of an opponent's, nor another card of yours.
func TestHeroicReturnTargetsACreatureCardInYourGraveyard(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name  string
		owner model.PlayerID
		card  string
	}{
		{name: "opponents_creature_card", owner: 1, card: "Grizzly Bears"},
		{name: "instant_card", owner: 0, card: "Opt"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Heroic Return"}}, {Life: 20}},
				Battlefield: permanentsNamed("Plains", "Plains", "Plains", "Plains", "Plains", "Plains"),
			}
			s.Players[c.owner].Graveyard = []string{c.card}
			g := mustGameAt(t, s)

			err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(g.Graveyard(c.owner)[0])}}})

			if err == nil {
				t.Errorf("CastSpell(Heroic Return) targeting %s of player %d returned no error, want it refused", c.card, c.owner)
			}
		})
	}
}

// orderCounter counts the times it is asked which replacement effect to apply, and chooses as inner does.
type orderCounter struct {
	inner  engine.Chooser
	orders *int
}

func (o orderCounter) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionApplyReplacement {
		*o.orders++
	}
	return o.inner.Choose(v, c)
}
