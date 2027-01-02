package engine_test

// Transforming a permanent (701.27): a double-faced permanent turns over to its other face and stays the same object (712.15).

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const (
	docent         = "Docent of Perfection"
	finalIteration = "Final Iteration"
	avacyn         = "Archangel Avacyn"
	avacynPurifier = "Avacyn, the Purifier"
	magistrate     = "Drannith Magistrate" // a Human Wizard
)

// mustCastInstant has player 0 cast Steady Progress, an instant, which triggers Docent of Perfection.
func mustCastInstant(t *testing.T, g *engine.Game) {
	t.Helper()

	mustCastWithManaInPool(t, g, 0, "Opt", model.ColorBlue)
}

// docentWithTwoWizards puts Docent of Perfection onto the battlefield with two Wizards, so that the next Wizard it creates has it transform.
func docentWithTwoWizards(t *testing.T) (g *engine.Game, id model.ObjectID, wizards []model.ObjectID) {
	t.Helper()

	g = mustNewGameInMainPhase(t)
	id = engine.PutOntoBattlefield(g, 0, docent)
	for range 2 {
		wizards = append(wizards, engine.PutOntoBattlefield(g, 0, magistrate))
	}
	return g, id, wizards
}

// mustTransformDocent has Docent of Perfection transform as its own triggered ability resolves.
func mustTransformDocent(t *testing.T, g *engine.Game, id model.ObjectID) {
	t.Helper()

	mustCastInstant(t, g)
	mustResolveStack(t, g)
	if got := g.Name(id); got != finalIteration {
		t.Fatalf("Name after the third Wizard = %q, want %q", got, finalIteration)
	}
}

// TestRule701_27c_ATransformedPermanentIsTheSameObject checks 701.27a, 701.27c, 712.15: the permanent turns over to its back face and stays the one object,
// keeping its counters and its tapped status, and it turns back to its front face.
func TestRule701_27c_ATransformedPermanentIsTheSameObject(t *testing.T) {
	t.Parallel()

	g, id, _ := docentWithTwoWizards(t)
	engine.PutCounters(g, id, model.CounterKindPlusOnePlusOne, 1)
	engine.Tap(g, id)
	before := len(g.Permanents(0))
	mustTransformDocent(t, g, id)

	if got := g.Power(id); got != 7 { // 6, and the +1/+1 counter
		t.Errorf("Power = %d, want 7", got)
	}
	if got := g.Counters(id, model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Counters = %d, want 1: it isn't a new object (701.27c)", got)
	}
	if tapped, _ := g.IsTapped(id); !tapped {
		t.Error("IsTapped = false, want it still tapped")
	}
	if got, want := len(g.Permanents(0)), before+1; got != want { // the Wizard token
		t.Errorf("len(Permanents(0)) = %d, want %d", got, want)
	}

	if got := engine.TransformPermanent(g, id); len(got) != 1 {
		t.Fatalf("Transform = %v, want it transformed", got)
	}
	if got := g.Name(id); got != docent {
		t.Errorf("Name after transforming again = %q, want %q", got, docent)
	}
}

// TestRule701_27c_OnlyTheFaceThatIsUpHasItsStaticAbilities checks 701.27c, 613.1, 604.2: Final Iteration's "Wizards you control get +2/+1 and have flying" applies
// to the Wizards once it is up, and stops as it turns back to Docent of Perfection, which has none.
func TestRule701_27c_OnlyTheFaceThatIsUpHasItsStaticAbilities(t *testing.T) {
	t.Parallel()

	g, id, wizards := docentWithTwoWizards(t)
	if got := g.Power(wizards[0]); got != 1 {
		t.Fatalf("Power(Drannith Magistrate) = %d, want 1 while the front face is up", got)
	}
	mustTransformDocent(t, g, id)
	if got := g.Power(wizards[0]); got != 3 {
		t.Errorf("Power(Drannith Magistrate) = %d, want 3 with the back face up", got)
	}
	if !engine.HasKeyword(g, wizards[0], model.KeywordFlying) {
		t.Error("Drannith Magistrate has no flying, want it with the back face up")
	}
	engine.TransformPermanent(g, id)
	if got := g.Power(wizards[0]); got != 1 {
		t.Errorf("Power(Drannith Magistrate) = %d, want 1 again with the front face up", got)
	}
	if engine.HasKeyword(g, wizards[0], model.KeywordFlying) {
		t.Error("Drannith Magistrate has flying, want it lost with the front face up")
	}
}

// TestRule613_7g_APermanentThatTransformsReceivesANewTimestamp checks 613.7g, 613.7a, 613.7: Colossus Hammer, "Equipped creature gets +10/+10 and loses flying",
// is attached to Drannith Magistrate after Docent of Perfection entered; Docent then transforms, and Final Iteration's "Wizards you control get +2/+1 and have flying"
// has the new timestamp of its permanent, later than the Hammer's: in layer 6 the Magistrate loses flying, then has it.
func TestRule613_7g_APermanentThatTransformsReceivesANewTimestamp(t *testing.T) {
	t.Parallel()

	g, id, wizards := docentWithTwoWizards(t)
	hammer := engine.PutOntoBattlefield(g, 0, "Colossus Hammer")
	mustAttach(t, g, hammer, wizards[0])
	mustTransformDocent(t, g, id)

	wantKeyword(t, g, wizards[0], model.KeywordFlying, true, "Drannith Magistrate with the Hammer, once Docent of Perfection transformed")
	wantPT(t, g, wizards[0], 13, 14)
}

// TestRule701_27d_ANonDoubleFacedPermanentDoesNotTransform checks 701.27d: an instruction to transform a permanent that isn't double-faced does nothing.
func TestRule701_27d_ANonDoubleFacedPermanentDoesNotTransform(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	if got := engine.TransformPermanent(g, bears); len(got) != 0 {
		t.Errorf("Transform(Bears) = %v, want nothing transformed", got)
	}
	if got := g.Name(bears); got != "Grizzly Bears" {
		t.Errorf("Name = %q, want Grizzly Bears", got)
	}
}

// TestRule701_27e_AnInstantOrSorceryFaceIsNotTransformedInto checks 701.27e, 712.3: Shatterskull, the Hammer Pass, the land face of a modal double-faced card
// whose other face is a sorcery, doesn't transform.
func TestRule701_27e_AnInstantOrSorceryFaceIsNotTransformedInto(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	card := engine.PutInHand(g, 0, "Shatterskull Smashing")[0]
	id, err := g.PlayLandAs(0, card, model.FormBackFace)
	if err != nil {
		t.Fatalf("PlayLandAs(%s) returned unexpected error: %v", hammerPass, err)
	}
	if got := engine.TransformPermanent(g, id); len(got) != 0 {
		t.Errorf("Transform = %v, want nothing transformed", got)
	}
	if got := g.Name(id); got != hammerPass {
		t.Errorf("Name = %q, want %q still up", got, hammerPass)
	}
}

// TestRule701_27g_AnAbilityDoesNotTransformAPermanentThatTransformedSinceItWasPutOnTheStack checks 701.27g: two Docent of Perfection triggers, one per instant
// cast: the second, resolving first, turns it over, and the first still creates its Wizard but doesn't turn it back, as it has transformed since.
func TestRule701_27g_AnAbilityDoesNotTransformAPermanentThatTransformedSinceItWasPutOnTheStack(t *testing.T) {
	t.Parallel()

	g, id, _ := docentWithTwoWizards(t)
	mustCastInstant(t, g)
	mustCastInstant(t, g)
	mustResolveStack(t, g)
	if got := g.Name(id); got != finalIteration {
		t.Errorf("Name = %q, want %q: the first ability did nothing more (701.27g)", got, finalIteration)
	}
	if got := len(g.Permanents(0)); got != 5 { // Docent, two Magistrates, two Wizard tokens
		t.Errorf("len(Permanents(0)) = %d, want 5: each trigger created a Wizard", got)
	}
}

// TestRule701_27g_AnAbilityTransformsAPermanentThatTransformedBeforeItWasPutOnTheStack checks 701.27g: Docent of Perfection, turned over twice already, is turned over
// by its triggered ability, as it has not transformed since the ability was put on the stack.
func TestRule701_27g_AnAbilityTransformsAPermanentThatTransformedBeforeItWasPutOnTheStack(t *testing.T) {
	t.Parallel()

	g, id, _ := docentWithTwoWizards(t)
	engine.TransformPermanent(g, id)
	engine.TransformPermanent(g, id)
	mustCastInstant(t, g)
	mustResolveStack(t, g)
	if got := g.Name(id); got != finalIteration {
		t.Errorf("Name = %q, want %q: the ability transformed it", got, finalIteration)
	}
}

// TestRule701_27g_ADelayedTriggeredAbilityTransformsAPermanentThatTransformedBeforeItWasCreated checks 701.27g: Archangel Avacyn, turned over twice already, is turned over
// by her delayed triggered ability, as she has not transformed since it was created (nor since it was put on the stack).
func TestRule701_27g_ADelayedTriggeredAbilityTransformsAPermanentThatTransformedBeforeItWasCreated(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	id := engine.PutOntoBattlefield(g, 0, avacyn)
	engine.TransformPermanent(g, id)
	mustResolveStack(t, g) // Avacyn, the Purifier's trigger
	engine.TransformPermanent(g, id)
	if got := g.Name(id); got != avacyn {
		t.Fatalf("Name = %q, want %q, turned over twice", got, avacyn)
	}
	engine.PutIntoGraveyard(g, engine.PutOntoBattlefield(g, 0, "Grizzly Bears"))
	mustResolveStack(t, g) // her trigger, which creates the delayed triggered ability
	mustPassUntil(t, g, 2, model.StepUpkeep)
	mustResolveStack(t, g)
	if got := g.Name(id); got != avacynPurifier {
		t.Errorf("Name = %q, want %q: the ability transformed her", got, avacynPurifier)
	}
}

// TestRule701_27g_ADelayedTriggeredAbilityDoesNotTransformAPermanentThatTransformedSinceItWasCreated checks 701.27g: Archangel Avacyn's second delayed triggered ability is created
// while the first is on the stack; the first transforms her, and the second, put on the stack afterwards at the next upkeep, doesn't turn her back.
func TestRule701_27g_ADelayedTriggeredAbilityDoesNotTransformAPermanentThatTransformedSinceItWasCreated(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	id := engine.PutOntoBattlefield(g, 0, avacyn)
	engine.PutIntoGraveyard(g, engine.PutOntoBattlefield(g, 0, "Grizzly Bears"))
	mustResolveStack(t, g) // the first delayed triggered ability is created
	mustPassUntil(t, g, 2, model.StepUpkeep)
	engine.PutIntoGraveyard(g, engine.PutOntoBattlefield(g, 0, "Grizzly Bears")) // the first is on the stack
	mustResolveStack(t, g)                                                       // the second is created, then the first transforms her
	if got := g.Name(id); got != avacynPurifier {
		t.Fatalf("Name = %q, want %q", got, avacynPurifier)
	}
	mustPassUntil(t, g, 3, model.StepUpkeep)
	mustResolveStack(t, g)
	if got := g.Name(id); got != avacynPurifier {
		t.Errorf("Name = %q, want %q: the second ability does nothing", got, avacynPurifier)
	}
}

// TestRule701_27g_AReflexiveTriggeredAbilityTransformsAPermanentOnlyIfItHasNotTransformedSinceItWasCreated checks 701.27g, 603.12: a permanent turned over twice already is turned over
// by its reflexive triggered ability, but not if the resolution that creates the ability transforms it afterwards, before the ability is put on the stack.
// No card of the catalog has such an ability.
func TestRule701_27g_AReflexiveTriggeredAbilityTransformsAPermanentOnlyIfItHasNotTransformedSinceItWasCreated(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name           string
		transformAfter bool // the resolution that creates the reflexive ability then transforms its source
	}{
		{name: "not transformed since", transformAfter: false},
		{name: "transformed since", transformAfter: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			front := model.Permanent(model.CopiableValues{Name: "Turner", Types: model.NewTypeSet(model.CardTypeArtifact), Abilities: []model.Ability{
				model.Whenever(model.BeginningOf(model.APlayer(), model.StepUpkeep), model.Reflexive(func(trigger func(model.Ctx)) model.Effect {
					return model.Do(func(ctx model.Ctx) {
						trigger(ctx)
						if test.transformAfter {
							ctx.Transform(ctx.Source())
						}
					})
				}, "when you do", model.Do(func(ctx model.Ctx) { ctx.Transform(ctx.Source()) }))),
			}})
			back := model.Permanent(model.CopiableValues{Name: "Turned", Types: model.NewTypeSet(model.CardTypeArtifact)})
			g := mustNewMainPhaseWith(t, nil, model.NonmodalDoubleFaced(front, back))
			id := engine.PutOntoBattlefield(g, 0, "Turner")
			engine.TransformPermanent(g, id)
			engine.TransformPermanent(g, id)
			mustPassUntil(t, g, 2, model.StepUpkeep)
			mustResolveStack(t, g)
			if got := g.Name(id); got != "Turned" {
				t.Errorf("Name = %q, want %q: turned over once", got, "Turned")
			}
		})
	}
}

// TestRule701_27f_ATransformsIntoAbilityTriggersOnTheFaceItHasAfterwards checks 701.27f, 603.2: Avacyn, the Purifier's "whenever this creature transforms into Avacyn"
// triggers as Archangel Avacyn turns over to it, dealing 3 damage to each other creature and each opponent, and not as it turns back to the front face, which has no such ability.
func TestRule701_27f_ATransformsIntoAbilityTriggersOnTheFaceItHasAfterwards(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	id := engine.PutOntoBattlefield(g, 0, avacyn)
	mine := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	theirs := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	life := g.Life(1)
	if got := engine.TransformPermanent(g, id); len(got) != 1 {
		t.Fatalf("Transform = %v, want it transformed", got)
	}
	mustResolveStack(t, g)
	if got := g.Name(id); got != avacynPurifier {
		t.Fatalf("Name = %q, want %q", got, avacynPurifier)
	}
	if got, want := g.Life(1), life-3; got != want {
		t.Errorf("Life(1) = %d, want %d: an opponent takes 3", got, want)
	}
	if got := g.Life(0); got != life {
		t.Errorf("Life(0) = %d, want %d: its controller takes nothing", got, life)
	}
	if got := g.Permanents(0); len(got) != 1 || got[0] != id {
		t.Errorf("Permanents(0) = %v, want only Avacyn, the other creature dying: %d died", got, mine)
	}
	if got := g.Permanents(1); len(got) != 0 {
		t.Errorf("Permanents(1) = %v, want none: %d died", got, theirs)
	}

	again := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.TransformPermanent(g, id)
	mustResolveStack(t, g)
	if got := g.Name(id); got != avacyn {
		t.Fatalf("Name = %q, want %q", got, avacyn)
	}
	if got := g.Life(1); got != life-3 {
		t.Errorf("Life(1) after transforming back = %d, want %d", got, life-3)
	}
	if got := g.Name(again); got != "Grizzly Bears" {
		t.Errorf("Name = %q, want the Bears to be alive: nothing triggers as it turns back", got)
	}
}

// TestRule712_15_APermanentThatEnteredTransformedTurnsOverToItsFrontFace checks 712.15, 712.10, 701.27c, 202.3b: Luminous Phantom, which entered with its back face up,
// transforms to Lunarch Veteran, the same object, whose mana value is 1 either way.
func TestRule712_15_APermanentThatEnteredTransformedTurnsOverToItsFrontFace(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustDisturbVeteran(t, g)
	mustResolveStack(t, g)
	id := lastIn(g.Permanents(0))
	if got := engine.TransformPermanent(g, id); len(got) != 1 {
		t.Fatalf("Transform(%s) = %v, want it transformed", g.Name(id), got)
	}
	if got := g.Name(id); got != lunarchVeteran {
		t.Errorf("Name = %q, want %q", got, lunarchVeteran)
	}
	if got := engine.ManaValue(g, id); got != 1 {
		t.Errorf("ManaValue = %d, want 1", got)
	}
}

// avacynWithADyingBears returns a game in the first main phase with Archangel Avacyn, and a Grizzly Bears that dies, which has her trigger resolve.
func avacynWithADyingBears(t *testing.T) (g *engine.Game, id model.ObjectID) {
	t.Helper()

	g = mustNewGameInMainPhase(t)
	id = engine.PutOntoBattlefield(g, 0, avacyn)
	engine.PutIntoGraveyard(g, engine.PutOntoBattlefield(g, 0, "Grizzly Bears"))
	mustResolveStack(t, g) // her trigger, which creates the delayed triggered ability
	return g, id
}

// TestRule603_7b_ADelayedTriggeredAbilityTriggersOnlyOnce checks 603.7b, 603.7a: Archangel Avacyn's delayed triggered ability transforms her at the beginning of the next upkeep,
// not as the turn goes on to the one after.
func TestRule603_7b_ADelayedTriggeredAbilityTriggersOnlyOnce(t *testing.T) {
	t.Parallel()

	g, id := avacynWithADyingBears(t)
	if got := g.Name(id); got != avacyn {
		t.Fatalf("Name = %q, want %q until the next upkeep", got, avacyn)
	}
	mustPassUntil(t, g, 2, model.StepUpkeep)
	mustResolveStack(t, g) // the delayed triggered ability, then Avacyn, the Purifier's trigger
	if got := g.Name(id); got != avacynPurifier {
		t.Fatalf("Name = %q, want %q after the next upkeep began", got, avacynPurifier)
	}
	mustPassUntil(t, g, 3, model.StepUpkeep)
	mustResolveStack(t, g)
	if got := g.Name(id); got != avacynPurifier {
		t.Errorf("Name = %q, want %q: the delayed triggered ability triggered only once", got, avacynPurifier)
	}
}

// TestRule603_7a_ADelayedTriggeredAbilityDoesNotSeeWhatHappenedBeforeItWasCreated checks 603.7a: a creature that dies during an upkeep has Avacyn transform at the next upkeep,
// not at the one in which it died, whose beginning already happened.
func TestRule603_7a_ADelayedTriggeredAbilityDoesNotSeeWhatHappenedBeforeItWasCreated(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	id := engine.PutOntoBattlefield(g, 0, avacyn)
	mustPassUntil(t, g, 2, model.StepUpkeep)
	engine.PutIntoGraveyard(g, engine.PutOntoBattlefield(g, 0, "Grizzly Bears"))
	mustResolveStack(t, g)
	if got := g.Name(id); got != avacyn {
		t.Fatalf("Name = %q, want %q: the upkeep began before the ability was created", got, avacyn)
	}
	mustPassUntil(t, g, 3, model.StepUpkeep)
	mustResolveStack(t, g)
	if got := g.Name(id); got != avacynPurifier {
		t.Errorf("Name = %q, want %q", got, avacynPurifier)
	}
}

// TestRule603_7c_ADelayedTriggeredAbilityDoesNothingToAnObjectThatWasNotThereWhenItWasCreated checks 603.7c, 400.7: Avacyn returned to hand before the next upkeep
// is a new object as she enters again, which her earlier delayed triggered ability doesn't transform.
func TestRule603_7c_ADelayedTriggeredAbilityDoesNothingToAnObjectThatWasNotThereWhenItWasCreated(t *testing.T) {
	t.Parallel()

	g, id := avacynWithADyingBears(t)
	engine.ReturnToHand(g, id)
	again := engine.PutOntoBattlefield(g, 0, avacyn)
	mustPassUntil(t, g, 2, model.StepUpkeep)
	mustResolveStack(t, g)
	if got := g.Name(again); got != avacyn {
		t.Errorf("Name = %q, want %q: the delayed triggered ability refers to the object that left", got, avacyn)
	}
}

// TestRule603_7d_TheDelayedTriggeredAbilityOfASpellOrAbilityHasItsSourceAndItsController checks 603.7d-e: the delayed triggered ability Avacyn's ability creates triggers as the
// opponent's upkeep begins, with Avacyn as its source and her controller, not the active player, controlling it on the stack.
func TestRule603_7d_TheDelayedTriggeredAbilityOfASpellOrAbilityHasItsSourceAndItsController(t *testing.T) {
	t.Parallel()

	g, id := avacynWithADyingBears(t)
	mustPassUntil(t, g, 2, model.StepUpkeep)
	if got := g.ActivePlayer(); got != 1 {
		t.Fatalf("ActivePlayer() = %d, want 1", got)
	}
	stack := g.Stack()
	if len(stack) != 1 {
		t.Fatalf("Stack() = %v, want the delayed triggered ability", names(g, stack))
	}
	if got := g.Source(stack[0]); got != id {
		t.Errorf("Source(%d) = %d, want Avacyn, %d", stack[0], got, id)
	}
	if p, ok := g.Controller(stack[0]); !ok || p != 0 {
		t.Errorf("Controller = %d, %v, want 0, the controller of Avacyn as her ability resolved", p, ok)
	}
}

// TestRule701_27g_TwoDelayedTriggeredAbilitiesTransformAPermanentOnce checks 603.7b, 701.27g: two creatures that die at once trigger Avacyn twice, which creates two delayed triggered abilities
// that both trigger at the next upkeep; the first transforms her and the second, as she has transformed since it was put on the stack, doesn't turn her back.
func TestRule701_27g_TwoDelayedTriggeredAbilitiesTransformAPermanentOnce(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	id := engine.PutOntoBattlefield(g, 0, avacyn)
	one, two := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.Simultaneously(g, func() {
		engine.PutIntoGraveyard(g, one)
		engine.PutIntoGraveyard(g, two)
	})
	if got := len(g.Triggered()); got != 2 {
		t.Fatalf("len(Triggered()) = %d, want 2: one for each creature that died", got)
	}
	mustResolveStack(t, g)
	mustPassUntil(t, g, 2, model.StepUpkeep)
	passAll(t, g)
	if got := len(g.Stack()); got != 2 {
		t.Fatalf("len(Stack()) = %d, want the two delayed triggered abilities", got)
	}
	mustResolveStack(t, g)
	if got := g.Name(id); got != avacynPurifier {
		t.Errorf("Name = %q, want %q: transformed once", got, avacynPurifier)
	}
}

// TestRule603_7e_TheDelayedTriggeredAbilityOfAnotherPlayersAbilityIsTheirs checks 603.7e: player 1's Archangel Avacyn creates her delayed triggered ability during player 0's turn,
// and player 1, who controlled her ability as it resolved, controls it.
func TestRule603_7e_TheDelayedTriggeredAbilityOfAnotherPlayersAbilityIsTheirs(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, avacyn)
	engine.PutIntoGraveyard(g, engine.PutOntoBattlefield(g, 1, "Grizzly Bears"))
	mustResolveStack(t, g)

	mustPassUntil(t, g, 2, model.StepUpkeep)

	stack := g.Stack()
	if len(stack) != 1 {
		t.Fatalf("Stack() = %q, want the delayed triggered ability", names(g, stack))
	}
	if p, ok := g.Controller(stack[0]); !ok || p != 1 {
		t.Errorf("Controller(%d) = %d, %t, want 1, true", stack[0], p, ok)
	}
}

// TestRule701_27a_ASpellTransformsThePermanentItTargets checks 701.27a: a spell that transforms its target turns Docent of Perfection, which isn't the spell's source, to its back face.
func TestRule701_27a_ASpellTransformsThePermanentItTargets(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	id := engine.PutOntoBattlefield(g, 0, docent)
	var transformed []model.ObjectID
	spell := engine.PutCardInHand(g, 0, model.Instant(model.CopiableValues{Name: "Test Turn Over",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) {
				transformed = ctx.Transform(targets...)
			})},
		},
	}))
	if err := g.CastSpell(0, spell, engine.CastChoices{Targets: oneEach(model.TargetObject(id))}); err != nil {
		t.Fatalf("CastSpell(0, Test Turn Over) returned unexpected error: %v", err)
	}

	mustResolveStack(t, g)

	if got := g.Name(id); got != finalIteration || !slices.Equal(transformed, []model.ObjectID{id}) {
		t.Errorf("Name = %q, Transform = %v, want %q, %d transformed", got, transformed, finalIteration, id)
	}
}

// TestRule712_12a_AManifestedDoubleFacedPermanentCantTransform checks that a double-faced permanent doesn't transform while it is face down, and has its front face up
// once it is turned face up (712.12a).
func TestRule712_12a_AManifestedDoubleFacedPermanentCantTransform(t *testing.T) {
	t.Parallel()

	creature := func(name string, size int) *model.OracleCard {
		return model.Permanent(model.CopiableValues{Name: name, Types: model.NewTypeSet(model.CardTypeCreature), ManaCost: model.ManaCost{Generic: 1}, Power: size, Toughness: size})
	}
	g := newPlayerGame(t, 0, nil, manifestSpell(), model.NonmodalDoubleFaced(creature("Test Front", 1), creature("Test Back", 3)))
	id := manifest(t, g, "Test Front")

	if got := engine.TransformPermanent(g, id); len(got) != 0 {
		t.Errorf("Transform(%d) = %v, want nothing transformed", id, got)
	}
	engine.AddMana(g, 0, model.ColorColorless)
	if err := turnFaceUp(g, 0, id); err != nil {
		t.Fatalf("turnFaceUp(0, %d) returned unexpected error: %v", id, err)
	}

	if got := g.Name(id); got != "Test Front" {
		t.Errorf("Name = %q, want %q", got, "Test Front")
	}
}
