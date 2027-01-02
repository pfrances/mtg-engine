package engine_test

// Tekuthal, Inquiry Dominus: "{1}{U/P}{U/P}, Remove three counters from among other artifacts, creatures, and planeswalkers you control: Put an indestructible counter on Tekuthal."
// A cost whose counters its player chooses among several permanents as they activate the ability (602.2b, 601.2h, 118.3).

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// tekuthalGame is a four-player game in player 1's precombat main phase, with Tekuthal under their control.
type tekuthalGame struct {
	*engine.Game

	tekuthal model.ObjectID
}

// newTekuthalGame starts player 1's turn in a game whose players choose as the chooser does, nil being DefaultChooser, and puts Tekuthal under player 1's control.
func newTekuthalGame(t *testing.T, chooser engine.Chooser) tekuthalGame {
	t.Helper()

	g := mustNewGameInMainPhaseWith(t, chooser)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	if got := g.ActivePlayer(); got != 1 {
		t.Fatalf("ActivePlayer() = %d, want 1", got)
	}
	return tekuthalGame{Game: g, tekuthal: engine.PutOntoBattlefield(g, 1, tekuthal)}
}

// put puts the permanent under the player's control with the counters.
func (g tekuthalGame) put(p model.PlayerID, name string, counters ...counters) model.ObjectID {
	id := engine.PutOntoBattlefield(g.Game, p, name)
	for _, c := range counters {
		engine.PutCounters(g.Game, id, c.kind, c.n)
	}
	return id
}

// counters is n counters of the kind.
type counters struct {
	kind model.CounterKind
	n    int
}

// addMana puts the mana {1}{U}{U} in the pool of player 1.
func (g tekuthalGame) addMana() {
	for _, c := range []model.Color{model.ColorColorless, model.ColorBlue, model.ColorBlue} {
		engine.AddMana(g.Game, 1, c)
	}
}

// tekuthalRemovesCounters is the index of Tekuthal's activated ability, after the static ability printed before it.
const tekuthalRemovesCounters = 1

// activate has player 1 activate Tekuthal's ability, with the mana {1}{U}{U}.
func (g tekuthalGame) activate() error {
	g.addMana()
	return g.ActivateAbility(1, g.tekuthal, tekuthalRemovesCounters, engine.CastChoices{})
}

// removal is a counter of the kind on a permanent of the name, which a player chooses to remove.
type removal struct {
	name string
	kind model.CounterKind
}

// removing is the chooser that chooses, for the counters to remove, the counters of the removals, one option for each, and records the choices it was asked.
// It chooses as DefaultChooser does when it has none to remove.
func removing(asked *[]choices.Choice, removals ...removal) engine.Chooser {
	return picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionRemoveCounters {
			return nil
		}
		*asked = append(*asked, c)
		if len(removals) == 0 {
			return nil
		}
		return counterIndexes(v, c, removals...)
	}}
}

// counterIndexes returns the indexes of the options of the choice that are the counters of the removals, a different option for each: -1 for one it has none of.
func counterIndexes(v engine.PlayerView, c choices.Choice, removals ...removal) []int {
	chosen := []int{}
	for _, r := range removals {
		chosen = append(chosen, slices.IndexFunc(c.Options, func(o choices.Option) bool { return v.Name(o.Object) == r.name && o.Counter == r.kind }))
		for slices.Contains(chosen[:len(chosen)-1], chosen[len(chosen)-1]) {
			i := len(chosen) - 1
			next := slices.IndexFunc(c.Options[chosen[i]+1:], func(o choices.Option) bool { return v.Name(o.Object) == r.name && o.Counter == r.kind })
			if next < 0 {
				chosen[i] = -1
				break
			}
			chosen[i] += 1 + next
		}
	}
	return chosen
}

// optionsOn counts the options of the choice that are a counter of the permanent.
func optionsOn(c choices.Choice, id model.ObjectID) int {
	return len(slices.DeleteFunc(slices.Clone(c.Options), func(o choices.Option) bool { return o.Object != id }))
}

// TestRule602_2b_TekuthalsControllerChoosesTheCountersToRemoveAmongTheirOtherArtifactsAndCreatures checks 602.2b, 601.2h, 118.3: as they activate the ability, player 1 chooses which
// three counters to remove, among those on the artifacts and creatures they control except Tekuthal: not Tekuthal's own, nor those of a land or an enchantment they control,
// nor those of what another player controls. They choose two +1/+1 counters of Grizzly Bears and the charge counter of Lightning Greaves, which are removed with the mana as the ability
// goes on the stack, and Tekuthal gets its indestructible counter as it resolves.
func TestRule602_2b_TekuthalsControllerChoosesTheCountersToRemoveAmongTheirOtherArtifactsAndCreatures(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	g := newTekuthalGame(t, removing(&asked, removal{"Grizzly Bears", model.CounterKindPlusOnePlusOne}, removal{"Grizzly Bears", model.CounterKindPlusOnePlusOne}, removal{"Lightning Greaves", model.CounterKindCharge}))
	bears := g.put(1, "Grizzly Bears", counters{model.CounterKindPlusOnePlusOne, 3})
	greaves := g.put(1, "Lightning Greaves", counters{model.CounterKindCharge, 2})
	island := g.put(1, "Island", counters{model.CounterKindCharge, 4})
	anthem := g.put(1, "Glorious Anthem", counters{model.CounterKindCharge, 4})
	engine.PutCounters(g.Game, g.tekuthal, model.CounterKindPlusOnePlusOne, 4)
	brute := g.put(0, "Boggart Brute", counters{model.CounterKindMinusOneMinusOne, 4})
	otherArtifact := g.put(2, "Lightning Greaves", counters{model.CounterKindCharge, 4})

	if err := g.activate(); err != nil {
		t.Fatalf("ActivateAbility(1, Tekuthal) returned unexpected error: %v", err)
	}

	if len(asked) != 1 {
		t.Fatalf("choices of the counters to remove = %d, want 1", len(asked))
	}
	c := asked[0]
	if c.Player != 1 || c.Object != g.tekuthal || c.Least != 3 || c.Most != 3 {
		t.Errorf("choice = player %d, object %d, between %d and %d, want player 1, Tekuthal, exactly 3", c.Player, c.Object, c.Least, c.Most)
	}
	if got, want := len(c.Options), 5; got != want {
		t.Errorf("options = %d, want %d: the counters of Grizzly Bears and of Lightning Greaves", got, want)
	}
	if got := optionsOn(c, bears); got != 3 {
		t.Errorf("options on Grizzly Bears = %d, want 3", got)
	}
	if got := optionsOn(c, greaves); got != 2 {
		t.Errorf("options on Lightning Greaves = %d, want 2", got)
	}
	var kinds []model.CounterKind
	for _, o := range c.Options {
		kinds = append(kinds, o.Counter)
	}
	if want := slices.Concat(slices.Repeat([]model.CounterKind{model.CounterKindPlusOnePlusOne}, 3), slices.Repeat([]model.CounterKind{model.CounterKindCharge}, 2)); !slices.Equal(kinds, want) {
		t.Errorf("kinds of the options = %v, want %v: those of Grizzly Bears, which entered first, then those of Lightning Greaves", kinds, want)
	}
	notAmong := []struct {
		name string
		id   model.ObjectID
	}{{"Tekuthal", g.tekuthal}, {"an Island", island}, {"Glorious Anthem", anthem}, {"player 0's creature", brute}, {"player 2's artifact", otherArtifact}}
	for _, tc := range notAmong {
		if got := optionsOn(c, tc.id); got != 0 {
			t.Errorf("options on %s = %d, want 0: it isn't one of the other artifacts and creatures player 1 controls", tc.name, got)
		}
	}
	if got, want := g.Counters(bears, model.CounterKindPlusOnePlusOne), 1; got != want {
		t.Errorf("Counters(Grizzly Bears, +1/+1) = %d, want %d", got, want)
	}
	if got, want := g.Counters(greaves, model.CounterKindCharge), 1; got != want {
		t.Errorf("Counters(Lightning Greaves, charge) = %d, want %d", got, want)
	}
	if got := g.Counters(g.tekuthal, model.CounterKindIndestructible); got != 0 {
		t.Errorf("Counters(Tekuthal, indestructible) = %d, want 0 until the ability resolves", got)
	}
	for _, color := range []model.Color{model.ColorColorless, model.ColorBlue} {
		if got := g.ManaInPool(1, color); got != 0 {
			t.Errorf("ManaInPool(1, %v) = %d, want 0: {1}{U}{U} was paid", color, got)
		}
	}
	if got := g.Life(1); got != 40 {
		t.Errorf("Life(1) = %d, want 40: the {U/P} were paid with {U}", got)
	}

	passAll(t, g.Game)

	if got := g.Counters(g.tekuthal, model.CounterKindIndestructible); got != 1 {
		t.Errorf("Counters(Tekuthal, indestructible) = %d, want 1", got)
	}
	if got, want := g.Counters(g.tekuthal, model.CounterKindPlusOnePlusOne), 4; got != want {
		t.Errorf("Counters(Tekuthal, +1/+1) = %d, want %d: its own weren't removed", got, want)
	}
	untouched := []struct {
		name string
		id   model.ObjectID
		kind model.CounterKind
	}{
		{"Island", island, model.CounterKindCharge},
		{"Glorious Anthem", anthem, model.CounterKindCharge},
		{"Boggart Brute", brute, model.CounterKindMinusOneMinusOne},
		{"player 2's Lightning Greaves", otherArtifact, model.CounterKindCharge},
	}
	for _, tc := range untouched {
		if got := g.Counters(tc.id, tc.kind); got != 4 {
			t.Errorf("Counters(%s) = %d, want 4: it isn't one of the permanents the cost removes from", tc.name, got)
		}
	}
}

// TestRule118_3_TekuthalsAbilityCantBeActivatedWithFewerThanThreeCountersToRemove checks 118.3, 602.2b: counters among the other artifacts and creatures their controller controls
// are fewer than three, whatever is on the permanents the cost doesn't remove from, so the activation is illegal and nothing is paid: no mana is spent, no counter removed,
// no ability is on the stack, and Actions says it can't be paid, until a third counter is there.
func TestRule118_3_TekuthalsAbilityCantBeActivatedWithFewerThanThreeCountersToRemove(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	g := newTekuthalGame(t, removing(&asked))
	bears := g.put(1, "Grizzly Bears", counters{model.CounterKindPlusOnePlusOne, 1})
	greaves := g.put(1, "Lightning Greaves", counters{model.CounterKindCharge, 1})
	engine.PutCounters(g.Game, g.tekuthal, model.CounterKindPlusOnePlusOne, 3)
	g.put(1, "Island", counters{model.CounterKindCharge, 3})
	g.put(0, "Boggart Brute", counters{model.CounterKindMinusOneMinusOne, 3})
	g.addMana()
	payable := func() bool {
		for _, a := range g.Actions(1) {
			if a.Kind == engine.ActionKindActivate && a.Object == g.tekuthal {
				return a.Payable
			}
		}
		t.Fatalf("Actions(1) offers no activation of Tekuthal")
		return false
	}

	if payable() {
		t.Errorf("Actions(1) says Tekuthal's ability can be paid with 2 counters among the others")
	}
	if err := g.ActivateAbility(1, g.tekuthal, tekuthalRemovesCounters, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughCounters) {
		t.Errorf("ActivateAbility(1, Tekuthal) with 2 counters among the others error = %v, want %v", err, engine.ErrNotEnoughCounters)
	}

	if got := len(g.Stack()); got != 0 {
		t.Errorf("len(Stack()) = %d, want 0", got)
	}
	if got := g.ManaInPool(1, model.ColorBlue); got != 2 {
		t.Errorf("ManaInPool(1, U) = %d, want 2: nothing was paid", got)
	}
	if got := g.Counters(bears, model.CounterKindPlusOnePlusOne) + g.Counters(greaves, model.CounterKindCharge); got != 2 {
		t.Errorf("counters on Grizzly Bears and Lightning Greaves = %d, want 2: nothing was removed", got)
	}
	if len(asked) != 0 {
		t.Errorf("choices of the counters to remove = %d, want 0: there was nothing to choose", len(asked))
	}

	engine.PutCounters(g.Game, greaves, model.CounterKindCharge, 1)

	if !payable() {
		t.Errorf("Actions(1) says Tekuthal's ability can't be paid with 3 counters among the others")
	}
	if err := g.ActivateAbility(1, g.tekuthal, tekuthalRemovesCounters, engine.CastChoices{}); err != nil {
		t.Errorf("ActivateAbility(1, Tekuthal) with 3 counters among the others returned unexpected error: %v", err)
	}
}

// TestRule107_4f_TekuthalsPhyrexianManaIsPaidWithLifeAlongsideTheCounters checks 107.4f, 601.2h: with {1} only, player 1 pays the two {U/P} with 4 life, and still removes the counters.
func TestRule107_4f_TekuthalsPhyrexianManaIsPaidWithLifeAlongsideTheCounters(t *testing.T) {
	t.Parallel()

	g := newTekuthalGame(t, nil)
	bears := g.put(1, "Grizzly Bears", counters{model.CounterKindPlusOnePlusOne, 3})
	engine.AddMana(g.Game, 1, model.ColorColorless)

	if err := g.ActivateAbility(1, g.tekuthal, tekuthalRemovesCounters, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(1, Tekuthal) with {1} and 40 life returned unexpected error: %v", err)
	}

	if got := g.Life(1); got != 36 {
		t.Errorf("Life(1) = %d, want 36: two {U/P} were paid with 2 life each", got)
	}
	if got := g.Counters(bears, model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Counters(Grizzly Bears, +1/+1) = %d, want 0", got)
	}
}

// TestRule118_3_TekuthalsAbilityCantBePaidWithCountersWithoutTheRestOfItsCost checks 118.3, 601.2h: partial payments are not allowed: with the counters but no mana,
// {1} can't be paid, so the activation is illegal, nothing is paid, and the counters stay.
func TestRule118_3_TekuthalsAbilityCantBePaidWithCountersWithoutTheRestOfItsCost(t *testing.T) {
	t.Parallel()

	g := newTekuthalGame(t, nil)
	bears := g.put(1, "Grizzly Bears", counters{model.CounterKindPlusOnePlusOne, 3})

	if err := g.ActivateAbility(1, g.tekuthal, tekuthalRemovesCounters, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("ActivateAbility(1, Tekuthal) with no mana error = %v, want %v", err, engine.ErrNotEnoughMana)
	}

	if got := g.Counters(bears, model.CounterKindPlusOnePlusOne); got != 3 {
		t.Errorf("Counters(Grizzly Bears, +1/+1) = %d, want 3: nothing was paid", got)
	}
	if got := g.Life(1); got != 40 {
		t.Errorf("Life(1) = %d, want 40: nothing was paid", got)
	}
}

// tekuthalSpell is a spell player 0 casts at Tekuthal: its mana, and its targets for Tekuthal and a Colossal Dreadmaw.
type tekuthalSpell struct {
	name    string
	mana    []model.Color
	targets func(tekuthal, dreadmaw model.ObjectID) [][]model.Target
}

// assassinsTrophy is Assassin's Trophy, which destroys Tekuthal.
func assassinsTrophy() tekuthalSpell {
	return tekuthalSpell{name: "Assassin's Trophy", mana: []model.Color{model.ColorBlack, model.ColorGreen}, targets: func(tekuthal, _ model.ObjectID) [][]model.Target {
		return oneEach(model.TargetObject(tekuthal))
	}}
}

// infectiousBite is Infectious Bite, which has Colossal Dreadmaw deal 6 damage to Tekuthal.
func infectiousBite() tekuthalSpell {
	return tekuthalSpell{name: "Infectious Bite", mana: []model.Color{model.ColorGreen, model.ColorGreen}, targets: func(tekuthal, dreadmaw model.ObjectID) [][]model.Target {
		return oneEach(model.TargetObject(dreadmaw), model.TargetObject(tekuthal))
	}}
}

// controlsTekuthalAfter reports whether player 1 still controls Tekuthal after player 0 casts the spell at it and it resolves, with its ability resolved first or not.
func controlsTekuthalAfter(t *testing.T, spell tekuthalSpell, activated bool) bool {
	t.Helper()

	g := newTekuthalGame(t, nil)
	g.put(1, "Grizzly Bears", counters{model.CounterKindPlusOnePlusOne, 3})
	dreadmaw := engine.PutOntoBattlefield(g.Game, 0, "Colossal Dreadmaw")
	if activated {
		if err := g.activate(); err != nil {
			t.Fatalf("ActivateAbility(1, Tekuthal) returned unexpected error: %v", err)
		}
		passAll(t, g.Game)
	}
	for _, c := range spell.mana {
		engine.AddMana(g.Game, 0, c)
	}
	for range 3 {
		if p, ok := engine.PriorityPlayer(g.Game); ok && p == 0 {
			break
		}
		mustPass(t, g.Game, g.Game.WaitsOn().Player) // player 0 is the last to receive priority
	}
	card := engine.PutInHand(g.Game, 0, spell.name)[0]

	if err := g.CastSpell(0, card, engine.CastChoices{Targets: spell.targets(g.tekuthal, dreadmaw)}); err != nil {
		t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", spell.name, err)
	}
	passAll(t, g.Game)
	return controls(g.Game, 1, g.tekuthal)
}

// TestRule702_12b_TekuthalIsDestroyedWithoutAnIndestructibleCounter checks 702.12b, 704.5g: before its ability resolved, Tekuthal is destroyed by Assassin's Trophy,
// and by the 6 damage of Colossal Dreadmaw, from Infectious Bite.
func TestRule702_12b_TekuthalIsDestroyedWithoutAnIndestructibleCounter(t *testing.T) {
	t.Parallel()

	if controlsTekuthalAfter(t, assassinsTrophy(), false) {
		t.Errorf("player 1 controls Tekuthal after Assassin's Trophy, without a counter")
	}
	if controlsTekuthalAfter(t, infectiousBite(), false) {
		t.Errorf("player 1 controls Tekuthal after Infectious Bite, without a counter")
	}
}

// TestRule702_12b_TekuthalIsNotDestroyedWithAnIndestructibleCounter checks 702.12b, 704.5g, 122.1b: once its ability resolved, Tekuthal isn't destroyed by Assassin's Trophy
// nor by the 6 damage of Colossal Dreadmaw, from Infectious Bite.
func TestRule702_12b_TekuthalIsNotDestroyedWithAnIndestructibleCounter(t *testing.T) {
	t.Parallel()

	if !controlsTekuthalAfter(t, assassinsTrophy(), true) {
		t.Errorf("player 1 doesn't control Tekuthal after Assassin's Trophy, with a counter")
	}
	if !controlsTekuthalAfter(t, infectiousBite(), true) {
		t.Errorf("player 1 doesn't control Tekuthal after Infectious Bite, with a counter")
	}
}

// TestRule613_7c_TekuthalLosesItsIndestructibleCounterKeywordToLaterHumility checks 613.1f, 613.7c: once Tekuthal has its indestructible counter, Humility that enters afterward has it
// lose all abilities, indestructible too, and the activated ability; the counter stays.
func TestRule613_7c_TekuthalLosesItsIndestructibleCounterKeywordToLaterHumility(t *testing.T) {
	t.Parallel()

	g := newTekuthalGame(t, nil)
	g.put(1, "Grizzly Bears", counters{model.CounterKindPlusOnePlusOne, 3})
	if err := g.activate(); err != nil {
		t.Fatalf("ActivateAbility(1, Tekuthal) returned unexpected error: %v", err)
	}
	passAll(t, g.Game)
	if !engine.HasKeyword(g.Game, g.tekuthal, model.KeywordIndestructible) {
		t.Fatalf("Tekuthal isn't indestructible after its ability resolved")
	}

	engine.PutOntoBattlefield(g.Game, 0, "Humility")

	if engine.HasKeyword(g.Game, g.tekuthal, model.KeywordIndestructible) {
		t.Errorf("Tekuthal is indestructible with Humility, which entered after the counter was put")
	}
	if got := g.Counters(g.tekuthal, model.CounterKindIndestructible); got != 1 {
		t.Errorf("Counters(Tekuthal, indestructible) = %d, want 1: the counter stays", got)
	}
	g.addMana()
	if err := g.ActivateAbility(1, g.tekuthal, tekuthalRemovesCounters, engine.CastChoices{}); !errors.Is(err, engine.ErrNoActivatedAbility) {
		t.Errorf("ActivateAbility(1, Tekuthal) under Humility error = %v, want %v", err, engine.ErrNoActivatedAbility)
	}
}

// TestRule122_6_RemovingCountersAsACostIsNotPutting checks 122.6, issue 84: with Vorinclex, Monstrous Raider under player 1's control, removing three counters removes exactly
// three: its replacement is about putting counters, and doubles only the indestructible counter Tekuthal's ability puts.
func TestRule122_6_RemovingCountersAsACostIsNotPutting(t *testing.T) {
	t.Parallel()

	g := newTekuthalGame(t, nil)
	bears := g.put(1, "Grizzly Bears", counters{model.CounterKindPlusOnePlusOne, 5})
	g.put(1, vorinclex)

	if err := g.activate(); err != nil {
		t.Fatalf("ActivateAbility(1, Tekuthal) returned unexpected error: %v", err)
	}
	passAll(t, g.Game)

	if got := g.Counters(bears, model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Counters(Grizzly Bears, +1/+1) = %d, want 2: three were removed", got)
	}
	if got := g.Counters(g.tekuthal, model.CounterKindIndestructible); got != 2 {
		t.Errorf("Counters(Tekuthal, indestructible) = %d, want 2: Vorinclex doubled the ones put", got)
	}
}

// TestTekuthalsCounterChoiceIsWaitedForAndCloned checks that a game that waits for the choice of the counters to remove, as the ability is activated, rather than have it made at once,
// comes to what making it at once does, and so does a clone made as it waits, given the same options; other options have it come to something else (issue 53, 602.2b).
func TestTekuthalsCounterChoiceIsWaitedForAndCloned(t *testing.T) {
	t.Parallel()

	setUp := func(t *testing.T, chooser engine.Chooser) (tekuthalGame, model.ObjectID, model.ObjectID) {
		t.Helper()

		g := newTekuthalGame(t, chooser)
		bears := g.put(1, "Grizzly Bears", counters{model.CounterKindPlusOnePlusOne, 3})
		greaves := g.put(1, "Lightning Greaves", counters{model.CounterKindCharge, 2})
		return g, bears, greaves
	}
	var asked []choices.Choice
	atOnce, _, _ := setUp(t, removing(&asked, removal{"Grizzly Bears", model.CounterKindPlusOnePlusOne}, removal{"Grizzly Bears", model.CounterKindPlusOnePlusOne}, removal{"Lightning Greaves", model.CounterKindCharge}))
	if err := atOnce.activate(); err != nil {
		t.Fatalf("ActivateAbility(1, Tekuthal) returned unexpected error: %v", err)
	}
	payWithMana := waiter{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionPayPhyrexian {
			return nil
		}
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Kind == choices.OptionKindMana })}
	}}
	g, bears, greaves := setUp(t, payWithMana)

	if err := g.activate(); err != nil {
		t.Fatalf("ActivateAbility(1, Tekuthal) with a game that waits returned unexpected error: %v", err)
	}

	c, ok := engine.Waiting(g.Game)
	if !ok || c.Player != 1 || c.Purpose.Action != model.ActionRemoveCounters {
		t.Fatalf("Waiting() = %+v, %t, want player 1's choice of the counters to remove", c, ok)
	}
	choose := func(removals ...removal) []int { return counterIndexes(g.ViewOf(c.Player), c, removals...) }
	clone, other := g.Clone(), g.Clone()
	same := choose(removal{"Grizzly Bears", model.CounterKindPlusOnePlusOne}, removal{"Grizzly Bears", model.CounterKindPlusOnePlusOne}, removal{"Lightning Greaves", model.CounterKindCharge})
	mustChoose(t, g.Game, same...)
	mustChoose(t, clone, same...)
	mustChoose(t, other, choose(removal{"Grizzly Bears", model.CounterKindPlusOnePlusOne}, removal{"Lightning Greaves", model.CounterKindCharge}, removal{"Lightning Greaves", model.CounterKindCharge})...)

	if got, want := g.Game.Fingerprint(), atOnce.Game.Fingerprint(); got != want {
		t.Errorf("game that waited came to\n%s, want\n%s, as when the choice is made at once", got, want)
	}
	if got, want := clone.Fingerprint(), g.Game.Fingerprint(); got != want {
		t.Errorf("clone came to\n%s, want\n%s", got, want)
	}
	if got, notWant := other.Fingerprint(), g.Game.Fingerprint(); got == notWant {
		t.Errorf("clone given other options came to the same:\n%s", got)
	}
	if got := g.Counters(bears, model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Counters(Grizzly Bears, +1/+1) = %d, want 1", got)
	}
	if got := g.Counters(greaves, model.CounterKindCharge); got != 1 {
		t.Errorf("Counters(Lightning Greaves, charge) = %d, want 1", got)
	}
}

// TestRule602_2b_TekuthalsCostOffersTheLoyaltyCountersOfThePlaneswalkersItsControllerControls checks 602.2b, 118.3, 122.1e, issue 88: the counters among "other artifacts, creatures, and
// planeswalkers you control" include the loyalty counters of the Vraska player 1 controls, but not those of the one player 0 controls. Player 1 has four counters, three of them loyalty
// counters and one of a Grizzly Bears, and chooses three of them.
func TestRule602_2b_TekuthalsCostOffersTheLoyaltyCountersOfThePlaneswalkersItsControllerControls(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	g := newTekuthalGame(t, removing(&asked))
	bears := g.put(1, "Grizzly Bears", counters{model.CounterKindPlusOnePlusOne, 1})
	mine := g.put(1, vraska, counters{model.CounterKindLoyalty, 3})
	theirs := g.put(0, vraska, counters{model.CounterKindLoyalty, 4})

	if err := g.activate(); err != nil {
		t.Fatalf("ActivateAbility(1, Tekuthal) returned unexpected error: %v", err)
	}

	if len(asked) != 1 {
		t.Fatalf("choices of the counters to remove = %d, want 1", len(asked))
	}
	c := asked[0]
	for name, want := range map[string]struct {
		id model.ObjectID
		n  int
	}{"Grizzly Bears": {bears, 1}, "the Vraska player 1 controls": {mine, 3}, "the Vraska player 0 controls": {theirs, 0}} {
		if got := optionsOn(c, want.id); got != want.n {
			t.Errorf("options on %s = %d, want %d", name, got, want.n)
		}
	}
	if got := g.Counters(mine, model.CounterKindLoyalty) + g.Counters(bears, model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("counters left on player 1's Vraska and Grizzly Bears = %d, want 1: three were removed as the cost", got)
	}
	if got := g.Counters(theirs, model.CounterKindLoyalty); got != 4 {
		t.Errorf("loyalty counters on player 0's Vraska = %d, want 4", got)
	}
}

// oldManOfTheSea is Old Man of the Sea: "{T}: Gain control of target creature with power less than or equal to Old Man of the Sea's power for as long as Old Man of the Sea remains tapped
// and that creature's power remains less than or equal to Old Man of the Sea's power".
func oldManOfTheSea() *model.OracleCard {
	weaker := func(v model.View, o model.Object) bool { return o.Power <= v.Object(v.Source()).Power }
	return model.PartlyWired(model.Permanent(model.CopiableValues{
		Name: "Old Man of the Sea", ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlue: 2}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Djinn"), Power: 2, Toughness: 3,
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost: model.Cost{Tap: true},
			Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Where: weaker}), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, target := range targets {
					remains := model.ForAsLongAs(func(v model.View) bool { return v.Object(v.Source()).Tapped && weaker(v, v.Object(target)) })
					ctx.Create(remains, model.Continuous{Objects: model.TheseObjects{target}, Mods: []model.Mod{model.GainControl{}}})
				}
			}),
		}},
	}), "that you may choose not to untap it, which the test doesn't read")
}

// TestRule611_2b_CountersRemovedAtOnceEndNoEffectInBetween checks 611.2b, 122.1: Old Man of the Sea and the Grizzly Bears it took, each with a +1/+1 counter, are 3/4 and 3/3.
// Player 0 removes both counters for Tekuthal's cost, that of Old Man first. They go at once, so there is no time at which the Bears' power is greater, and player 0 keeps them.
func TestRule611_2b_CountersRemovedAtOnceEndNoEffectInBetween(t *testing.T) {
	t.Parallel()

	g, ids := newNamedCostGame(t, []*model.OracleCard{oldManOfTheSea()}, "Old Man of the Sea", tekuthal, "Lightning Greaves")
	oldMan, greaves := ids[0], ids[2]
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutCounters(g, oldMan, model.CounterKindPlusOnePlusOne, 1)
	engine.PutCounters(g, bears, model.CounterKindPlusOnePlusOne, 1)
	engine.PutCounters(g, greaves, model.CounterKindCharge, 1)
	if err := g.ActivateAbility(0, oldMan, 0, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}); err != nil {
		t.Fatalf("ActivateAbility(0, Old Man of the Sea) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	if !controls(g, 0, bears) {
		t.Fatal("player 0 doesn't control Grizzly Bears, want them taken by Old Man of the Sea")
	}
	engine.AddMana(g, 0, model.ColorColorless)

	if err := g.ActivateAbility(0, ids[1], tekuthalRemovesCounters, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Tekuthal) returned unexpected error: %v", err)
	}

	for _, id := range []model.ObjectID{oldMan, bears} {
		if got := g.Counters(id, model.CounterKindPlusOnePlusOne); got != 0 {
			t.Errorf("Counters(%s, +1/+1) = %d, want 0", g.Name(id), got)
		}
	}
	if !controls(g, 0, bears) {
		t.Error("player 0 no longer controls Grizzly Bears, want them kept: both counters went at once")
	}
}
