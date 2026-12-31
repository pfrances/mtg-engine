package engine_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// startAt returns a start at the step of player 0's third turn, with the permanents, between two players of 20 life with a library each.
func startAt(step model.Step, battlefield ...engine.Permanent) engine.Start {
	return engine.Start{Turn: 3, Active: 0, Step: step, Battlefield: battlefield, Players: []engine.PlayerStart{
		{Life: 20, Library: engine.NewLibrary("Island", "Island")},
		{Life: 20, Library: engine.NewLibrary("Island", "Island")},
	}}
}

// TestRule503_1a_AStartAtTheUpkeepTriggersItsAbilities checks that a start at the upkeep has the abilities that trigger at its beginning on the stack as the active player
// receives priority (503.1a): Phyrexian Arena's.
func TestRule503_1a_AStartAtTheUpkeepTriggersItsAbilities(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepUpkeep, engine.Permanent{Card: "Phyrexian Arena", Owner: 0, EnteredUnder: 0}))

	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want Phyrexian Arena's trigger", got)
	}
	passAll(g)
	if got, want := g.Life(0), 19; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
	if got := len(g.Hand(0)); got != 1 {
		t.Errorf("len(Hand(0)) = %d, want 1", got)
	}
}

// TestRule800_4k_TheTurnThatBeginsInPlaceOfAStartsIsTheNextPlayers checks that the turn that begins in place of a start's, whose active player lost before it began (800.4k),
// is the next player's in full: their permanents untap (502.3), their upkeep's abilities trigger (503.1a), and those they controlled at the start aren't summoning sick (302.6),
// at turn 1 as later.
func TestRule800_4k_TheTurnThatBeginsInPlaceOfAStartsIsTheNextPlayers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		turn int
	}{
		{name: "turn_1", turn: 1},
		{name: "turn_4", turn: 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{}, engine.Start{Turn: tc.turn, Active: 0, Step: model.StepUpkeep,
				Battlefield: []engine.Permanent{
					{Card: "Phyrexian Arena", Owner: 1, EnteredUnder: 1, SummoningSick: true},
					{Card: "Llanowar Elves", Owner: 1, EnteredUnder: 1, SummoningSick: true, Tapped: true},
				},
				Players: []engine.PlayerStart{
					{Life: 0, Library: engine.NewLibrary("Island")},
					{Life: 20, Library: engine.NewLibrary("Island", "Island")},
					{Life: 20, Library: engine.NewLibrary("Island", "Island")},
				}})
			const elves = 2

			if g.ActivePlayer() != 1 || g.Step() != model.StepUpkeep {
				t.Fatalf("ActivePlayer() = %d in step %v, want player 1's upkeep", g.ActivePlayer(), g.Step())
			}
			if got := len(g.Stack()); got != 1 {
				t.Errorf("len(Stack()) = %d, want Phyrexian Arena's trigger", got)
			}
			if tapped, _ := g.IsTapped(elves); tapped {
				t.Errorf("IsTapped(Llanowar Elves) = true, want untapped by player 1's untap step")
			}
			if err := g.TapForMana(1, elves, engine.ManaChoice{}); err != nil {
				t.Errorf("TapForMana(Llanowar Elves) error = %v, want nil: player 1 controlled it since before their turn began", err)
			}
		})
	}
}

// TestRule302_6_AnotherPlayersPermanentKeepsItsSicknessInTheTurnThatBeginsInPlaceOfAStarts checks that in the next player's turn, begun in place of a start's
// whose active player lost before it began (800.4k), a third player's permanent is summoning sick as the start says (302.6): player 2's Llanowar Elves, at turn 1
// before any turn of player 2's, and at turn 4.
func TestRule302_6_AnotherPlayersPermanentKeepsItsSicknessInTheTurnThatBeginsInPlaceOfAStarts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		turn int
		sick bool
	}{
		{name: "sick_turn_1", turn: 1, sick: true},
		{name: "sick_turn_4", turn: 4, sick: true},
		{name: "not_sick_turn_4", turn: 4, sick: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			const elves = 1
			g := mustStartAt(t, engine.Config{}, engine.Start{Turn: tc.turn, Active: 0, Step: model.StepUpkeep,
				Battlefield: []engine.Permanent{{Card: "Llanowar Elves", Owner: 2, EnteredUnder: 2, SummoningSick: tc.sick}},
				Players: []engine.PlayerStart{
					{Life: 0, Library: engine.NewLibrary("Island")},
					{Life: 20, Library: engine.NewLibrary("Island", "Island")},
					{Life: 20, Library: engine.NewLibrary("Island", "Island")},
				}})
			mustPassToPlayer(t, g, 2) // player 1 passes in their upkeep

			if err := g.TapForMana(2, elves, engine.ManaChoice{}); (err == nil) == tc.sick {
				t.Errorf("TapForMana(Llanowar Elves) error = %v, want refused %t", err, tc.sick)
			}
		})
	}
}

// TestRule613_7d_TheBattlefieldsOrderIsItsTimestampOrder checks that the permanents of a start take their timestamps in the order it lists them (613.7d), whoever they belong to,
// and that Battlefield[i] is object i+1 (#248): Humility is 1/1 after Opalescence and 4/4 before it (613.6).
func TestRule613_7d_TheBattlefieldsOrderIsItsTimestampOrder(t *testing.T) {
	t.Parallel()

	humility := engine.Permanent{Card: "Humility", Owner: 0, EnteredUnder: 0}
	opalescence := engine.Permanent{Card: "Opalescence", Owner: 1, EnteredUnder: 1}
	tests := []struct {
		name        string
		battlefield []engine.Permanent
		humility    model.ObjectID
		want        int
	}{
		{name: "opalescence_first", battlefield: []engine.Permanent{opalescence, humility}, humility: 2, want: 1},
		{name: "humility_first", battlefield: []engine.Permanent{humility, opalescence}, humility: 1, want: 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, tc.battlefield...))

			if got := g.Name(tc.humility); got != "Humility" {
				t.Fatalf("Name(%d) = %q, want Humility", tc.humility, got)
			}
			if got := g.Power(tc.humility); got != tc.want {
				t.Errorf("Power(Humility) = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestRule613_7c_AStartsKeywordCountersTakeTheirPermanentsTimestamp checks that the keyword counters of a permanent of a start have timestamps just after its own (613.7c):
// the two indestructible counters on Grizzly Bears listed after Humility keep its keyword, and those on Bears listed before lose it (613.1f).
func TestRule613_7c_AStartsKeywordCountersTakeTheirPermanentsTimestamp(t *testing.T) {
	t.Parallel()

	humility := engine.Permanent{Card: "Humility", Owner: 0, EnteredUnder: 0}
	bears := engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1, Counters: model.CountersOf(model.CounterKindIndestructible, 2)}
	tests := []struct {
		name        string
		battlefield []engine.Permanent
		bears       model.ObjectID
		want        bool
	}{
		{name: "bears_first", battlefield: []engine.Permanent{bears, humility}, bears: 1, want: false},
		{name: "humility_first", battlefield: []engine.Permanent{humility, bears}, bears: 2, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, tc.battlefield...))

			o, _ := g.Object(tc.bears)
			if got := o.Keywords.Has(model.KeywordIndestructible); got != tc.want {
				t.Errorf("Object(Grizzly Bears).Keywords has indestructible = %t, want %t", got, tc.want)
			}
			if got := o.Counters.Of(model.CounterKindIndestructible); got != 2 {
				t.Errorf("Object(Grizzly Bears).Counters indestructible = %d, want 2", got)
			}
		})
	}
}

// TestRule302_6_AStartsPermanentsAreSummoningSickAsItSays checks that a creature of a start can attack, and tap for mana, as its SummoningSick says (302.6).
func TestRule302_6_AStartsPermanentsAreSummoningSickAsItSays(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		sick bool
	}{
		{name: "sick", sick: true},
		{name: "not_sick", sick: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{}, startAt(model.StepDeclareAttackers,
				engine.Permanent{Card: "Grizzly Bears", Owner: 0, EnteredUnder: 0, SummoningSick: tc.sick},
				engine.Permanent{Card: "Llanowar Elves", Owner: 0, EnteredUnder: 0, SummoningSick: tc.sick},
				engine.Permanent{Card: "Zulaport Cutthroat", Owner: 0, EnteredUnder: 0}, // one that can attack, so that the game waits on the declaration either way
			))
			const bears, elves = 1, 2

			if got := g.CanAttack(bears); got == tc.sick {
				t.Errorf("CanAttack(Grizzly Bears) = %t, want %t", got, !tc.sick)
			}
			mustDeclareAttackers(t, g)
			if err := g.TapForMana(0, elves, engine.ManaChoice{}); (err == nil) == tc.sick {
				t.Errorf("TapForMana(Llanowar Elves) error = %v, want refused %t", err, tc.sick)
			}
		})
	}
}

// TestRule110_2_AStartsPermanentIsControlledByThePlayerItEnteredUnder checks that a permanent of a start entered under another player than its owner is theirs (110.2).
func TestRule110_2_AStartsPermanentIsControlledByThePlayerItEnteredUnder(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 0}))

	if o, _ := g.Object(1); o.Owner != 1 || o.Controller != 0 {
		t.Errorf("Object(Grizzly Bears) owner %d, controller %d, want 1 and 0", o.Owner, o.Controller)
	}
}

// TestRule502_3_AStartAtTheUntapStepUntapsTheActivePlayersPermanents checks that a start at the untap step untaps the active player's permanents and no other's (502.3),
// then goes on to the upkeep (502.4).
func TestRule502_3_AStartAtTheUntapStepUntapsTheActivePlayersPermanents(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepUntap,
		engine.Permanent{Card: "Forest", Owner: 0, EnteredUnder: 0, Tapped: true},
		engine.Permanent{Card: "Forest", Owner: 1, EnteredUnder: 1, Tapped: true},
	))

	ours, _ := g.IsTapped(1)
	theirs, _ := g.IsTapped(2)
	if ours || !theirs {
		t.Errorf("IsTapped(player 0's Forest) = %t, IsTapped(player 1's Forest) = %t, want false and true", ours, theirs)
	}
	if got := g.Step(); got != model.StepUpkeep {
		t.Errorf("Step() = %v, want %v", got, model.StepUpkeep)
	}
}

// TestRule704_5g_ALethallyDamagedCreatureOfAStartIsDestroyedBeforeItsStep checks that a creature of a start with lethal damage is destroyed before the step begins (704.3, 704.5g):
// it can't be declared as an attacker, and what its dying triggers waits for the first priority (603.3), Zulaport Cutthroat's.
func TestRule704_5g_ALethallyDamagedCreatureOfAStartIsDestroyedBeforeItsStep(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepDeclareAttackers,
		engine.Permanent{Card: "Zulaport Cutthroat", Owner: 0, EnteredUnder: 0},
		engine.Permanent{Card: "Grizzly Bears", Owner: 0, EnteredUnder: 0, Damage: 2},
	))
	const bears = 2

	if got := names(g, g.Graveyard(0)); !cmp.Equal(got, []string{"Grizzly Bears"}) {
		t.Errorf("Graveyard(0) = %v, want [Grizzly Bears]", got)
	}
	if g.CanAttack(bears) {
		t.Errorf("CanAttack(Grizzly Bears) = true, want false")
	}
	if p, ok := engine.DeclaringPlayer(g); !ok || p != 0 {
		t.Fatalf("DeclaringPlayer() = %d, %t, want 0: declaring attackers comes before priority (508.1)", p, ok)
	}
	if got := len(g.Stack()); got != 0 {
		t.Errorf("len(Stack()) before the declaration = %d, want 0", got)
	}
	mustDeclareAttackers(t, g)
	if got := len(g.Stack()); got != 1 {
		t.Errorf("len(Stack()) at the first priority = %d, want Zulaport Cutthroat's trigger", got)
	}
}

// TestRule704_5j_TwoLegendsOfAStartAreOneAsItsStepBegins checks that the legend rule applies to a start before its step begins (704.3, 704.5j):
// of two Jin-Gitaxias, Core Augur at the end step, one is left, and one ability triggers at its beginning.
func TestRule704_5j_TwoLegendsOfAStartAreOneAsItsStepBegins(t *testing.T) {
	t.Parallel()

	jin := engine.Permanent{Card: "Jin-Gitaxias, Core Augur", Owner: 0, EnteredUnder: 0}
	g := mustStartAt(t, engine.Config{}, startAt(model.StepEnd, jin, jin))

	if got := permanentNames(g, 0); !cmp.Equal(got, []string{"Jin-Gitaxias, Core Augur"}) {
		t.Errorf("Permanents(0) = %v, want one Jin-Gitaxias", got)
	}
	if got := len(g.Stack()); got != 1 {
		t.Errorf("len(Stack()) = %d, want one trigger", got)
	}
}

// TestRule704_5j_AStartWaitsForTheLegendRulesChoiceInItsStep checks that the choice the legend rule asks of a start's player is waited for in the start's step and turn (704.5j, #248),
// and that the game goes on from its answer, the start's act done again from the game as built: the Jin-Gitaxias kept is the one chosen.
func TestRule704_5j_AStartWaitsForTheLegendRulesChoiceInItsStep(t *testing.T) {
	t.Parallel()

	jin := engine.Permanent{Card: "Jin-Gitaxias, Core Augur", Owner: 0, EnteredUnder: 0}
	g := mustStartAt(t, engine.Config{Chooser: waiter{}}, startAt(model.StepEnd, jin, jin))

	c, ok := engine.Waiting(g)
	if !ok || c.Player != 0 {
		t.Fatalf("Waiting() = %+v, %t, want player 0's choice of the legend to keep", c, ok)
	}
	if g.Step() != model.StepEnd || g.Turn() != 3 || g.ActivePlayer() != 0 {
		t.Errorf("Step(), Turn(), ActivePlayer() = %v, %d, %d while waiting, want %v, 3, 0", g.Step(), g.Turn(), g.ActivePlayer(), model.StepEnd)
	}
	mustAnswer(t, g, indexes(c, 2)...)
	if c, ok := engine.Waiting(g); ok && c.Purpose.Action == model.ActionKeepLegendary {
		t.Fatalf("Waiting() = %+v after the answer, want the legend rule's choice made", c)
	}

	if got := g.Permanents(0); !cmp.Equal(got, []model.ObjectID{2}) {
		t.Errorf("Permanents(0) = %v, want [2], the Jin-Gitaxias kept", got)
	}
}

// TestRule704_3_AStartsStateBasedActionsAreCheckedAgainUntilNoneApplies checks that the check of a start's state-based actions is repeated until none is performed
// before its step begins (704.3): Myr Galvanizer, lethally damaged, is destroyed (704.5g), then Darksteel Myr, which a -1/-1 counter leaves at 0 toughness without it,
// is put into the graveyard (704.5f), before the declare attackers step would have it attack.
func TestRule704_3_AStartsStateBasedActionsAreCheckedAgainUntilNoneApplies(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepDeclareAttackers,
		engine.Permanent{Card: "Myr Galvanizer", Owner: 0, EnteredUnder: 0, Damage: 2},
		engine.Permanent{Card: "Darksteel Myr", Owner: 0, EnteredUnder: 0, Counters: model.CountersOf(model.CounterKindMinusOneMinusOne, 1)},
	))

	if got := names(g, g.Graveyard(0)); !cmp.Equal(got, []string{"Myr Galvanizer", "Darksteel Myr"}) {
		t.Errorf("Graveyard(0) = %v, want [Myr Galvanizer Darksteel Myr]", got)
	}
}

// TestRule514_2_AStartAtTheCleanupStepRemovesTheDamage checks that the damage marked on a permanent of a start at the cleanup step is removed (514.2).
func TestRule514_2_AStartAtTheCleanupStepRemovesTheDamage(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepCleanup, engine.Permanent{Card: "Grizzly Bears", Owner: 0, EnteredUnder: 0, Damage: 1}))

	if got := g.Damage(1); got != 0 {
		t.Errorf("Damage(Grizzly Bears) = %d, want 0", got)
	}
	if g.Turn() != 4 {
		t.Errorf("Turn() = %d, want 4", g.Turn())
	}
}

// TestRule511_3_AStartAtTheEndOfCombatGoesOnToTheSecondMainPhase checks that a start at the end of combat step goes on, once every player passes, to the postcombat main phase (511.3).
func TestRule511_3_AStartAtTheEndOfCombatGoesOnToTheSecondMainPhase(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepEndOfCombat, engine.Permanent{Card: "Grizzly Bears", Owner: 0, EnteredUnder: 0, Damage: 1}))

	passAll(g)
	if got := g.Step(); got != model.StepPostcombatMain {
		t.Errorf("Step() = %v, want %v", got, model.StepPostcombatMain)
	}
	if got := g.Damage(1); got != 1 {
		t.Errorf("Damage(Grizzly Bears) = %d, want 1 until the cleanup step", got)
	}
}

// TestRule111_2_AStartsTokenCeasesToExistOffTheBattlefield checks that a token of a start, a copy of a card owned by the player it entered under (111.2), ceases to exist
// once Swords to Plowshares exiles it (704.5d).
func TestRule111_2_AStartsTokenCeasesToExistOffTheBattlefield(t *testing.T) {
	t.Parallel()

	start := startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1, Token: true},
		engine.Permanent{Card: "Plains", Owner: 0, EnteredUnder: 0},
	)
	start.Players[0].Hand = []string{"Swords to Plowshares"}
	g := mustStartAt(t, engine.Config{}, start)
	const token, plains = 1, 2

	if o, _ := g.Object(token); !o.Token || o.Owner != 1 {
		t.Fatalf("Object(token) = %+v, want a token player 1 owns", o)
	}
	mustTapForMana(t, g, 0, plains)
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: oneEach(model.TargetObject(token))}); err != nil {
		t.Fatalf("CastSpell(Swords to Plowshares) returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	if got := g.Exile(); len(got) != 0 {
		t.Errorf("Exile() = %v, want none: the token ceased to exist", names(g, got))
	}
	if got, want := g.Life(1), 22; got != want {
		t.Errorf("Life(1) = %d, want %d", got, want)
	}
}

// TestRule712_6_AStartsDoubleFacedPermanentWithItsBackFaceUp checks that a double-faced permanent of a start stated with its back face up has its back face's characteristics:
// transformed Archangel Avacyn (712.6d), and the land face of Shatterskull Smashing (712.6e).
func TestRule712_6_AStartsDoubleFacedPermanentWithItsBackFaceUp(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Archangel Avacyn", Owner: 0, EnteredUnder: 0, BackFaceUp: true},
		engine.Permanent{Card: "Shatterskull Smashing", Owner: 0, EnteredUnder: 0, BackFaceUp: true},
	))

	avacyn, _ := g.Object(1)
	if avacyn.Name != "Avacyn, the Purifier" || !avacyn.Transformed {
		t.Errorf("Object(1) = %q, transformed %t, want Avacyn, the Purifier transformed", avacyn.Name, avacyn.Transformed)
	}
	if shatterskull, _ := g.Object(2); shatterskull.Name != "Shatterskull, the Hammer Pass" || !shatterskull.Types.Has(model.CardTypeLand) {
		t.Errorf("Object(2) = %q of types %v, want the land Shatterskull, the Hammer Pass", shatterskull.Name, shatterskull.Types)
	}
}

// TestNewGameAtRefusesAPermanentThatCantBe checks that NewGameAt refuses a permanent whose fields break their docs (#248).
func TestNewGameAtRefusesAPermanentThatCantBe(t *testing.T) {
	t.Parallel()

	bears := engine.Permanent{Card: "Grizzly Bears", Owner: 0, EnteredUnder: 0}
	with := func(change func(*engine.Permanent)) engine.Permanent {
		p := bears
		change(&p)
		return p
	}
	tests := []struct {
		name  string
		start engine.Start
	}{
		{name: "owner_unknown", start: startAt(model.StepPrecombatMain, with(func(p *engine.Permanent) { p.Owner = 2 }))},
		{name: "entered_under_unknown", start: startAt(model.StepPrecombatMain, with(func(p *engine.Permanent) { p.EnteredUnder = -1 }))},
		{name: "token_entered_under_another", start: startAt(model.StepPrecombatMain, with(func(p *engine.Permanent) { p.Token, p.EnteredUnder = true, 1 }))},
		{name: "instant", start: startAt(model.StepPrecombatMain, engine.Permanent{Card: "Brainstorm", Owner: 0, EnteredUnder: 0})},
		{name: "sorcery_face_up", start: startAt(model.StepPrecombatMain, engine.Permanent{Card: "Shatterskull Smashing", Owner: 0, EnteredUnder: 0})},
		{name: "no_back_face", start: startAt(model.StepPrecombatMain, with(func(p *engine.Permanent) { p.BackFaceUp = true }))},
		{name: "negative_damage", start: startAt(model.StepPrecombatMain, with(func(p *engine.Permanent) { p.Damage = -1 }))},
		{name: "damage_at_the_untap_step", start: startAt(model.StepUntap, with(func(p *engine.Permanent) { p.Damage = 1 }))},
		{name: "damage_at_the_upkeep", start: startAt(model.StepUpkeep, with(func(p *engine.Permanent) { p.Damage = 1 }))},
		{name: "sick_at_the_untap_step", start: startAt(model.StepUntap, with(func(p *engine.Permanent) { p.SummoningSick = true }))},
		{name: "sick_at_the_upkeep", start: startAt(model.StepUpkeep, with(func(p *engine.Permanent) { p.SummoningSick = true }))},
		{name: "not_sick_before_its_controllers_first_turn", start: func() engine.Start {
			s := startAt(model.StepPrecombatMain, with(func(p *engine.Permanent) { p.Owner, p.EnteredUnder = 1, 1 }))
			s.Turn = 1
			return s
		}()},
		{name: "not_sick_given_to_a_player_before_their_first_turn", start: func() engine.Start {
			s := startAt(model.StepPrecombatMain, bears, engine.Permanent{Card: "Control Magic", Owner: 1, EnteredUnder: 1, SummoningSick: true, AttachedTo: 1})
			s.Turn = 1
			return s
		}()},
		{name: "sick_given_to_the_active_player_at_the_upkeep", start: startAt(model.StepUpkeep,
			engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1, SummoningSick: true},
			engine.Permanent{Card: "Control Magic", Owner: 0, EnteredUnder: 0, AttachedTo: 1},
		)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if _, err := engine.NewGameAt(engine.Config{Format: model.FormatNoCommander, Catalog: mustCatalog(t)}, tc.start); err == nil {
				t.Errorf("NewGameAt(%+v) error = nil, want a refusal", tc.start)
			}
		})
	}
}
