package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestAssimilateTheWoundedTakesACreatureCardThatDiedFromEachOpponent checks "For each opponent, assimilate up to one target creature card from that player's graveyard":
// a card of each of the two opponents comes under your control at once, with a +1/+1 counter, a Borg artifact creature and no other creature type (601.2c, 701.72b).
func TestAssimilateTheWoundedTakesACreatureCardThatDiedFromEachOpponent(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, woundedStart(dyingOf(1, "Hill Giant"), dyingOf(2, "Grizzly Bears")))

	mustCast(t, g, "Assimilate the Wounded", model.TargetObject(mustCardIn(t, g, 1, "Hill Giant")), model.TargetObject(mustCardIn(t, g, 2, "Grizzly Bears")))
	mustResolveStack(t, g)

	for name, want := range map[string][2]int{"Hill Giant": {4, 4}, "Grizzly Bears": {3, 3}} {
		o := mustPermanentNamed(t, g, 0, name)
		if got := [2]int{o.Power, o.Toughness}; got != want || !o.Types.Has(model.CardTypeArtifact) || !o.Subtypes.Has("Borg") || o.Subtypes.Has("Giant") || o.Subtypes.Has("Bear") {
			t.Errorf("%s is %v %v %v, want a %v Borg artifact creature", name, got, o.Types, o.Subtypes, want)
		}
	}
}

// TestAssimilateTheWoundedTargetsNoCardButOneThatDiedOfEachOpponent checks what can be targeted: a creature card of an opponent put into their graveyard from the battlefield
// this turn, not one of yours, not one that was there already, and no two of one opponent (115.1, 601.2c).
func TestAssimilateTheWoundedTargetsNoCardButOneThatDiedOfEachOpponent(t *testing.T) {
	t.Parallel()

	s := woundedStart(dyingOf(0, "Merfolk of the Pearl Trident"), dyingOf(1, "Hill Giant"), dyingOf(1, "Giant Spider"), dyingOf(2, "Grizzly Bears"))
	s.Players[2].Graveyard = []string{"Llanowar Elves"}
	g := mustGameAt(t, s)
	giant, spider, bears := mustCardIn(t, g, 1, "Hill Giant"), mustCardIn(t, g, 1, "Giant Spider"), mustCardIn(t, g, 2, "Grizzly Bears")

	targets := g.CastOptions(0, mustInHand(t, g, "Assimilate the Wounded"), engine.CastChoices{}).Modes[0].Targets[0]
	var candidates []string
	for _, c := range targets.Candidates {
		candidates = append(candidates, mustObject(t, g, c.Object).Name)
	}
	slices.Sort(candidates)
	if want := []string{"Giant Spider", "Grizzly Bears", "Hill Giant"}; !slices.Equal(candidates, want) || targets.Least != 0 || targets.Most != 2 {
		t.Errorf("CastOptions targets = %d to %d of %q, want 0 to 2 of %q", targets.Least, targets.Most, candidates, want)
	}

	for name, chosen := range map[string][]model.Target{
		"two of one opponent": {model.TargetObject(giant), model.TargetObject(spider)},
		"your own":            {model.TargetObject(mustCardIn(t, g, 0, "Merfolk of the Pearl Trident"))},
		"one already there":   {model.TargetObject(mustCardIn(t, g, 2, "Llanowar Elves"))},
	} {
		err := g.CastSpell(0, mustInHand(t, g, "Assimilate the Wounded"), engine.CastChoices{Targets: [][]model.Target{chosen}})
		if !errors.Is(err, engine.ErrIllegalTarget) {
			t.Errorf("CastSpell(%s) = %v, want %v", name, err, engine.ErrIllegalTarget)
		}
	}
	mustCast(t, g, "Assimilate the Wounded", model.TargetObject(spider), model.TargetObject(bears))
}

// TestAssimilateTheWoundedHasNoMoreTargetsThanOpponentsWithACard checks that, with the cards of one of the two opponents only, one target at most can be chosen (601.2c).
func TestAssimilateTheWoundedHasNoMoreTargetsThanOpponentsWithACard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, woundedStart(dyingOf(1, "Hill Giant"), dyingOf(1, "Giant Spider")))

	targets := g.CastOptions(0, mustInHand(t, g, "Assimilate the Wounded"), engine.CastChoices{}).Modes[0].Targets[0]

	if targets.Most != 1 || len(targets.Candidates) != 2 {
		t.Errorf("CastOptions targets = at most %d of %d, want 1 of 2", targets.Most, len(targets.Candidates))
	}
}

// TestAssimilateTheWoundedMayBeCastWithoutATarget checks "up to one" (115.6): with no card to target it is cast, and resolves.
func TestAssimilateTheWoundedMayBeCastWithoutATarget(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, woundedStart())

	if err := g.CastSpell(0, mustInHand(t, g, "Assimilate the Wounded"), engine.CastChoices{Targets: [][]model.Target{nil}}); err != nil {
		t.Fatalf("CastSpell(0, Assimilate the Wounded) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Assimilate the Wounded"}) {
		t.Errorf("Graveyard(0) = %q, want the spell, resolved", got)
	}
}

// TestAssimilateTheWoundedAssimilatesItsTargetsAtOnce checks that the cards enter together, so Champion of Lambholt, assimilated from one opponent, sees the creature of
// the other enter, though that one is targeted first (603.6a, 701.72b): it has the counter it entered with and one for the other creature.
func TestAssimilateTheWoundedAssimilatesItsTargetsAtOnce(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, woundedStart(dyingOf(1, "Grizzly Bears"), dyingOf(2, "Champion of Lambholt")))

	mustCast(t, g, "Assimilate the Wounded", model.TargetObject(mustCardIn(t, g, 1, "Grizzly Bears")), model.TargetObject(mustCardIn(t, g, 2, "Champion of Lambholt")))
	mustResolveStack(t, g)

	if o := mustPermanentNamed(t, g, 0, "Champion of Lambholt"); o.Counters.Of(model.CounterKindPlusOnePlusOne) != 2 {
		t.Errorf("counters on Champion of Lambholt = %d, want 2", o.Counters.Of(model.CounterKindPlusOnePlusOne))
	}
}

// twoOfOneOpponent is a Chooser answering the choice of targets with two cards of one opponent, those with the names, keeping that choice and then rewriting
// the opponents it was told of, which changes nothing of what is legal.
type twoOfOneOpponent struct {
	names []string
	asked *choices.Choice
}

func (ch twoOfOneOpponent) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionTarget {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	*ch.asked = c
	var chosen []int
	for i, o := range c.Options {
		if slices.Contains(ch.names, nameOf(v, o.Object)) {
			chosen = append(chosen, i)
		}
	}
	for i := range c.Opponents {
		c.Opponents[i] = model.PlayerID(i)
	}
	return chosen, true
}

// TestAssimilateTheWoundedRefusesAChoosersTwoCardsOfOneOpponent checks that the targets a chooser chooses are one of each opponent at most (601.2c):
// two of one opponent aren't a legal answer, which the engine tells of, taking the default one.
func TestAssimilateTheWoundedRefusesAChoosersTwoCardsOfOneOpponent(t *testing.T) {
	t.Parallel()

	catalog, err := sharedCatalog()
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	var asked choices.Choice
	var told []error
	g, err := engine.NewGameAt(engine.Config{
		Format: model.FormatNoCommander, Catalog: catalog,
		Chooser: twoOfOneOpponent{names: []string{"Hill Giant", "Giant Spider"}, asked: &asked},
		Checks:  engine.Checks{Replay: true, Cards: true, Choices: true, RecomputeEvery: 1, Report: func(err error) { told = append(told, err) }},
	}, woundedStart(dyingOf(1, "Hill Giant"), dyingOf(1, "Giant Spider"), dyingOf(2, "Grizzly Bears")))
	if err != nil {
		t.Fatalf("NewGameAt() returned unexpected error: %v", err)
	}

	if err := g.Perform(0, mustCastAction(t, g, mustInHand(t, g, "Assimilate the Wounded"))); err != nil {
		t.Fatalf("Perform(cast Assimilate the Wounded) returned unexpected error: %v", err)
	}

	if asked.Least != 0 || asked.Most != 2 || len(asked.Options) != 3 {
		t.Errorf("asked for %d to %d of %d options, want 0 to 2 of 3", asked.Least, asked.Most, len(asked.Options))
	}
	if len(told) != 1 || !errors.Is(told[0], engine.ErrIllegalChoice) {
		t.Errorf("told %v, want one %v", told, engine.ErrIllegalChoice)
	}
}

// copyingAtPlayerOne is a Chooser with which player 1 casts Assimilate the Wounded when let, targeting the cards of theirs, and player 0 chooses, as new targets
// for the copy, the card of the name they prefer where it is offered, keeping what each choice offered.
type copyingAtPlayerOne struct {
	theirs  []string
	prefer  string
	offered *[][]string
}

func (ch copyingAtPlayerOne) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	switch {
	case c.Purpose.Action == model.ActionCast:
		if c.Player != 1 {
			return nil, true
		}
		return []int{0}, true
	case c.Purpose.Action != model.ActionTarget || c.Options[0].Kind == choices.OptionKindPlayer:
		return engine.DefaultChooser{}.Choose(v, c)
	case c.Player == 1:
		var chosen []int
		for i, o := range c.Options {
			if slices.Contains(ch.theirs, nameOf(v, o.Object)) {
				chosen = append(chosen, i)
			}
		}
		return chosen, true
	}
	var offered []string
	for _, o := range c.Options {
		offered = append(offered, nameOf(v, o.Object))
	}
	*ch.offered = append(*ch.offered, offered)
	return []int{max(slices.Index(offered, ch.prefer), 0)}, true
}

// TestAssimilateTheWoundedCopiedTakesNewTargetsOfTheCopiersOpponents checks "you copy that spell. You may choose new targets for the copy" (707.10c, 115.7d):
// each new target is a card of an opponent of the copy's controller, of one none of its other targets is of, and each target may be kept, even if illegal.
// The copy, which player 0 controls, either changes Hill Giant, player 0's own, into the Merfolk of player 1, and keeps Grizzly Bears of player 2, whose Spider
// isn't offered for the first; or keeps Hill Giant, an illegal target it doesn't affect (608.2b), which player 1's spell then assimilates.
func TestAssimilateTheWoundedCopiedTakesNewTargetsOfTheCopiersOpponents(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		prefer       string
		offered      [][]string
		yours, their []string
	}{
		"new target": {
			prefer:  "Merfolk of the Pearl Trident",
			offered: [][]string{{"Hill Giant", "Merfolk of the Pearl Trident"}, {"Grizzly Bears", "Giant Spider"}},
			yours:   []string{"Cmdr. Troi, Outgoing Empath", "Grizzly Bears", "Merfolk of the Pearl Trident"},
			their:   []string{"Hill Giant"},
		},
		"illegal target kept": {
			prefer:  "Hill Giant",
			offered: [][]string{{"Hill Giant", "Merfolk of the Pearl Trident"}, {"Grizzly Bears", "Merfolk of the Pearl Trident", "Giant Spider"}},
			yours:   []string{"Cmdr. Troi, Outgoing Empath", "Grizzly Bears"},
			their:   []string{"Hill Giant"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var offered [][]string
			s := threePlayers(permanentsNamed("Cmdr. Troi, Outgoing Empath")...)
			s.Turn, s.Active = 2, 1
			s.Players[1].Hand = []string{"Assimilate the Wounded"}
			for _, p := range []engine.Permanent{dyingOf(0, "Hill Giant"), dyingOf(1, "Merfolk of the Pearl Trident"), dyingOf(2, "Grizzly Bears"), dyingOf(2, "Giant Spider")} {
				p.Damage = 20
				s.Battlefield = append(s.Battlefield, p)
			}
			g := mustGameChoosingAt(t, copyingAtPlayerOne{theirs: []string{"Hill Giant", "Grizzly Bears"}, prefer: tc.prefer, offered: &offered}, s)
			g.PassPriority()
			g.PassPriority() // player 1, then player 2: player 0 has priority
			troi := mustPermanentNamed(t, g, 0, "Cmdr. Troi, Outgoing Empath")

			if err := g.ActivateAbility(0, troi.ID, 0, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}}); err != nil {
				t.Fatalf("ActivateAbility(0, Cmdr. Troi) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if !slices.EqualFunc(offered, tc.offered, slices.Equal) {
				t.Errorf("offered %q for the copy's targets, want %q: each unchanged first", offered, tc.offered)
			}
			for p, want := range map[model.PlayerID][]string{0: tc.yours, 1: tc.their} {
				got := names(g, g.Permanents(p))
				slices.Sort(got)
				if !slices.Equal(got, want) {
					t.Errorf("Permanents(%d) = %q, want %q", p, got, want)
				}
			}
		})
	}
}

// woundedStart is a start of player 0's main phase in a game of three players, with Assimilate the Wounded and the mana to cast it, in which the creatures of the names
// die of the damage on them as the game begins: each was put into a graveyard from the battlefield this turn.
func woundedStart(dying ...engine.Permanent) engine.Start {
	s := threePlayers(permanentsNamed("Swamp", "Swamp", "Swamp")...)
	s.Players[0].Hand = []string{"Assimilate the Wounded"}
	for _, p := range dying {
		p.Damage = 20
		s.Battlefield = append(s.Battlefield, p)
	}
	return s
}

func dyingOf(p model.PlayerID, name string) engine.Permanent {
	return engine.Permanent{Card: name, Owner: p, EnteredUnder: p}
}

// mustCardIn returns the card of the name in the player's graveyard.
func mustCardIn(t *testing.T, g *engine.Game, p model.PlayerID, name string) model.ObjectID {
	t.Helper()

	for _, id := range g.Graveyard(p) {
		if mustObject(t, g, id).Name == name {
			return id
		}
	}
	t.Fatalf("Graveyard(%d) = %q, want %s", p, names(g, g.Graveyard(p)), name)
	return 0
}
