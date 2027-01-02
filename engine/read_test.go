package engine_test

// The reads a consumer of the engine needs (#248): what an object is, whether a cost has X, what a player can choose activating an ability or blocking,
// and the order of the zones.

import (
	"maps"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestObjectReadsTheCharacteristicsAsTheLayersMakeThemWithTheStatus checks Game.Object (#248): Grizzly Bears under Glorious Anthem with a +1/+1 counter, tapped,
// dealt 3 damage by Scorching Dragonfire, is a green 4/4 Bear creature of mana value 2, tapped, with the counter and the damage.
func TestObjectReadsTheCharacteristicsAsTheLayersMakeThemWithTheStatus(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, "Glorious Anthem")
	engine.PutCounters(g, bears, model.CounterKindPlusOnePlusOne, 1)
	engine.Tap(g, bears)
	card := mustObject(t, g, bears).Card
	mustCastWith(t, g, 0, "Scorching Dragonfire", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorColorless, model.ColorRed)
	resolveStack(t, g)

	got := mustObject(t, g, bears)

	var green model.Mana
	green[model.ColorGreen] = 1
	want := engine.Object{
		ID: bears, Kind: model.ObjectKindPermanent, Zone: model.ZoneBattlefield, Owner: 1, Controller: 1, Card: card,
		Name: "Grizzly Bears", ManaCost: model.ManaCost{Symbols: green, Generic: 1}, ManaValue: 2, Colors: model.NewColors(model.ColorGreen),
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Bear"), Power: 4, Toughness: 4,
		Tapped: true, Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1), Damage: 3, Source: bears,
	}
	if diff := cmp.Diff(want, got, objectValues()); diff != "" {
		t.Errorf("Object(Grizzly Bears) mismatch (-want +got):\n%s", diff)
	}
}

// objectValues has cmp compare the values of [engine.Object] that hide their elements, its counters and its subtypes, by what they hold, and the player it is
// attached to by its fields.
func objectValues() cmp.Options {
	return cmp.Options{
		cmp.AllowUnexported(model.Recipient{}),
		cmp.Transformer("counters", func(c model.Counters) map[model.CounterKind]int { return maps.Collect(c.All()) }),
		cmp.Transformer("subtypes", func(l model.List[string]) []string { return slices.Collect(l.All) }),
	}
}

// TestObjectReadsTheOwnerAndTheControllerOfAPermanentAnotherPlayerControls checks Game.Object (#248): player 1's Grizzly Bears, which player 0's Control Magic enchants,
// is owned by player 1 and controlled by player 0, and Control Magic is attached to it.
func TestObjectReadsTheOwnerAndTheControllerOfAPermanentAnotherPlayerControls(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	blue := model.ColorBlue
	mustCastWith(t, g, 0, "Control Magic", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, blue, blue, blue, blue)
	resolveStack(t, g)
	magic := permanentNamed(g, 0, "Control Magic")

	if o := mustObject(t, g, bears); o.Owner != 1 || o.Controller != 0 {
		t.Errorf("Object(Grizzly Bears) owner %d, controller %d, want owned by player 1 and controlled by player 0", o.Owner, o.Controller)
	}
	if o := mustObject(t, g, magic); o.AttachedTo != bears || o.Controller != 0 {
		t.Errorf("Object(Control Magic) attached to %d, controller %d, want attached to Grizzly Bears (%d) under player 0's control", o.AttachedTo, o.Controller, bears)
	}
}

// TestObjectReadsAPhasedOutPermanentOnTheBattlefield checks Game.Object (#248): Grizzly Bears that Brokers Confluence phased out is still a permanent on the battlefield,
// phased out, which no card sees (702.26b) and a consumer, as the referee, does (110.5). It is treated as though it doesn't exist, so player 1's Glorious Anthem
// doesn't apply to it: it is 2/2 (702.26b).
func TestObjectReadsAPhasedOutPermanentOnTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, "Glorious Anthem")
	mustPhaseOut(t, g, bears)

	if o := mustObject(t, g, bears); !o.PhasedOut || o.Zone != model.ZoneBattlefield || o.Kind != model.ObjectKindPermanent || o.Power != 2 || o.Toughness != 2 {
		t.Errorf("Object(Grizzly Bears) phased out %t, zone %v, kind %v, %d/%d, want the 2/2 phased-out permanent on the battlefield", o.PhasedOut, o.Zone, o.Kind, o.Power, o.Toughness)
	}
}

// TestObjectReadsAPhasedOutPermanentUnderTheControlItPhasedOutUnder checks Game.Object (#248): player 1's Grizzly Bears, which player 0's Control Magic enchants,
// phases out with Control Magic, and is still player 0's: phasing changes no control (702.26d), and it phases in under player 0's control.
func TestObjectReadsAPhasedOutPermanentUnderTheControlItPhasedOutUnder(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	blue := model.ColorBlue
	mustCastWith(t, g, 0, "Control Magic", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, blue, blue, blue, blue)
	resolveStack(t, g)
	mustPhaseOut(t, g, bears)

	if o := mustObject(t, g, bears); o.Controller != 0 || o.Owner != 1 {
		t.Errorf("Object(the phased-out Grizzly Bears) controller %d, owner %d, want controlled by player 0 and owned by player 1", o.Controller, o.Owner)
	}
}

// TestObjectReadsAPhasedOutPermanentUnderItsOwnerOnceTheEffectThatGaveItEnds checks Game.Object (#248): player 2's Grizzly Bears, which player 0 takes
// with Act of Treason and phases out, is still player 0's while the effect lasts; once it ends with the turn, while the Bears are phased out (702.26f), they are
// their owner's, under whose control they phase in (702.26d).
func TestObjectReadsAPhasedOutPermanentUnderItsOwnerOnceTheEffectThatGaveItEnds(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	mustCastWith(t, g, 0, "Act of Treason", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorColorless, model.ColorColorless, model.ColorRed)
	resolveStack(t, g)
	mustPhaseOut(t, g, bears)
	if o := mustObject(t, g, bears); o.Controller != 0 {
		t.Fatalf("Object(the phased-out Grizzly Bears) controller %d during player 0's turn, want 0, whom Act of Treason gives them to", o.Controller)
	}

	mustPassUntil(t, g, 1, model.StepUpkeep)

	if o := mustObject(t, g, bears); !o.PhasedOut || o.Controller != 2 {
		t.Errorf("Object(Grizzly Bears) on player 1's turn: phased out %t, controller %d, want them phased out and controlled by their owner, player 2", o.PhasedOut, o.Controller)
	}
}

// TestObjectReadsAPhasedOutPermanentUnderTheControlEffectThatStillApplies checks Game.Object (#248): player 0's Control Magic takes player 2's Grizzly Bears, then
// player 1's Act of Treason takes them, and player 1 phases them out with Brokers Confluence. Once Act of Treason ends, while they are phased out (702.26f), Control Magic
// still gives them to player 0 (613.1b), under whose control they phase in (702.26d).
func TestObjectReadsAPhasedOutPermanentUnderTheControlEffectThatStillApplies(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	blue := model.ColorBlue
	mustCastWith(t, g, 0, "Control Magic", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorColorless, model.ColorColorless, blue, blue)
	resolveStack(t, g)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustCastWith(t, g, 1, "Act of Treason", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorColorless, model.ColorColorless, model.ColorRed)
	resolveStack(t, g)
	mustCastWith(t, g, 1, "Brokers Confluence", engine.CastChoices{Modes: []int{0, 0, brokersPhasesOut}, Targets: oneEach(model.TargetObject(bears))},
		model.ColorColorless, model.ColorColorless, model.ColorGreen, model.ColorWhite, blue)
	resolveStack(t, g)
	if o := mustObject(t, g, bears); !o.PhasedOut || o.Controller != 1 {
		t.Fatalf("Object(Grizzly Bears) under Act of Treason: phased out %t, controller %d, want phased out under player 1", o.PhasedOut, o.Controller)
	}

	mustPassUntil(t, g, 3, model.StepUpkeep)

	if o := mustObject(t, g, bears); o.Controller != 0 {
		t.Errorf("Object(the phased-out Grizzly Bears) controller %d once Act of Treason ended, want 0, whom Control Magic still gives them to", o.Controller)
	}
}

// TestObjectReadsAPhasedOutPermanentUnderTheLatestControlEffect checks Game.Object (#248): player 1's Act of Treason takes player 2's Grizzly Bears, then player 0's
// Control Magic enchants them, and they phase out with it. Of the two control effects still in force, Control Magic's is the later, which gives them to player 0 (613.7, 702.26d).
func TestObjectReadsAPhasedOutPermanentUnderTheLatestControlEffect(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustCastWith(t, g, 1, "Act of Treason", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorColorless, model.ColorColorless, model.ColorRed)
	resolveStack(t, g)
	controlMagic := engine.PutOntoBattlefield(g, 0, "Control Magic")
	mustAttach(t, g, controlMagic, bears)
	if !controls(g, 0, bears) {
		t.Fatalf("Permanents(0) = %q, want the Bears under Control Magic, later than Act of Treason", permanentNames(g, 0))
	}
	mustPassToPlayer(t, g, 0)

	mustPhaseOut(t, g, bears)

	if o := mustObject(t, g, bears); !o.PhasedOut || o.Controller != 0 {
		t.Errorf("Object(the phased-out Grizzly Bears): phased out %t, controller %d, want phased out under player 0, whose Control Magic is later than Act of Treason", o.PhasedOut, o.Controller)
	}
}

// TestObjectReadsAPhasedOutPermanentUnderAnAuraAnotherPlayerControls checks Game.Object (#248): player 1's Control Magic enchants player 2's Grizzly Bears; player 0's Aura Graft
// takes Control Magic and moves it onto player 2's Llanowar Elves, which phase out with it. Control Magic gives them to its controller, player 0, not to the player
// it entered under (613.1b, 702.26d).
func TestObjectReadsAPhasedOutPermanentUnderAnAuraAnotherPlayerControls(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	controlMagic := engine.PutOntoBattlefield(g, 1, "Control Magic")
	mustAttach(t, g, controlMagic, bears)
	elves := engine.PutOntoBattlefield(g, 2, "Llanowar Elves")
	castAuraGraft(t, g, 0, controlMagic)
	resolveStack(t, g)
	if !controls(g, 0, elves) || g.AttachedTo(controlMagic) != elves {
		t.Fatalf("Permanents(0) = %q, AttachedTo(Control Magic) = %d, want player 0 to control the Elves through Control Magic", permanentNames(g, 0), g.AttachedTo(controlMagic))
	}

	mustPhaseOut(t, g, elves)

	if o := mustObject(t, g, elves); !o.PhasedOut || o.Controller != 0 {
		t.Errorf("Object(the phased-out Llanowar Elves): phased out %t, controller %d, want phased out under player 0, who controls the Control Magic on them", o.PhasedOut, o.Controller)
	}
}

// mustPhaseOutUnderAnAuraAnotherPlayerControls sets up a four-player game where player 1's Control Magic enchants player 2's Grizzly Bears, and player 0's Aura Graft takes it and moves it
// onto player 3's Llanowar Elves. In turn 3, player 2's Act of Treason, later, takes the Elves, and player 2 phases them out with Brokers Confluence. Act of Treason ends
// in turn 3's cleanup step, so in turn 4 Control Magic gives the phased-out Elves to player 0.
func mustPhaseOutUnderAnAuraAnotherPlayerControls(t *testing.T) (g *engine.Game, elves model.ObjectID) {
	t.Helper()

	g = mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	controlMagic := engine.PutOntoBattlefield(g, 1, "Control Magic")
	mustAttach(t, g, controlMagic, bears)
	elves = engine.PutOntoBattlefield(g, 3, "Llanowar Elves")
	castAuraGraft(t, g, 0, controlMagic)
	resolveStack(t, g)
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	mustCastWith(t, g, 2, "Act of Treason", engine.CastChoices{Targets: oneEach(model.TargetObject(elves))}, model.ColorColorless, model.ColorColorless, model.ColorRed)
	resolveStack(t, g)
	mustCastWith(t, g, 2, "Brokers Confluence", engine.CastChoices{Modes: []int{0, 0, brokersPhasesOut}, Targets: oneEach(model.TargetObject(elves))},
		model.ColorColorless, model.ColorColorless, model.ColorGreen, model.ColorWhite, model.ColorBlue)
	resolveStack(t, g)
	mustPassUntil(t, g, 4, model.StepUpkeep)
	if o := mustObject(t, g, elves); !o.PhasedOut || o.Controller != 0 {
		t.Fatalf("Object(Llanowar Elves) once Act of Treason ended: phased out %t, controller %d, want phased out under player 0, whose Control Magic is on them", o.PhasedOut, o.Controller)
	}
	return g, elves
}

// TestObjectReadsAPhasedOutPermanentUnderAnAuraWhoseNewControllerLeaves checks Game.Object (#248): as player 0 leaves, Aura Graft's effect ends (800.4a) and Control Magic
// is player 1's again, so the phased-out Elves it is attached to are player 1's at once, before the game settles (613.1b, 702.26d).
func TestObjectReadsAPhasedOutPermanentUnderAnAuraWhoseNewControllerLeaves(t *testing.T) {
	t.Parallel()

	g, elves := mustPhaseOutUnderAnAuraAnotherPlayerControls(t)
	engine.SetLife(g, 0, 0)
	engine.PerformStateBasedActions(g)
	if !g.HasLost(0) {
		t.Fatalf("HasLost(0) at 0 life = false, want true")
	}

	if o := mustObject(t, g, elves); !o.PhasedOut || o.Controller != 1 {
		t.Errorf("Object(the phased-out Llanowar Elves) once player 0 left: phased out %t, controller %d, want phased out under player 1, whose Control Magic is theirs again", o.PhasedOut, o.Controller)
	}
}

// TestObjectReadsAPhasedOutPermanentThatLeftWithItsOwnerAsBeforeItsNewControllerLeft checks Game.Object (#248): players 0 and 3 lose in one check of the state-based actions.
// The phased-out Elves leave with player 3 (702.26k) and are last known as before either left, under player 0, whom Aura Graft gives Control Magic (704.8).
func TestObjectReadsAPhasedOutPermanentThatLeftWithItsOwnerAsBeforeItsNewControllerLeft(t *testing.T) {
	t.Parallel()

	g, elves := mustPhaseOutUnderAnAuraAnotherPlayerControls(t)
	engine.SetLife(g, 0, 0)
	engine.SetLife(g, 3, 0)
	engine.PerformStateBasedActions(g)
	if !g.HasLost(0) || !g.HasLost(3) {
		t.Fatalf("HasLost(0), HasLost(3) at 0 life = %t, %t, want both true", g.HasLost(0), g.HasLost(3))
	}

	if o := mustObject(t, g, elves); o.Controller != 0 {
		t.Errorf("Object(the phased-out Llanowar Elves that left with player 3) controller %d, want 0: player 0 controlled them through Control Magic before either player left", o.Controller)
	}
}

// TestObjectReadsAPhasedOutPermanentThatLeftWithItsOwnerUnderTheControlItHad checks Game.Object (#248): player 0's Control Magic takes player 1's Grizzly Bears,
// which phase out with it; player 1 leaves the game, and the Bears with them (702.26k, 800.4a), last under Control Magic's control, player 0's (608.2h). They keep it
// once player 0 leaves too, with Control Magic: what changes afterwards changes no object that has ceased to exist.
func TestObjectReadsAPhasedOutPermanentThatLeftWithItsOwnerUnderTheControlItHad(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	blue := model.ColorBlue
	mustCastWith(t, g, 0, "Control Magic", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorColorless, model.ColorColorless, blue, blue)
	resolveStack(t, g)
	mustPhaseOut(t, g, bears)
	engine.SetLife(g, 1, 0)
	engine.PerformStateBasedActions(g)
	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) at 0 life = false, want true")
	}

	if o := mustObject(t, g, bears); o.Controller != 0 {
		t.Errorf("Object(the Grizzly Bears that left the game phased out) controller %d, want 0, whose Control Magic they were last under", o.Controller)
	}
	engine.SetLife(g, 0, 0)
	engine.PerformStateBasedActions(g)
	if !g.HasLost(0) {
		t.Fatalf("HasLost(0) at 0 life = false, want true")
	}
	if o := mustObject(t, g, bears); o.Controller != 0 {
		t.Errorf("Object(the Grizzly Bears that left the game phased out) controller %d once Control Magic left too, want 0, the controller they last had", o.Controller)
	}
}

// TestObjectReadsAPhasedOutPermanentThatLeftUnderTheControlItHadOnceTheEffectEnds checks Game.Object (#248, 608.2h): player 0's Control Magic takes player 2's Grizzly Bears,
// then player 1's Act of Treason, later, takes them, and player 1 phases them out. Player 2 leaves the game with them, under player 1. Act of Treason ends afterwards,
// and Control Magic is still attached to them, phased out; they are still last known under player 1.
func TestObjectReadsAPhasedOutPermanentThatLeftUnderTheControlItHadOnceTheEffectEnds(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	blue := model.ColorBlue
	mustCastWith(t, g, 0, "Control Magic", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorColorless, model.ColorColorless, blue, blue)
	resolveStack(t, g)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustCastWith(t, g, 1, "Act of Treason", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorColorless, model.ColorColorless, model.ColorRed)
	resolveStack(t, g)
	mustCastWith(t, g, 1, "Brokers Confluence", engine.CastChoices{Modes: []int{0, 0, brokersPhasesOut}, Targets: oneEach(model.TargetObject(bears))},
		model.ColorColorless, model.ColorColorless, model.ColorGreen, model.ColorWhite, blue)
	resolveStack(t, g)
	engine.SetLife(g, 2, 0)
	engine.PerformStateBasedActions(g)
	if !g.HasLost(2) {
		t.Fatalf("HasLost(2) at 0 life = false, want true")
	}
	if o := mustObject(t, g, bears); o.Controller != 1 {
		t.Fatalf("Object(the phased-out Grizzly Bears that left with player 2) controller %d, want 1, whose Act of Treason they were last under", o.Controller)
	}

	mustPassUntil(t, g, 3, model.StepUpkeep)

	if o := mustObject(t, g, bears); o.Controller != 1 {
		t.Errorf("Object(the Grizzly Bears that left the game phased out) controller %d once Act of Treason ended, want 1, the controller they last had", o.Controller)
	}
}

// TestObjectReadsAnObjectThatHasCeasedToExistAsItLastExisted checks Game.Object (#248): Grizzly Bears under Glorious Anthem, destroyed by Heartless Act,
// reads as the 3/3 permanent it last was (608.2h), and an ID no object has had reads as none.
func TestObjectReadsAnObjectThatHasCeasedToExistAsItLastExisted(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, "Glorious Anthem")
	mustCastWith(t, g, 0, "Heartless Act", engine.CastChoices{Modes: []int{0}, Targets: oneEach(model.TargetObject(bears))}, model.ColorBlack, model.ColorBlack)
	resolveStack(t, g)

	if o := mustObject(t, g, bears); o.Zone != model.ZoneBattlefield || o.Power != 3 || o.Toughness != 3 {
		t.Errorf("Object(destroyed Grizzly Bears) zone %v, %d/%d, want the 3/3 it last was on the battlefield", o.Zone, o.Power, o.Toughness)
	}
	if o, ok := g.Object(model.ObjectID(1 << 20)); ok || o.ID != 0 {
		t.Errorf("Object(an ID no object has had) = %+v, %t, want the zero Object, false", o, ok)
	}
}

// TestObjectReadsTheModesAndTargetsOfASpellOnTheStack checks Game.Object (#265): Brokers Confluence cast to proliferate twice and to phase Grizzly Bears out is its own source,
// with its modes in the order printed (700.2) and its target (115.1).
func TestObjectReadsTheModesAndTargetsOfASpellOnTheStack(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	spell := mustCastWith(t, g, 0, "Brokers Confluence", engine.CastChoices{Modes: []int{0, 0, brokersPhasesOut}, Targets: oneEach(model.TargetObject(bears))},
		model.ColorColorless, model.ColorColorless, model.ColorGreen, model.ColorWhite, model.ColorBlue)

	got := mustObject(t, g, spell)
	if got.Source != spell || !slices.Equal(got.Modes, []int{0, 0, brokersPhasesOut}) || !slices.Equal(got.Targets, []model.Target{model.TargetObject(bears)}) || got.Causes != nil {
		t.Errorf("Object(Brokers Confluence) source %d, modes %v, targets %v, causes %v, want itself, modes [0 0 %d], Grizzly Bears, none",
			got.Source, got.Modes, got.Targets, got.Causes, brokersPhasesOut)
	}
}

// TestObjectReadsTheSourceTargetsAndCausesOfAbilitiesOnTheStack checks Game.Object (#265): Drana's ability on the stack has her as its source (113.7) and Birds of Paradise
// as its target; the triggered ability of Zulaport Cutthroat, which the death of the Birds causes (603.2), has the Cutthroat as its source and that death as its cause.
func TestObjectReadsTheSourceTargetsAndCausesOfAbilitiesOnTheStack(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	drana := engine.PutOntoBattlefield(g, 0, "Drana, Kalastria Bloodchief")
	cutthroat := engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	birds := engine.PutOntoBattlefield(g, 0, "Birds of Paradise")
	for _, c := range []model.Color{model.ColorColorless, model.ColorBlack, model.ColorBlack} {
		engine.AddMana(g, 0, c)
	}
	if err := g.ActivateAbility(0, drana, dranasAbility, engine.CastChoices{X: 1, Targets: oneEach(model.TargetObject(birds))}); err != nil {
		t.Fatalf("ActivateAbility(0, Drana, X 1 at Birds of Paradise) returned unexpected error: %v", err)
	}

	activated := mustObject(t, g, lastIn(g.Stack()))
	if activated.Source != drana || !slices.Equal(activated.Targets, []model.Target{model.TargetObject(birds)}) || activated.Modes != nil || activated.Causes != nil {
		t.Errorf("Object(Drana's ability) source %d, targets %v, modes %v, causes %v, want Drana (%d), the Birds, none", activated.Source, activated.Targets, activated.Modes, activated.Causes, drana)
	}

	passAll(g) // the ability resolves, the Birds die, and the Cutthroat's ability is put on the stack

	triggered := mustObject(t, g, lastIn(g.Stack()))
	if triggered.Source != cutthroat || triggered.Targets != nil || len(triggered.Causes) != 1 {
		t.Fatalf("Object(Zulaport Cutthroat's ability) source %d, targets %v, causes %v, want the Cutthroat (%d), none, one", triggered.Source, triggered.Targets, triggered.Causes, cutthroat)
	}
	if died, ok := triggered.Causes[0].(model.LeftZone); !ok || died.Object != birds {
		t.Errorf("Object(Zulaport Cutthroat's ability).Causes[0] = %+v, want the Birds leaving the battlefield", triggered.Causes[0])
	}
}

// TestObjectReadsAResolvedAbilityAsOneThatHasCeasedToExist checks Game.Object (#265): Drana's ability, once resolved, no longer exists. It reads as it last was,
// on the stack with her as its source (608.2h), and with no target, as nothing on the stack has its targets now.
func TestObjectReadsAResolvedAbilityAsOneThatHasCeasedToExist(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	drana := engine.PutOntoBattlefield(g, 0, "Drana, Kalastria Bloodchief")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	for _, c := range []model.Color{model.ColorColorless, model.ColorBlack, model.ColorBlack} {
		engine.AddMana(g, 0, c)
	}
	if err := g.ActivateAbility(0, drana, dranasAbility, engine.CastChoices{X: 1, Targets: oneEach(model.TargetObject(bears))}); err != nil {
		t.Fatalf("ActivateAbility(0, Drana, X 1 at Grizzly Bears) returned unexpected error: %v", err)
	}
	ability := lastIn(g.Stack())
	if mustObject(t, g, ability).CeasedToExist {
		t.Error("Object(Drana's ability on the stack).CeasedToExist = true, want false")
	}

	resolveStack(t, g)

	if o := mustObject(t, g, ability); !o.CeasedToExist || o.Zone != model.ZoneStack || o.Source != drana || o.Targets != nil {
		t.Errorf("Object(Drana's resolved ability) ceased to exist %t, zone %v, source %d, targets %v, want ceased to exist, on the stack, Drana, none",
			o.CeasedToExist, o.Zone, o.Source, o.Targets)
	}
}

// TestRule400_7_APermanentThatLeftTheBattlefieldReadsAsOneThatHasCeasedToExist checks 400.7 and 608.2h: Birds of Paradise tapped for mana, then dead of the damage dealt them,
// read under their old ID as they last were, tapped on the battlefield, and as no longer existing.
func TestRule400_7_APermanentThatLeftTheBattlefieldReadsAsOneThatHasCeasedToExist(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	birds := engine.PutOntoBattlefield(g, 0, "Birds of Paradise")
	if err := g.TapForMana(0, birds, engine.ManaChoice{Color: model.ColorGreen}); err != nil {
		t.Fatalf("TapForMana(0, Birds of Paradise, green) returned unexpected error: %v", err)
	}
	if mustObject(t, g, birds).CeasedToExist {
		t.Error("Object(Birds of Paradise).CeasedToExist = true, want false")
	}

	engine.MarkDamage(g, birds, 1)
	engine.PerformStateBasedActions(g)

	if o := mustObject(t, g, birds); !o.CeasedToExist || o.Zone != model.ZoneBattlefield || !o.Tapped {
		t.Errorf("Object(the dead Birds of Paradise) ceased to exist %t, zone %v, tapped %t, want ceased to exist, last tapped on the battlefield", o.CeasedToExist, o.Zone, o.Tapped)
	}
}

// TestRule702_26k_APhasedOutPermanentThatLeftTheGameReadsAsOneThatHasCeasedToExist checks 702.26k: player 1's phased-out Grizzly Bears read as phased out both before
// and after player 1 leaves the game, and only afterwards as no longer existing (800.4a).
func TestRule702_26k_APhasedOutPermanentThatLeftTheGameReadsAsOneThatHasCeasedToExist(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustPhaseOut(t, g, bears)
	if o := mustObject(t, g, bears); o.CeasedToExist || !o.PhasedOut {
		t.Errorf("Object(the phased-out Grizzly Bears) ceased to exist %t, phased out %t, want existing and phased out", o.CeasedToExist, o.PhasedOut)
	}

	if err := g.Concede(1); err != nil {
		t.Fatalf("Concede(1) returned unexpected error: %v", err)
	}

	if o := mustObject(t, g, bears); !o.CeasedToExist || !o.PhasedOut {
		t.Errorf("Object(the Grizzly Bears that left the game) ceased to exist %t, phased out %t, want ceased to exist, last phased out", o.CeasedToExist, o.PhasedOut)
	}
}

// TestObjectReadsATransformedPermanent checks Game.Object (#248): Lunarch Veteran cast with disturb resolves as Luminous Phantom, its back face up (712.6b),
// white from its color indicator (204.2) and of the mana value of its front face, 1 (202.3b).
func TestObjectReadsATransformedPermanent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustDisturbVeteran(t, g)
	mustResolveStack(t, g)

	if o := mustObject(t, g, lastIn(g.Permanents(0))); !o.Transformed || o.Name != "Luminous Phantom" || o.ManaValue != 1 || o.Colors != model.NewColors(model.ColorWhite) {
		t.Errorf("Object(the disturbed Lunarch Veteran) transformed %t, %q, mana value %d, colors %v, want Luminous Phantom transformed, white, of mana value 1",
			o.Transformed, o.Name, o.ManaValue, o.Colors)
	}
}

// TestObjectReadsACommanderInEveryZone checks Game.Object (#248): Atraxa, player 0's commander, is a commander in the command zone (903.3, 903.6),
// and so is the spell it becomes as player 0 casts it (903.3d); Grizzly Bears isn't.
func TestObjectReadsACommanderInEveryZone(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	atraxaID := g.CommandZone(0)[0]
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	if o := mustObject(t, g, atraxaID); !o.Commander || o.Zone != model.ZoneCommand {
		t.Errorf("Object(Atraxa) commander %t, zone %v, want a commander in the command zone", o.Commander, o.Zone)
	}
	for _, c := range atraxaCost() {
		engine.AddMana(g, 0, c)
	}
	if err := g.CastSpell(0, atraxaID, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Atraxa) returned unexpected error: %v", err)
	}
	if o := mustObject(t, g, lastIn(g.Stack())); !o.Commander || o.Kind != model.ObjectKindSpell {
		t.Errorf("Object(the Atraxa spell) commander %t, kind %v, want a commander spell", o.Commander, o.Kind)
	}
	if o := mustObject(t, g, bears); o.Commander {
		t.Errorf("Object(Grizzly Bears) commander = true, want false")
	}
}

// TestObjectReadsAToken checks Game.Object (#248): a token that is a copy of Grizzly Bears (707.2) is a token, and the card Grizzly Bears isn't;
// the token, being no card, has no color identity (108.2b, 903.4).
func TestObjectReadsAToken(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	token, card := engine.PutTokenCopyOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	if o := mustObject(t, g, token); !o.Token || o.Name != "Grizzly Bears" {
		t.Errorf("Object(the token) token %t, name %q, want a Grizzly Bears token", o.Token, o.Name)
	}
	if got := engine.ColorIdentityOfObject(g, token); got != 0 {
		t.Errorf("color identity of the token = %b, want none", got)
	}
	if o := mustObject(t, g, card); o.Token {
		t.Errorf("Object(the card) token = true, want false")
	}
}

// mustObject returns the object as [engine.Game.Object] reads it, and fails the test if the game has had no object of the ID.
func mustObject(t *testing.T, g *engine.Game, id model.ObjectID) engine.Object {
	t.Helper()

	o, ok := g.Object(id)
	if !ok {
		t.Fatalf("Object(%d) ok = false, want the object", id)
	}
	return o
}

// TestCostHasXReportsAnXInTheManaOrTheLife checks Cost.HasX (#248): the cost of Drana, Kalastria Bloodchief's ability, {X}{B}{B}, and the additional cost of Toxic Deluge,
// "pay X life", have X in them (107.3a); Grizzly Bears' cost doesn't.
func TestCostHasXReportsAnXInTheManaOrTheLife(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	drana := engine.PutOntoBattlefield(g, 0, "Drana, Kalastria Bloodchief")
	hand := engine.PutInHand(g, 0, "Toxic Deluge", "Grizzly Bears")

	tests := []struct {
		name string
		cost model.Cost
		want bool
	}{
		{name: "Drana's ability", cost: mustActionOn(t, g, engine.ActionKindActivate, drana).Cost, want: true},
		{name: "Toxic Deluge", cost: mustActionOn(t, g, engine.ActionKindCast, hand[0]).Cost, want: true},
		{name: "Grizzly Bears", cost: mustActionOn(t, g, engine.ActionKindCast, hand[1]).Cost, want: false},
	}
	for _, tc := range tests {
		if got := tc.cost.HasX(); got != tc.want {
			t.Errorf("the cost of %s: HasX() = %t, want %t", tc.name, got, tc.want)
		}
	}
}

// mustActionOn returns the first action of the kind player 0 can take on the object, and fails the test if there is none.
func mustActionOn(t *testing.T, g *engine.Game, kind engine.ActionKind, id model.ObjectID) engine.Action {
	t.Helper()

	for _, a := range g.Actions(0) {
		if a.Kind == kind && a.Object == id {
			return a
		}
	}
	t.Fatalf("Actions(0) has no action of kind %v on %s, want one", kind, g.Name(id))
	return engine.Action{}
}

// TestActivationOptionsListTheTargetsAndWhatTheCostSacrifices checks Game.ActivationOptions (#248): Kellogg, Dangerous Mind's "Sacrifice five Treasures:
// Gain control of target creature" offers the creatures as targets and the Treasures player 0 controls to sacrifice (602.2b, 601.2c, 701.21a), not Kellogg nor another player's.
func TestActivationOptionsListTheTargetsAndWhatTheCostSacrifices(t *testing.T) {
	t.Parallel()

	g, kellogg, tokens, bears := newKelloggGame(t, 2)
	engine.PutTokenOntoBattlefield(g, 1, model.TreasureToken())

	o := g.ActivationOptions(0, kellogg, engine.AbilityAt(g, kellogg, kelloggGainsControl), engine.CastChoices{})

	want := []model.Target{model.TargetObject(kellogg), model.TargetObject(bears)}
	if len(o.Modes) != 1 || len(o.Modes[0].Targets) != 1 || !slices.Equal(o.Modes[0].Targets[0].Candidates, want) {
		t.Fatalf("ActivationOptions(0, Kellogg, %d) modes = %+v, want one mode targeting Kellogg or Grizzly Bears", kelloggGainsControl, o.Modes)
	}
	if !slices.Equal(o.Paid, tokens) {
		t.Errorf("ActivationOptions(0, Kellogg, %d).Paid = %v, want player 0's Treasures %v", kelloggGainsControl, o.Paid, tokens)
	}
}

// TestActivationOptionsListThePermanentsTheCostTaps checks Game.ActivationOptions (#248): Lumen-Class Frigate's station, "Tap another untapped creature you control",
// offers player 0's untapped Grizzly Bears to tap (118.3), not their tapped Hill Giant nor player 1's Grizzly Bears.
func TestActivationOptionsListThePermanentsTheCostTaps(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	frigate := engine.PutOntoBattlefield(g, 0, lumenClassFrigate)
	bears, giant := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Hill Giant")
	engine.Tap(g, giant)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	if got, want := g.ActivationOptions(0, frigate, engine.AbilityAt(g, frigate, 0), engine.CastChoices{}).Paid, []model.ObjectID{bears}; !slices.Equal(got, want) {
		t.Errorf("ActivationOptions(0, Lumen-Class Frigate, station).Paid = %q, want player 0's untapped Grizzly Bears alone", names(g, got))
	}
}

// TestActivationOptionsAreNoneButForAnActivatedAbilityOfAPermanent checks Game.ActivationOptions (#248): Llanowar Elves' mana ability (605.3b), an index past
// a permanent's abilities, a card in a hand and an ID no object has had offer nothing, as [engine.Game.ActivateAbility] refuses them.
func TestActivationOptionsAreNoneButForAnActivatedAbilityOfAPermanent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	elves := engine.PutOntoBattlefield(g, 0, "Llanowar Elves")
	drana := engine.PutOntoBattlefield(g, 0, "Drana, Kalastria Bloodchief")
	inHand := engine.PutInHand(g, 0, "Drana, Kalastria Bloodchief")[0]

	tests := []struct {
		name    string
		id      model.ObjectID
		ability int
	}{
		{name: "Llanowar Elves' mana ability", id: elves, ability: 0},
		{name: "Drana's ability 1, past its abilities", id: drana, ability: 1},
		{name: "Drana in a hand", id: inHand, ability: 0},
		{name: "an ID no object has had", id: 1 << 20, ability: 0},
	}
	for _, tc := range tests {
		if o := g.ActivationOptions(0, tc.id, engine.AbilityAt(g, tc.id, tc.ability), engine.CastChoices{}); len(o.Modes) != 0 || len(o.Paid) != 0 {
			t.Errorf("ActivationOptions(%s) = %+v, want none", tc.name, o)
		}
	}
	if o := g.ActivationOptions(0, drana, engine.AbilityAt(g, drana, 0), engine.CastChoices{X: 2}); len(o.Modes) != 1 {
		t.Errorf("ActivationOptions(0, Drana, 0) = %+v, want its one mode", o)
	}
}

// TestBlockOptionsListTheBlocksThePlayerMayDeclare checks Game.BlockOptions (#248): player 0's Serra Angel and Grizzly Bears attack player 1, who controls Grizzly Bears,
// Giant Spider and a tapped Hill Giant, and player 0's Hill Giant attacks player 2. Player 1 may block the Angel with the Spider, which has reach, and the Bears with either
// untapped creature (509.1a-b), in the order of the attacks; the tapped Hill Giant blocks nothing (509.1a), the Bears no flier (702.9b), and none blocks the creature attacking
// player 2 (802.4a). Before the declaration, and for player 2 while player 1 declares, there is none.
func TestBlockOptionsListTheBlocksThePlayerMayDeclare(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	angel, attacker, other := engine.PutOntoBattlefield(g, 0, "Serra Angel"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Hill Giant")
	bears, spider, giant := engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), engine.PutOntoBattlefield(g, 1, "Giant Spider"), engine.PutOntoBattlefield(g, 1, "Hill Giant")
	engine.Tap(g, giant)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: angel, Defender: 1}, model.Attack{Attacker: attacker, Defender: 1}, model.Attack{Attacker: other, Defender: 2})

	if got := g.BlockOptions(1); len(got) != 0 {
		t.Errorf("BlockOptions(1) in the declare attackers step = %+v, want none: blockers are declared in the next step", got)
	}
	passAll(g)
	if p, ok := engine.DeclaringPlayer(g); !ok || p != 1 || g.Step() != model.StepDeclareBlockers {
		t.Fatalf("DeclaringPlayer() = %d, %t in step %v, want player 1 declaring blockers", p, ok, g.Step())
	}

	want := []model.Block{{Blocker: spider, Attacker: angel}, {Blocker: bears, Attacker: attacker}, {Blocker: spider, Attacker: attacker}}
	if got := g.BlockOptions(1); !slices.Equal(got, want) {
		t.Errorf("BlockOptions(1) = %+v, want %+v", got, want)
	}
	if got := g.BlockOptions(2); len(got) != 0 {
		t.Errorf("BlockOptions(2) while player 1 declares = %+v, want none", got)
	}
}

// TestRule509_1b_BlockOptionsListNoBlockOfACreatureTooFewCanBlock checks 509.1b and 702.111b: player 0's Grizzly Bears and their Boggart Brute, which has menace, attack player 1.
// With one Grizzly Bears, player 1 is listed the block on the Bears and none on the Brute, which no legal declaration could hold; with two, each may block the Brute too.
func TestRule509_1b_BlockOptionsListNoBlockOfACreatureTooFewCanBlock(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		blockers int
	}{{name: "one_creature", blockers: 1}, {name: "two_creatures", blockers: 2}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := newStockedGameFrom(t, engine.Config{Catalog: mustCatalog(t, boggartBrute())})
			passAll(g) // upkeep
			passAll(g) // draw
			brute, attacker := engine.PutOntoBattlefield(g, 0, "Boggart Brute"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			var blockers []model.ObjectID
			for range tc.blockers {
				blockers = append(blockers, engine.PutOntoBattlefield(g, 1, "Grizzly Bears"))
			}
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1}, model.Attack{Attacker: brute, Defender: 1})
			passAll(g)

			var want []model.Block
			for _, b := range blockers {
				want = append(want, model.Block{Blocker: b, Attacker: attacker})
			}
			if tc.blockers == 2 {
				want = append(want, model.Block{Blocker: blockers[0], Attacker: brute}, model.Block{Blocker: blockers[1], Attacker: brute})
			}
			if got := g.BlockOptions(1); !slices.Equal(got, want) {
				t.Errorf("BlockOptions(1) = %+v, want %+v", got, want)
			}
			if got, want := [2]int{g.MinimumBlockers(brute), g.MinimumBlockers(attacker)}, [2]int{2, 1}; got != want {
				t.Errorf("MinimumBlockers() of the Brute and the Bears = %v, want %v", got, want)
			}
			if got := g.MinimumBlockers(999999); got != 0 {
				t.Errorf("MinimumBlockers() of an ID no object has had = %d, want 0", got)
			}
		})
	}
}

// boggartBrute returns the card Boggart Brute, a 3/2 with menace.
func boggartBrute() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Boggart Brute",
		ManaCost:  model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorRed: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Goblin", "Warrior"),
		Power:     3,
		Toughness: 2,
		Keywords:  model.NewKeywordSet(model.KeywordMenace),
		Oracle:    "Menace (This creature can't be blocked except by two or more creatures.)",
	})
}

// The reads of the ordered zones list them from the bottom up, the last one on top (#248): each test below reads a zone and checks the order against the rule that uses it.

// TestLibraryListsTheTopCardLast checks Game.Library (#248): the card player 1 draws in their draw step (121.1) is the last of their library, and comes last in their hand;
// changing what the read returned changes nothing in the game.
func TestLibraryListsTheTopCardLast(t *testing.T) {
	t.Parallel()

	g := mustNewGameFrom(t, engine.Config{}, []engine.Deck{{Library: distinctCards()}, {Library: distinctCards()}})
	library := g.Library(1)

	mustPassUntil(t, g, 2, model.StepPrecombatMain)

	if got, want := g.Library(1), library[:len(library)-1]; !slices.Equal(got, want) {
		t.Errorf("Library(1) after the draw = %q, want %q: the one before without its last card", names(g, got), names(g, want))
	}
	if hand := g.Hand(1); len(hand) == 0 || g.Name(lastIn(hand)) != g.Name(lastIn(library)) { // a new object (400.7), the cards all different
		t.Errorf("Hand(1) after the draw = %q, want the last card of the library, %s, last", names(g, hand), g.Name(lastIn(library)))
	}
	g.Library(1)[0] = 0
	if got := g.Library(1)[0]; got != library[0] {
		t.Errorf("Library(1)[0] once a read of it changed = %d, want %d: each read is a copy", got, library[0])
	}
	if got := g.Library(model.PlayerID(9)); got != nil {
		t.Errorf("Library(9) = %v, want nil for an ID no player has", got)
	}
}

// TestGraveyardListsTheTopCardLast checks Game.Graveyard (#248): Heartless Act, cast by player 0 at their own Grizzly Bears, destroys it, then is put
// into the graveyard as it finishes resolving (608.2n), on top of the Bears (404.1): the Bears first, Heartless Act last.
func TestGraveyardListsTheTopCardLast(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustCastWith(t, g, 0, "Heartless Act", engine.CastChoices{Modes: []int{0}, Targets: oneEach(model.TargetObject(bears))}, model.ColorBlack, model.ColorBlack)
	resolveStack(t, g)

	if got, want := names(g, g.Graveyard(0)), []string{"Grizzly Bears", "Heartless Act"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

// TestStackListsTheTopObjectLast checks Game.Stack (#248): of Scorching Dragonfire and Heartless Act, cast in that order at player 1's Grizzly Bears, Heartless Act is
// put on top (405.2), last, and resolves first (608.1), leaving Scorching Dragonfire alone.
func TestStackListsTheTopObjectLast(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	dragonfire := mustCastWith(t, g, 0, "Scorching Dragonfire", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorColorless, model.ColorRed)
	act := mustCastWith(t, g, 0, "Heartless Act", engine.CastChoices{Modes: []int{0}, Targets: oneEach(model.TargetObject(bears))}, model.ColorBlack, model.ColorBlack)

	if got, want := g.Stack(), []model.ObjectID{dragonfire, act}; !slices.Equal(got, want) {
		t.Fatalf("Stack() = %q, want Scorching Dragonfire, then Heartless Act", names(g, got))
	}
	passAll(g)
	if got, want := g.Stack(), []model.ObjectID{dragonfire}; !slices.Equal(got, want) {
		t.Errorf("Stack() once a spell resolved = %q, want Scorching Dragonfire alone", names(g, got))
	}
}
