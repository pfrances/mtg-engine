package engine

import (
	"testing"

	"mtg-engine/internal/testcards"
	"mtg-engine/model"
)

// TestChecksCompareTheControllerFastPath checks that the checks compare the controller of a permanent read without the layers, while the summary says no effect changes control,
// with the controller layer 2 gives it (613.1b) (#248): Control Magic's face, told by hand that it changes no controller, as a catalog that missed it would,
// leaves player 1's Grizzly Bears enchanted by it read as player 1's where the layers give it to player 0, which a read of the controller is told of.
func TestChecksCompareTheControllerFastPath(t *testing.T) {
	t.Parallel()

	g, told := gameUnderAMissedControlMagic(t)
	bears := g.Permanents(1)[0]
	g.controller(bears)
	if !told.recomputed() {
		t.Errorf("reading the controller of the Bears under Control Magic, as no control effect is counted, told %v, want the controller read without the layers told, and nothing else", told.all())
	}
}

// TestChecksCompareTheSkippedControlChanges checks that the checks compare the skip of permanents.Permanents.NoteControlChanges, while the summary says no effect changes control,
// with the controllers layer 2 gives the permanents (613.1b, 302.6) (#248): the game of [TestChecksCompareTheControllerFastPath], as its batch closes, is told of it.
func TestChecksCompareTheSkippedControlChanges(t *testing.T) {
	t.Parallel()

	g, told := gameUnderAMissedControlMagic(t)
	g.permanents.NoteControlChanges(&g.world)
	if !told.recomputed() {
		t.Errorf("noting the control changes, as no control effect is counted, told %v, want the changes skipped told, and nothing else", told.all())
	}
}

// TestChecksCompareTheGrantedTriggersPreFilter checks that the checks compare the sources triggering's possibleSources finds with every permanent that has a triggered ability on the events
// (603.2, 613.1f) (#248): Infinity Formula's face, told by hand that it grants no triggered ability, leaves the Bears it equips out of the possible sources of an attack,
// though the layers give it "Whenever this creature attacks", which the search is told of.
func TestChecksCompareTheGrantedTriggersPreFilter(t *testing.T) {
	t.Parallel()

	var told reports
	g := mustFingerprintedGameChecked(t, Checks{RecomputeEvery: 1, Report: told.add})
	bears := g.Permanents(0)[0]
	formula := PutOntoBattlefield(g, 0, "Infinity Formula")
	g.world.Layers.FaceUp((*layersPort)(g), formula).GrantsTriggers = 0
	Attach(g, formula, bears)
	told.reset() // what the summary cached before the face was changed by hand told

	for p, ok := DeclaringPlayer(g); !ok || p != 0; p, ok = DeclaringPlayer(g) {
		g.PassPriority()
	}
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers() returned unexpected error: %v", err)
	}
	if !told.recomputed() {
		t.Errorf("an attack, as no granted triggered ability is counted, told %v, want the Bears left out of its possible sources told, and nothing else", told.all())
	}
}

// TestChecksCompareTheCardsFoundWithNothingToActivate checks that the checks compare a card found to have no ability to activate, without its characteristics computed
// (113.6), with those characteristics: Macetail Hystrodon's face in the hand, told by hand that it prints no activated ability, as a catalog that missed it would,
// is found to have none though it has cycling, which is told.
func TestChecksCompareTheCardsFoundWithNothingToActivate(t *testing.T) {
	t.Parallel()

	var told reports
	catalog, err := NewCatalog(testcards.All()...) // the test's own, whose face it changes
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	cfg := Config{Format: model.FormatNoCommander, Catalog: catalog, Checks: Checks{RecomputeEvery: 1, Report: told.add}}
	g, err := NewGameAt(cfg, Start{Turn: 1, Step: model.StepPrecombatMain, Players: []PlayerStart{{Life: 20, Hand: []string{"Macetail Hystrodon"}}, {Life: 20}}})
	if err != nil {
		t.Fatalf("NewGameAt(%+v) returned unexpected error: %v", cfg, err)
	}
	hystrodon := g.Hand(0)[0]
	g.world.Layers.FaceUp((*layersPort)(g), hystrodon).ActivatedIn = 0
	told.reset() // what the game told as it started

	if g.world.Layers.MayHaveActivation((*layersPort)(g), hystrodon) || !told.recomputed() {
		t.Errorf("asking whether the Hystrodon may have an ability to activate told %v, want it found to have none and its cycling told, and nothing else", told.all())
	}
}

// gameUnderAMissedControlMagic returns a game in which player 0's Control Magic enchants player 1's Grizzly Bears, its face told that it changes no controller,
// checked at each read, and what its checks tell from then on.
func gameUnderAMissedControlMagic(t *testing.T) (*Game, *reports) {
	t.Helper()

	told := &reports{}
	g := mustFingerprintedGameChecked(t, Checks{RecomputeEvery: 1, Report: told.add})
	magic := PutOntoBattlefield(g, 0, "Control Magic")
	g.world.Layers.FaceUp((*layersPort)(g), magic).Controls = false
	bears := PutOntoBattlefield(g, 1, "Grizzly Bears")
	Attach(g, magic, bears)
	told.reset() // what the summary cached before the face was changed by hand told
	return g, told
}

// TestChecksSampleNoReadMadeAsATableIsComputed checks that no check samples a read made while a table is computed (#248), whose long way would take the objects off the battlefield
// as that computation computes them: a summary left stale, told by hand that Soulless One changes a controller, is read without a word as the table with it reads the Severed
// Legion card of the graveyard, and told as it is next read outside one.
func TestChecksSampleNoReadMadeAsATableIsComputed(t *testing.T) {
	t.Parallel()

	zombie := model.ObjectFilter{Subtypes: model.ListOf("Zombie")}
	soullessOne := model.Permanent(model.CopiableValues{
		Name: "Soulless One", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Zombie", "Avatar"),
		Abilities: []model.Ability{model.PowerAndToughnessEqualTo(func(v model.View) int { return len(v.Graveyard(v.You(), zombie)) })},
		Oracle:    "Soulless One's power and toughness are each equal to the number of Zombies on the battlefield plus the number of Zombie cards in all graveyards.",
	})
	catalog, err := NewCatalog(append(testcards.All(), soullessOne)...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	var told reports
	cfg := Config{Format: model.FormatNoCommander, Catalog: catalog, Checks: Checks{RecomputeEvery: 1, Report: told.add}}
	g, err := NewGameAt(cfg, Start{
		Turn: 1, Step: model.StepPrecombatMain, Battlefield: []Permanent{{Card: "Soulless One"}},
		Players: []PlayerStart{{Life: 20, Graveyard: []string{"Severed Legion"}}, {Life: 20}},
	})
	if err != nil {
		t.Fatalf("NewGameAt(%+v) returned unexpected error: %v", cfg, err)
	}
	g.world.Layers.Summary((*layersPort)(g))
	g.world.Layers.FaceUp((*layersPort)(g), g.Permanents(0)[0]).Controls = true // without telling the cache
	told.reset()

	g.world.Layers.Table((*layersPort)(g), nil)
	if told.count(errRecomputed) != 0 {
		t.Errorf("computing the table with a stale summary told %v, want nothing: no read made meanwhile is checked", told.all())
	}
	g.world.Layers.Summary((*layersPort)(g))
	if !told.recomputed() {
		t.Errorf("reading the stale summary outside a table computation told %v, want it told as recomputed, and nothing else", told.all())
	}
}

// TestChecksCompareAGrantedReachNarrowedWrongly checks that the checks compare a card computed alone, as the reach of a granted static ability is narrowed to the zones it can affect
// (613.1f) (#248): the face of a permanent that grants the Grizzly Bears an ability reaching its controller's graveyard, told by hand that it reaches the battlefield alone,
// leaves a card there computed without it, which the read is told of.
func TestChecksCompareAGrantedReachNarrowedWrongly(t *testing.T) {
	t.Parallel()

	creatures := func(z model.Zone) model.Matching {
		return model.Matching{Zones: model.NewZoneSet(z), Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}
	}
	boost := model.Static{Effect: model.Continuous{Objects: creatures(model.ZoneGraveyard), Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1})}}}}
	granter := model.Permanent(model.CopiableValues{
		Name: "Probe", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Objects: creatures(model.ZoneBattlefield), Mods: []model.Mod{model.GrantAbility{Ability: boost}}}}},
		Oracle:    "Creatures have \"Creature cards in graveyards get +1/+0.\"",
	})
	catalog, err := NewCatalog(append(testcards.All(), granter)...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	var told reports
	cfg := Config{Format: model.FormatNoCommander, Catalog: catalog, Checks: Checks{RecomputeEvery: 1, Report: told.add}}
	g, err := NewGameAt(cfg, Start{
		Turn: 1, Step: model.StepPrecombatMain, Battlefield: []Permanent{{Card: "Grizzly Bears"}, {Card: "Probe"}},
		Players: []PlayerStart{{Life: 20, Graveyard: []string{"Severed Legion"}}, {Life: 20}},
	})
	if err != nil {
		t.Fatalf("NewGameAt(%+v) returned unexpected error: %v", cfg, err)
	}
	g.world.Layers.FaceUp((*layersPort)(g), g.Permanents(0)[1]).LayeredReach = model.NewZoneSet(model.ZoneBattlefield)
	g.world.Layers.Changed() // the summary is deduced again with the face as it is now
	told.reset()

	g.characteristics(g.Graveyard(0)[0])
	if !told.recomputed() {
		t.Errorf("reading the card of the graveyard, as the granted reach isn't counted, told %v, want the characteristics computed alone told, and nothing else", told.all())
	}
}
