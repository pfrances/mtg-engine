package engine_test

// "For as long as" a condition holds, of a duration that doesn't hold as its effect would begin (611.2b). No card restores its own condition later in its resolution,
// so these create the effect from the chooser asked which cards to discard while a real Careful Study resolves.

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule611_2b_ADurationThatStartsAsItsResolutionGoesOnBegins checks 611.2b: an effect whose condition doesn't hold as it is created,
// and does once the resolution has gone on, begins.
func TestRule611_2b_ADurationThatStartsAsItsResolutionGoesOnBegins(t *testing.T) {
	t.Parallel()

	g, bears, controlledAtCreation := mustResolveCarefulStudyStealing(t, 1, nil)

	if controlledAtCreation {
		t.Error("player 0 controls Grizzly Bears as the effect is created, want not: its duration hasn't started (611.2b)")
	}
	if !controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, want Grizzly Bears, the graveyard holding cards since the discard", permanentNames(g, 0))
	}
}

// TestRule611_2b_ADurationThatStartsAsTheSpellIsPutIntoTheGraveyardBegins checks 611.2b and 608.2n: the spell going to the graveyard is the final part of its resolution,
// so a condition that holds only then, and not after the discard before it, still has the effect begin.
func TestRule611_2b_ADurationThatStartsAsTheSpellIsPutIntoTheGraveyardBegins(t *testing.T) {
	t.Parallel()

	g, bears, _ := mustResolveCarefulStudyStealing(t, 3, nil) // the two discarded, then Careful Study

	if !controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, want Grizzly Bears, the graveyard holding three cards once Careful Study is in it", permanentNames(g, 0))
	}
}

// TestRule611_2b_ADurationThatDoesntStartDuringItsResolutionNeverDoes checks 611.2b: the effect does nothing if its condition holds only after the resolution.
func TestRule611_2b_ADurationThatDoesntStartDuringItsResolutionNeverDoes(t *testing.T) {
	t.Parallel()

	g, bears, _ := mustResolveCarefulStudyStealing(t, 4, nil) // the two discarded and Careful Study make three

	putInGraveyard(g)

	if controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, want no Grizzly Bears", permanentNames(g, 0))
	}
}

// TestRule613_7b_AnEffectThatBeginsLateKeepsTheTimestampOfItsCreation checks 613.7b: an effect whose duration starts after it was created is still before
// an effect created in between, which applies over it.
func TestRule613_7b_AnEffectThatBeginsLateKeepsTheTimestampOfItsCreation(t *testing.T) {
	t.Parallel()

	g, bears, _ := mustResolveCarefulStudyStealing(t, 1, func(g *engine.Game, bears model.ObjectID) {
		keep := model.Continuous{Objects: model.TheseObjects{bears}, Mods: []model.Mod{model.GainControl{}}}
		engine.Create(g, g.Stack()[0], 1, model.UntilEndOfGame, keep)
	})

	if !controls(g, 1, bears) {
		t.Errorf("Permanents(1) = %q, want Grizzly Bears, the effect giving them to player 1 being the later one", permanentNames(g, 1))
	}
}

// TestRule613_7b_AnEffectThatBeginsLateAppliesBeforeALaterOneToACardOffTheBattlefield checks the same of a card in a graveyard, which is no permanent (613.1, 613.4b).
func TestRule613_7b_AnEffectThatBeginsLateAppliesBeforeALaterOneToACardOffTheBattlefield(t *testing.T) {
	t.Parallel()

	var card model.ObjectID
	g, _, _ := mustResolveCarefulStudyStealing(t, 1, func(g *engine.Game, _ model.ObjectID) {
		engine.PutInGraveyard(g, 1, "Grizzly Bears")
		card = g.Graveyard(1)[0]
		creatures := model.Matching{Zones: model.NewZoneSet(model.ZoneGraveyard), Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}
		sized := func(size int) model.Continuous {
			return model.Continuous{Objects: creatures, Mods: []model.Mod{model.SetPT{PT: model.Fixed(model.PT{Power: size, Toughness: size})}}}
		}
		held, _ := stealWhile(1, card)
		engine.Create(g, g.Stack()[0], 0, held, sized(1))
		engine.Create(g, g.Stack()[0], 0, model.UntilEndOfGame, sized(5))
	})

	if o, _ := g.Object(card); o.Power != 5 {
		t.Errorf("Object(%d).Power = %d, want 5, that of the later effect", card, o.Power)
	}
}

// TestRule611_2b_ADurationThatDoesntStartOutsideAResolutionNeverDoes checks 611.2b: with no resolution to start in, the effect does nothing.
func TestRule611_2b_ADurationThatDoesntStartOutsideAResolutionNeverDoes(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, discardStart("Careful Study", nil, nil, nil, nil))
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	until, steal := stealWhile(1, bears)

	engine.Create(g, bears, 0, until, steal)
	putInGraveyard(g)

	if controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, want no Grizzly Bears", permanentNames(g, 0))
	}
}

// TestRule702_26f_ADurationThatTracksAPermanentEndsAsItPhasesOut checks 702.26f, 611.2b: "for as long as" a permanent is so ends as that permanent phases out,
// which the duration can no longer see.
func TestRule702_26f_ADurationThatTracksAPermanentEndsAsItPhasesOut(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	seen := model.ForAsLongAs(func(v model.View) bool { return v.Object(giant).Power > 0 })
	engine.Create(g, giant, 0, seen, model.Continuous{Objects: model.TheseObjects{bears}, Mods: []model.Mod{model.GainControl{}}})

	mustPhaseOut(t, g, giant)

	if !controls(g, 1, bears) {
		t.Errorf("Permanents(1) = %q, want Grizzly Bears back, the duration having lost Hill Giant", permanentNames(g, 1))
	}
}

// TestRule702_26d_ASpellStillReadsThePermanentItPhasedOut checks 608.2h, 702.26d: phasing out moves a permanent to no other zone, so a spell that isn't
// tracking it for a duration still reads it afterwards.
func TestRule702_26d_ASpellStillReadsThePermanentItPhasedOut(t *testing.T) {
	t.Parallel()

	giant := model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})
	fade := instant("Fade", model.On(giant, func(ctx model.Ctx, targets []model.ObjectID) {
		ctx.PhaseOut(targets...)
		ctx.LoseLife(ctx.Object(targets[0]).Power, ctx.Object(targets[0]).Controller)
	}))
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, fade)}, startAt(model.StepPrecombatMain))
	id := engine.PutOntoBattlefield(g, 1, "Hill Giant")

	mustCastWith(t, g, 0, "Fade", engine.CastChoices{Targets: oneEach(model.TargetObject(id))})
	resolveStack(t, g)

	if got := g.Life(1); got != 17 {
		t.Errorf("Life(1) = %d, want 17, its controller having lost life equal to Hill Giant's power", got)
	}
}

// stealWhile returns a duration "for as long as" player 0's graveyard holds at least that many cards, and the control effect it lasts.
func stealWhile(cards int, target model.ObjectID) (model.Duration, model.Continuous) {
	held := func(v model.View) bool { return len(v.Graveyard(0, model.ObjectFilter{})) >= cards }
	return model.ForAsLongAs(held), model.Continuous{Objects: model.TheseObjects{target}, Mods: []model.Mod{model.GainControl{}}}
}

// mustResolveCarefulStudyStealing resolves player 0's Careful Study, creating the effect of [stealWhile] about player 1's Grizzly Bears as player 0 is asked what to discard,
// and calling then, if there is one. It returns the game, the Bears, and whether player 0 controlled them as the effect was created.
func mustResolveCarefulStudyStealing(t *testing.T, cards int, then func(*engine.Game, model.ObjectID)) (*engine.Game, model.ObjectID, bool) {
	t.Helper()

	var bears model.ObjectID
	var controlledAtCreation bool
	discard := pickNamed("Forest", "Island")
	create := func(v engine.PlayerView, c choices.Choice) []int {
		g := engine.Referee(v)
		until, steal := stealWhile(cards, bears)
		engine.Create(g, g.Stack()[0], 0, until, steal)
		clear(steal.Objects.(model.TheseObjects)) // the effect keeps its objects, not the slice it was given
		controlledAtCreation = controls(g, 0, bears)
		if then != nil {
			then(g, bears)
		}
		return discard(v, c)
	}
	s := discardStart("Careful Study", []string{"Hill Giant"}, []string{"Forest", "Island"}, nil, nil)
	g := mustStartAt(t, engine.Config{Unreplayable: true, Chooser: discardRecorder{asked: new([]choices.Choice), pick: create}}, s)
	bears = engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastDiscardSpell(t, g, engine.CastChoices{})
	if len(g.Graveyard(0)) != 3 {
		t.Fatalf("Graveyard(0) = %q, want the two cards discarded and Careful Study", names(g, g.Graveyard(0)))
	}
	return g, bears, controlledAtCreation
}

// putInGraveyard puts a card into player 0's graveyard, and a token onto the battlefield, whose event has the game settle.
func putInGraveyard(g *engine.Game) {
	engine.Simultaneously(g, func() {
		engine.PutInGraveyard(g, 0, "Forest")
		engine.PutTokenCopyOntoBattlefield(g, 0, "Forest")
	})
}
