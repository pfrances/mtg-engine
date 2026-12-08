package engine_test

// Turn to Frog: "Until end of turn, target creature loses all abilities and becomes a blue Frog with base power and toughness 1/1." (611.2a, 613.1d, 613.1f, 613.4b, 613.6)

import (
	"reflect"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// castTurnToFrog has player 0 cast Turn to Frog on the creature and resolves it.
func castTurnToFrog(t *testing.T, g *engine.Game, target engine.ObjectID) {
	t.Helper()

	mustCastWith(t, g, 0, "Turn to Frog", engine.CastChoices{Targets: oneEach(engine.TargetObject(target))}, engine.ColorBlue, engine.ColorColorless)
	resolveStack(t, g)
}

// TestRule613_6_TurnToFrogOnAnOpponentsCreatureAppliesItsPartsInTheirLayers checks 613.6, 613.1d, 613.1f, 613.4b, 611.2a: player 0 casts Turn to Frog on player 1's Serra Angel,
// which is then a 1/1 creature Frog with no flying and no vigilance and no longer an Angel, until the turn ends, when it is a 4/4 Angel with its abilities again.
func TestRule613_6_TurnToFrogOnAnOpponentsCreatureAppliesItsPartsInTheirLayers(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	angel := engine.PutOntoBattlefield(g, 1, "Serra Angel")

	castTurnToFrog(t, g, angel)

	if power, toughness := g.Power(angel), g.Toughness(angel); power != 1 || toughness != 1 {
		t.Errorf("Serra Angel's power and toughness = %d/%d, want 1/1", power, toughness)
	}
	if engine.HasKeyword(g, angel, engine.KeywordFlying) || engine.HasKeyword(g, angel, engine.KeywordVigilance) {
		t.Errorf("Serra Angel has flying = %t, vigilance = %t, want neither: it lost all abilities", engine.HasKeyword(g, angel, engine.KeywordFlying), engine.HasKeyword(g, angel, engine.KeywordVigilance))
	}
	if !engine.HasSubtype(g, angel, "Frog") || engine.HasSubtype(g, angel, "Angel") || !engine.HasType(g, angel, engine.CardTypeCreature) {
		t.Errorf("Serra Angel is a Frog = %t, an Angel = %t, a creature = %t, want a Frog creature that is no longer an Angel", engine.HasSubtype(g, angel, "Frog"), engine.HasSubtype(g, angel, "Angel"), engine.HasType(g, angel, engine.CardTypeCreature))
	}

	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	if power, toughness := g.Power(angel), g.Toughness(angel); power != 4 || toughness != 4 || !engine.HasKeyword(g, angel, engine.KeywordFlying) || !engine.HasSubtype(g, angel, "Angel") {
		t.Errorf("Serra Angel after the turn is %d/%d with flying = %t, an Angel = %t, want a 4/4 flying Angel again", power, toughness, engine.HasKeyword(g, angel, engine.KeywordFlying), engine.HasSubtype(g, angel, "Angel"))
	}
}

// TestRule613_4c_AnAnthemStillAddsToAFrogsBasePowerAndToughness checks 613.4b, 613.4c: player 1's Glorious Anthem, which entered before Turn to Frog resolved,
// gives +1/+1 to the Frog that player 1's Serra Angel became, on top of its base 1/1: the base is set in layer 7b, before layer 7c whichever of them is older.
func TestRule613_4c_AnAnthemStillAddsToAFrogsBasePowerAndToughness(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	angel := engine.PutOntoBattlefield(g, 1, "Serra Angel")
	engine.PutOntoBattlefield(g, 1, "Glorious Anthem")

	castTurnToFrog(t, g, angel)

	wantPower(t, g, angel, 2, 2, "Serra Angel, a Frog under Glorious Anthem")
}

// TestRule613_7_AnEffectAfterTurnToFrogGivesAbilitiesThatStay checks 613.7, 613.1f: Turn to Frog's loss of abilities applies at its own timestamp, so flying
// that a later effect gives the Frog is kept, where the one the Serra Angel had is lost.
func TestRule613_7_AnEffectAfterTurnToFrogGivesAbilitiesThatStay(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	angel := engine.PutOntoBattlefield(g, 1, "Serra Angel")

	castTurnToFrog(t, g, angel)
	wantKeyword(t, g, angel, engine.KeywordVigilance, false, "Serra Angel, a Frog")
	engine.GiveUntilEndOfTurn(g, angel, model.NewKeywordSet(engine.KeywordFlying))

	wantKeyword(t, g, angel, engine.KeywordFlying, true, "Serra Angel, a Frog given flying later")
	wantKeyword(t, g, angel, engine.KeywordVigilance, false, "Serra Angel, a Frog given flying later")
}

// TestRule205_1a_TurnToFrogReplacesOnlyCreatureTypes checks 205.1a, 205.1b: "becomes a Frog" replaces the creature types of the creature it targets and nothing else of its type line.
// Player 1's Porcelain Legionnaire, an artifact creature, is still an artifact creature, and a Phyrexian Soldier no more; so is Lizard Blades, an Equipment, still one.
func TestRule205_1a_TurnToFrogReplacesOnlyCreatureTypes(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		card       string
		kept, gone []string
	}{
		{card: "Porcelain Legionnaire", gone: []string{"Phyrexian", "Soldier"}},
		{card: "Lizard Blades", kept: []string{"Equipment"}, gone: []string{"Lizard"}},
	} {
		t.Run(tc.card, func(t *testing.T) {
			t.Parallel()

			g := mustNewTestGameInMainPhase(t, lizardBlades())
			target := engine.PutOntoBattlefield(g, 1, tc.card)

			castTurnToFrog(t, g, target)

			if !engine.HasType(g, target, engine.CardTypeArtifact) || !engine.HasType(g, target, engine.CardTypeCreature) || !engine.HasSubtype(g, target, "Frog") {
				t.Errorf("%s is an artifact = %t, a creature = %t, a Frog = %t, want an artifact creature Frog", tc.card,
					engine.HasType(g, target, engine.CardTypeArtifact), engine.HasType(g, target, engine.CardTypeCreature), engine.HasSubtype(g, target, "Frog"))
			}
			for _, subtype := range tc.kept {
				if !engine.HasSubtype(g, target, subtype) {
					t.Errorf("%s is no longer a %s, want it kept: it isn't a creature type (205.3g)", tc.card, subtype)
				}
			}
			for _, subtype := range tc.gone {
				if engine.HasSubtype(g, target, subtype) {
					t.Errorf("%s is still a %s, want its creature types replaced", tc.card, subtype)
				}
			}
		})
	}
}

// TestCreateRefusesAValueThatReadsTheGame checks that a card whose resolution has a creature become something with a [model.Dynamic] value is a bug in the card, which Create panics at:
// the value is worked out at resolution and passed fixed (608.2h, 611.2d). The style guide forbids a panic but for a bug nothing could have prevented (#121, ADR 0001),
// and no card of the catalog resolves with a Dynamic value, so only a direct call reaches it.
func TestCreateRefusesAValueThatReadsTheGame(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	angel := engine.PutOntoBattlefield(g, 1, "Serra Angel")
	dynamic := model.SetPT{PT: model.Dynamic(func(model.View, model.Object) model.PT { return model.PT{Power: 1, Toughness: 1} })}

	defer func() {
		if recover() == nil {
			t.Error("Create with a Dynamic value didn't panic, want a panic")
		}
	}()
	engine.Create(g, angel, 1, model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{angel}, Mods: []model.Mod{dynamic}})
}

// TestCreateRefusesModificationsWithoutObjects checks that a resolution whose effect modifies characteristics but says no objects is a bug in the card, which Create panics at,
// for a nil scope means "every object" only for a rules modification (611.2c, #121): it is no card of the catalog, so only a direct call reaches it.
func TestCreateRefusesModificationsWithoutObjects(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	angel := engine.PutOntoBattlefield(g, 1, "Serra Angel")

	defer func() {
		if recover() == nil {
			t.Error("Create with modifications and no objects didn't panic, want a panic")
		}
	}()
	engine.Create(g, angel, 1, model.UntilEndOfTurn, model.Continuous{Mods: []model.Mod{model.ModifyPT{PT: model.PT{Power: 1, Toughness: 1}}}})
}

// TestRule613_1f_ThaliaTurnedToAFrogStopsTaxingNoncreatureSpells checks 613.1f, 604.2: no permanent has a static ability that applies in a layer, yet Turn to Frog's loss of
// all abilities takes away Thalia's "Noncreature spells cost {1} more to cast": a second Turn to Frog costs {1}{U}, not {2}{U}.
func TestRule613_1f_ThaliaTurnedToAFrogStopsTaxingNoncreatureSpells(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	thalia := engine.PutOntoBattlefield(g, 1, "Thalia, Guardian of Thraben")
	engine.PutInHand(g, 0, "Turn to Frog")
	if offers := castOffers(g, 0, "Turn to Frog"); len(offers) != 1 || !reflect.DeepEqual(offers[0].Cost, manaCost(2, U)) {
		t.Fatalf("offers to cast Turn to Frog with Thalia on the battlefield = %v, want one at {2}{U}", offers)
	}

	mustCastWith(t, g, 0, "Turn to Frog", engine.CastChoices{Targets: oneEach(engine.TargetObject(thalia))}, engine.ColorBlue, engine.ColorColorless, engine.ColorColorless)
	resolveStack(t, g)

	if offers := castOffers(g, 0, "Turn to Frog"); len(offers) != 1 || !reflect.DeepEqual(offers[0].Cost, manaCost(1, U)) {
		t.Errorf("offers to cast Turn to Frog with Thalia a Frog = %v, want one at {1}{U}: she lost all abilities", offers)
	}
}
