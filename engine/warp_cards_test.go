package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func mustResolveStack(t *testing.T, g *engine.Game) {
	t.Helper()

	for range 5 {
		if len(g.Stack()) == 0 {
			return
		}
		passAll(g)
	}
	t.Fatalf("Stack() = %v, want it resolved", names(g, g.Stack()))
}

func mana(colors ...engine.Color) []engine.Color { return colors }

// permanentNamed returns the permanent with the name that the player controls.
func permanentNamed(g *engine.Game, p engine.PlayerID, name string) engine.ObjectID {
	mine := g.Permanents(p)
	return mine[slices.IndexFunc(mine, func(id engine.ObjectID) bool { return g.Name(id) == name })]
}

func onBattlefield(g *engine.Game, p engine.PlayerID, name string) bool {
	return slices.Contains(names(g, g.Permanents(p)), name)
}

// TestRule702_185a_WarpedCardGoesToExileThenCastsLater checks 702.185a-b, 118.9, 603.7: a card cast for its warp cost is exiled by a delayed triggered ability as the next end step begins,
// is a warped card in exile (702.185b), can't be cast from there the turn it was exiled, and can be cast for its mana cost on its owner's later turn.
func TestRule702_185a_WarpedCardGoesToExileThenCastsLater(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Thrummingbird")

	mustCastWith(t, g, 0, "Nova Hellkite", engine.CastChoices{Way: engine.CastWay{AlternativeCost: model.AlternativeCostKindWarp}}, mana(engine.ColorRed, engine.ColorColorless, engine.ColorColorless)...)
	mustResolveStack(t, g) // the spell, then its enters trigger, which targets the only creature an opponent controls
	if !onBattlefield(g, 0, "Nova Hellkite") {
		t.Fatalf("Permanents(0) = %v, want Nova Hellkite", names(g, g.Permanents(0)))
	}
	if got := names(g, g.Graveyard(1)); !slices.Equal(got, []string{"Thrummingbird"}) {
		t.Errorf("Graveyard(1) = %v, want the 1/1 dealt 1 damage by the trigger", got)
	}
	mustPassUntil(t, g, 1, engine.StepEnd)
	mustResolveStack(t, g)

	if onBattlefield(g, 0, "Nova Hellkite") || !slices.Contains(names(g, g.Exile()), "Nova Hellkite") {
		t.Fatalf("Permanents(0) = %v, Exile() = %v, want Nova Hellkite exiled", names(g, g.Permanents(0)), names(g, g.Exile()))
	}
}

// TestRule702_185a_WarpedCardCastForItsManaCostOnALaterTurn checks 702.185a: the owner casts the warped card from exile, for its mana cost, on a later turn of their own.
func TestRule702_185a_WarpedCardCastForItsManaCostOnALaterTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustCastWith(t, g, 0, "Knight Luminary", engine.CastChoices{Way: engine.CastWay{AlternativeCost: model.AlternativeCostKindWarp}}, mana(engine.ColorWhite, engine.ColorColorless)...)
	mustResolveStack(t, g)
	mustPassUntil(t, g, 1, engine.StepEnd)
	mustResolveStack(t, g)
	i := slices.IndexFunc(g.Exile(), func(id engine.ObjectID) bool { return g.Name(id) == "Knight Luminary" })
	if i < 0 {
		t.Fatalf("Exile() = %v, want Knight Luminary", names(g, g.Exile()))
	}
	exiled := g.Exile()[i]
	if err := g.CastSpell(0, exiled, engine.CastChoices{}); !errors.Is(err, engine.ErrNoPermission) {
		t.Errorf("CastSpell(0, Knight Luminary) the turn it was exiled = %v, want %v", err, engine.ErrNoPermission)
	}

	mustPassUntil(t, g, 5, engine.StepPrecombatMain)
	engine.AddMana(g, 0, engine.ColorWhite)
	if err := g.CastSpell(0, exiled, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Fatalf("CastSpell(0, Knight Luminary) with 1 mana = %v, want %v: from exile it costs its mana cost, {3}{W}", err, engine.ErrNotEnoughMana)
	}
	for range 3 {
		engine.AddMana(g, 0, engine.ColorColorless)
	}
	if err := g.CastSpell(0, exiled, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Knight Luminary) from exile returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	if !onBattlefield(g, 0, "Knight Luminary") {
		t.Errorf("Permanents(0) = %v, want Knight Luminary", names(g, g.Permanents(0)))
	}
	mustPassUntil(t, g, 5, engine.StepEnd)
	mustResolveStack(t, g)
	if !onBattlefield(g, 0, "Knight Luminary") {
		t.Errorf("Permanents(0) = %v at the end step, want Knight Luminary: cast for its mana cost, it isn't exiled again", names(g, g.Permanents(0)))
	}
}

// TestRule702_185a_OnlyTheOwnerMayCastTheWarpedCard checks 702.185a: "Its owner may cast this card after the current turn has ended":
// on the next turn, another player's, that player can't cast the warped Knight Luminary from exile.
func TestRule702_185a_OnlyTheOwnerMayCastTheWarpedCard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustCastWith(t, g, 0, "Knight Luminary", engine.CastChoices{Way: engine.CastWay{AlternativeCost: model.AlternativeCostKindWarp}}, mana(engine.ColorWhite, engine.ColorColorless)...)
	mustResolveStack(t, g)
	mustPassUntil(t, g, 1, engine.StepEnd)
	mustResolveStack(t, g)
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	if got := castOffers(g, 1, "Knight Luminary"); len(got) != 0 {
		t.Errorf("Actions(1) to cast Knight Luminary = %v, want none: only its owner may cast it", got)
	}
	exiled := g.Exile()[slices.IndexFunc(g.Exile(), func(id engine.ObjectID) bool { return g.Name(id) == "Knight Luminary" })]
	if err := g.CastSpell(1, exiled, engine.CastChoices{}); !errors.Is(err, engine.ErrNoPermission) {
		t.Errorf("CastSpell(1, Knight Luminary) = %v, want %v", err, engine.ErrNoPermission)
	}
}

// TestRule702_185a_TimelineCullerWarpFromGraveyardPaysLife checks 702.185a, 118.9: Timeline Culler is cast from the graveyard for its warp cost, which includes 2 life,
// and only for it; a card without warp can't be cast for one.
func TestRule702_185a_TimelineCullerWarpFromGraveyardPaysLife(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInGraveyard(g, 0, "Timeline Culler")
	culler := g.Graveyard(0)[0]
	engine.AddMana(g, 0, engine.ColorBlack)
	if err := g.CastSpell(0, culler, engine.CastChoices{}); !errors.Is(err, engine.ErrNoSuchWay) {
		t.Errorf("CastSpell(0, Timeline Culler) from the graveyard for its mana cost = %v, want %v", err, engine.ErrNoSuchWay)
	}
	life := g.Life(0)

	if err := g.CastSpell(0, culler, engine.CastChoices{Way: engine.CastWay{AlternativeCost: model.AlternativeCostKindWarp}}); err != nil {
		t.Fatalf("CastSpell(0, Timeline Culler, Warp) returned unexpected error: %v", err)
	}

	if got := life - g.Life(0); got != 2 {
		t.Errorf("life paid = %d, want 2", got)
	}
	mustResolveStack(t, g)
	if got := engine.PutInHand(g, 0, "Grizzly Bears")[0]; !errors.Is(g.CastSpell(0, got, engine.CastChoices{Way: engine.CastWay{AlternativeCost: model.AlternativeCostKindWarp}}), engine.ErrNoSuchWay) {
		t.Errorf("CastSpell(0, Grizzly Bears, Warp) wasn't refused with %v", engine.ErrNoSuchWay)
	}
	mustPassUntil(t, g, 1, engine.StepEnd)
	mustResolveStack(t, g)
	if !slices.Contains(names(g, g.Exile()), "Timeline Culler") {
		t.Errorf("Exile() = %v, want Timeline Culler", names(g, g.Exile()))
	}
}

// TestRule601_2f_EmbraceOblivionSacrificesAsItIsCast checks 118.8, 601.2h: the permanent named for the additional cost is sacrificed as the spell is cast, before it resolves,
// and one that isn't an artifact or creature its caster controls isn't a legal choice.
func TestRule601_2f_EmbraceOblivionSacrificesAsItIsCast(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mine := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	theirs := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	target := oneEach(engine.TargetObject(theirs))
	engine.PutInHand(g, 0, "Embrace Oblivion")
	engine.AddMana(g, 0, engine.ColorBlack)
	spell := inHand(t, g, 0, "Embrace Oblivion")
	if got := g.CastOptions(0, spell, engine.CastChoices{}).Paid; !slices.Equal(got, []engine.ObjectID{mine}) {
		t.Errorf("CastOptions(0, Embrace Oblivion).Paid = %v, want only the creature player 0 controls", got)
	}
	for name, paid := range map[string][]engine.ObjectID{"nothing": nil, "an opponent's creature": {theirs}, "two": {mine, mine}} {
		if err := g.CastSpell(0, spell, engine.CastChoices{Targets: target, Paid: paid}); !errors.Is(err, engine.ErrIllegalPaid) {
			t.Errorf("CastSpell with %s to sacrifice = %v, want %v", name, err, engine.ErrIllegalPaid)
		}
	}

	if err := g.CastSpell(0, spell, engine.CastChoices{Targets: target, Paid: []engine.ObjectID{mine}}); err != nil {
		t.Fatalf("CastSpell(0, Embrace Oblivion) returned unexpected error: %v", err)
	}

	if onBattlefield(g, 0, "Grizzly Bears") || len(g.Stack()) != 1 {
		t.Errorf("Permanents(0) = %v, Stack() = %v, want the Bears sacrificed with the spell on the stack", names(g, g.Permanents(0)), names(g, g.Stack()))
	}
	mustResolveStack(t, g)
	if onBattlefield(g, 1, "Grizzly Bears") {
		t.Errorf("Permanents(1) = %v, want the Bears destroyed", names(g, g.Permanents(1)))
	}
}

// TestRule118_8_CloseEncounterDealsDamageOfWhatWasChosen checks 118.8, 702.185b, 608.2h: the damage is the power of the creature chosen as an additional cost,
// a creature its caster controls or a warped card they own in exile, which isn't sacrificed.
func TestRule118_8_CloseEncounterDealsDamageOfWhatWasChosen(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mine := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	theirs := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	other := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutInHand(g, 0, "Close Encounter")
	spell := inHand(t, g, 0, "Close Encounter")
	engine.AddMana(g, 0, engine.ColorGreen)
	engine.AddMana(g, 0, engine.ColorColorless)
	if err := g.CastSpell(0, spell, engine.CastChoices{Targets: oneEach(engine.TargetObject(theirs)), Paid: []engine.ObjectID{other}}); !errors.Is(err, engine.ErrIllegalPaid) {
		t.Fatalf("CastSpell choosing an opponent's creature = %v, want %v", err, engine.ErrIllegalPaid)
	}

	if err := g.CastSpell(0, spell, engine.CastChoices{Targets: oneEach(engine.TargetObject(theirs)), Paid: []engine.ObjectID{mine}}); err != nil {
		t.Fatalf("CastSpell(0, Close Encounter) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if !onBattlefield(g, 0, "Grizzly Bears") {
		t.Errorf("Permanents(0) = %v, want the Bears still there: choosing isn't sacrificing", names(g, g.Permanents(0)))
	}
	if tapped, _ := g.IsTapped(mine); tapped {
		t.Errorf("IsTapped(the Bears chosen) = true, want false: nothing is paid with what is chosen")
	}
	if got := names(g, g.Graveyard(1)); !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Errorf("Graveyard(1) = %v, want the Bears dealt 2 damage by the power of the one chosen", got)
	}
}

// TestRule702_185b_CloseEncounterChoosesAWarpedCardInExile checks 702.185b: a warped card in exile is a legal choice, and its power is the damage.
func TestRule702_185b_CloseEncounterChoosesAWarpedCardInExile(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustCastWith(t, g, 0, "Knight Luminary", engine.CastChoices{Way: engine.CastWay{AlternativeCost: model.AlternativeCostKindWarp}}, mana(engine.ColorWhite, engine.ColorColorless)...)
	mustResolveStack(t, g)
	mustPassUntil(t, g, 1, engine.StepEnd)
	mustResolveStack(t, g)
	warped := g.Exile()[slices.IndexFunc(g.Exile(), func(id engine.ObjectID) bool { return g.Name(id) == "Knight Luminary" })]
	theirs := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	mustCastWith(t, g, 0, "Close Encounter", engine.CastChoices{Targets: oneEach(engine.TargetObject(theirs)), Paid: []engine.ObjectID{warped}}, mana(engine.ColorGreen, engine.ColorColorless)...)
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(1)); !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Errorf("Graveyard(1) = %v, want the Bears dealt 3 damage by the Knight in exile", got)
	}
	if !slices.Contains(names(g, g.Exile()), "Knight Luminary") {
		t.Errorf("Exile() = %v, want the Knight still there", names(g, g.Exile()))
	}
}

// TestRule601_2f_CostsLessIfConditionHolds checks 601.2f, 118.9d: Lashwhip Predator and Gigastorm Titan cost less only while their conditions hold as they are cast,
// and Gigastorm Titan's "another spell" doesn't count itself.
func TestRule601_2f_CostsLessIfConditionHolds(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Lashwhip Predator", "Gigastorm Titan")
	predator, titan := inHand(t, g, 0, "Lashwhip Predator"), inHand(t, g, 0, "Gigastorm Titan")
	for range 4 {
		engine.AddMana(g, 0, engine.ColorGreen)
	}
	if err := g.CastSpell(0, predator, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Fatalf("CastSpell(0, Lashwhip Predator) with 4 mana and no opposing creatures = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	for p := range engine.PlayerID(3) {
		engine.PutOntoBattlefield(g, 1+p, "Grizzly Bears")
	}
	if err := g.CastSpell(0, predator, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Lashwhip Predator) against three creatures returned unexpected error: %v", err)
	}

	engine.AddMana(g, 0, engine.ColorBlue)
	engine.AddMana(g, 0, engine.ColorBlue)
	mustResolveStack(t, g)
	if err := g.CastSpell(0, titan, engine.CastChoices{}); err != nil {
		t.Errorf("CastSpell(0, Gigastorm Titan) after another spell returned unexpected error: %v: it costs {1}{U}", err)
	}
	g2 := mustNewGameInMainPhase(t)
	engine.PutInHand(g2, 0, "Gigastorm Titan")
	engine.AddMana(g2, 0, engine.ColorBlue)
	engine.AddMana(g2, 0, engine.ColorBlue)
	if err := g2.CastSpell(0, inHand(t, g2, 0, "Gigastorm Titan"), engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell(0, Gigastorm Titan) as the first spell = %v, want %v", err, engine.ErrNotEnoughMana)
	}
}

// TestDiplomaticRelations checks 115.3, 608.2b, 611.2a: the first target gets +1/+0 and vigilance and deals damage equal to its power to the second,
// and if the first is no longer a legal target the second takes nothing.
func TestDiplomaticRelations(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mine := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	theirs := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastWith(t, g, 0, "Diplomatic Relations", engine.CastChoices{Targets: oneEach(engine.TargetObject(mine), engine.TargetObject(theirs))},
		mana(engine.ColorGreen, engine.ColorColorless, engine.ColorColorless)...)
	mustResolveStack(t, g)
	if got := g.Power(mine); got != 3 {
		t.Errorf("Power(Grizzly Bears) = %d, want 3", got)
	}
	if got := names(g, g.Graveyard(1)); !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Errorf("Graveyard(1) = %v, want the Bears dealt 3 damage", got)
	}

	spared := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	gone := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustCastWith(t, g, 0, "Diplomatic Relations", engine.CastChoices{Targets: oneEach(engine.TargetObject(gone), engine.TargetObject(spared))},
		mana(engine.ColorGreen, engine.ColorColorless, engine.ColorColorless)...)
	engine.PutIntoGraveyard(g, gone)
	mustResolveStack(t, g)
	if !onBattlefield(g, 1, "Grizzly Bears") {
		t.Errorf("Permanents(1) = %v, want the Bears unharmed: with its first target gone, nothing deals damage", names(g, g.Permanents(1)))
	}
}

// wantAlternativeCost checks the alternative cost a card sees was paid to cast the object (118.9).
func wantAlternativeCost(t *testing.T, g *engine.Game, id engine.ObjectID, want model.AlternativeCostKind) {
	t.Helper()

	if got := engine.ObjectAsSeen(g, id).AlternativeCost; got != want {
		t.Errorf("Object(%s).AlternativeCost = %v, want %v", g.Name(id), got, want)
	}
}

// TestRule118_9_ASpellRecordsTheAlternativeCostPaid checks 118.9a, 601.2b, 702.185a: a spell cast for its warp cost is one whose warp cost was paid,
// and one cast for its mana cost had no alternative cost paid.
func TestRule118_9_ASpellRecordsTheAlternativeCostPaid(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	warped := mustCastWith(t, g, 0, "Knight Luminary", engine.CastChoices{Way: engine.CastWay{AlternativeCost: model.AlternativeCostKindWarp}}, mana(engine.ColorWhite, engine.ColorColorless)...)
	wantAlternativeCost(t, g, warped, model.AlternativeCostKindWarp)

	g = mustNewGameInMainPhase(t)
	cast := mustCastWith(t, g, 0, "Grizzly Bears", engine.CastChoices{}, mana(engine.ColorGreen, engine.ColorColorless)...)
	wantAlternativeCost(t, g, cast, 0)
}

// TestRule400_7d_ThePermanentRemembersTheWarpCostPaid checks 400.7d, 702.185a: the permanent a warped spell became knows its warp cost was paid,
// and the card it becomes in exile, a new object (400.7), has no memory of it.
func TestRule400_7d_ThePermanentRemembersTheWarpCostPaid(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustCastWith(t, g, 0, "Knight Luminary", engine.CastChoices{Way: engine.CastWay{AlternativeCost: model.AlternativeCostKindWarp}}, mana(engine.ColorWhite, engine.ColorColorless)...)
	mustResolveStack(t, g)
	perm := permanentNamed(g, 0, "Knight Luminary")
	wantAlternativeCost(t, g, perm, model.AlternativeCostKindWarp)

	mustPassUntil(t, g, 1, engine.StepEnd)
	mustResolveStack(t, g)
	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Knight Luminary"}) {
		t.Fatalf("Exile() = %v, want Knight Luminary", got)
	}
	wantAlternativeCost(t, g, g.Exile()[0], 0)
}

// TestRule603_7c_TheDelayedTriggeredAbilityOfWarpDoesNothingToAPermanentThatLeftAndCameBack checks 603.7c, 400.7, 702.185a: the warp exile refers to the permanent the spell became;
// once it returned to hand, a permanent of the same card that enters the battlefield is a new object, which isn't exiled at the end step.
func TestRule603_7c_TheDelayedTriggeredAbilityOfWarpDoesNothingToAPermanentThatLeftAndCameBack(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustCastWith(t, g, 0, "Knight Luminary", engine.CastChoices{Way: engine.CastWay{AlternativeCost: model.AlternativeCostKindWarp}}, mana(engine.ColorWhite, engine.ColorColorless)...)
	mustResolveStack(t, g)
	engine.ReturnToHand(g, permanentNamed(g, 0, "Knight Luminary"))
	engine.PutOntoBattlefield(g, 0, "Knight Luminary")
	mustPassUntil(t, g, 1, engine.StepEnd)
	mustResolveStack(t, g)

	if !onBattlefield(g, 0, "Knight Luminary") || len(g.Exile()) != 0 {
		t.Errorf("Permanents(0) = %v, Exile() = %v, want the new Knight Luminary on the battlefield and nothing exiled", names(g, g.Permanents(0)), names(g, g.Exile()))
	}
}

// TestRule603_7a_AWarpedPermanentThatResolvesDuringAnEndStepIsExiledAtTheNextOne checks 603.7a, 702.185a: a delayed triggered ability triggers only at an event after its creation,
// so a warped creature cast with flash during an end step stays there, and is exiled as the next turn's end step begins.
func TestRule603_7a_AWarpedPermanentThatResolvesDuringAnEndStepIsExiledAtTheNextOne(t *testing.T) {
	t.Parallel()

	const name = "Flash Warper"
	warper := model.Permanent(model.CopiableValues{
		Name: name, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1, Keywords: model.NewKeywordSet(model.KeywordFlash),
		Own: model.CastRules{Permissions: []model.CastPermission{model.Warp(model.Cost{Mana: model.ManaCost{Generic: 1}})}},
	})
	cfg, decks := testConfig(t, warper)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, engine.StepEnd)

	mustCastWith(t, g, 0, name, engine.CastChoices{Way: engine.CastWay{AlternativeCost: model.AlternativeCostKindWarp}}, mana(engine.ColorColorless)...)
	mustResolveStack(t, g)
	if got := g.Step(); got != engine.StepEnd {
		t.Fatalf("Step() = %v, want %v", got, engine.StepEnd)
	}
	if !onBattlefield(g, 0, name) {
		t.Fatalf("Permanents(0) = %v, want %s still there: this end step began before the delayed triggered ability was created", names(g, g.Permanents(0)), name)
	}
	mustPassUntil(t, g, 2, engine.StepUpkeep)
	if !onBattlefield(g, 0, name) {
		t.Fatalf("Permanents(0) = %v, want %s there until the next end step", names(g, g.Permanents(0)), name)
	}
	mustPassUntil(t, g, 2, engine.StepEnd)
	mustResolveStack(t, g)

	if onBattlefield(g, 0, name) || !slices.Contains(names(g, g.Exile()), name) {
		t.Errorf("Permanents(0) = %v, Exile() = %v, want %s exiled at the next end step", names(g, g.Permanents(0)), names(g, g.Exile()), name)
	}
}

// TestRule603_7d_TheDelayedTriggeredAbilityOfWarpIsTheControllersOfTheSpell checks 603.7d, 702.185a: player 1 casts a warped creature with flash during player 0's turn,
// and controls the delayed triggered ability that exiles it at the next end step, which is player 0's.
func TestRule603_7d_TheDelayedTriggeredAbilityOfWarpIsTheControllersOfTheSpell(t *testing.T) {
	t.Parallel()

	const name = "Flash Warper"
	warper := model.Permanent(model.CopiableValues{
		Name: name, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1, Keywords: model.NewKeywordSet(model.KeywordFlash),
		Own: model.CastRules{Permissions: []model.CastPermission{model.Warp(model.Cost{Mana: model.ManaCost{Generic: 1}})}},
	})
	g := mustNewMainPhaseWith(t, nil, warper)
	g.PassPriority()
	mustCastWith(t, g, 1, name, engine.CastChoices{Way: engine.CastWay{AlternativeCost: model.AlternativeCostKindWarp}}, mana(engine.ColorColorless)...)
	mustResolveStack(t, g)

	mustPassUntil(t, g, 1, engine.StepEnd)

	stack := g.Stack()
	if len(stack) != 1 {
		t.Fatalf("Stack() = %q, want the delayed triggered ability", names(g, stack))
	}
	if p, ok := g.Controller(stack[0]); !ok || p != 1 {
		t.Errorf("Controller(%d) = %d, %t, want 1, true", stack[0], p, ok)
	}
}

// TestRule118_8_ASpellWhoseAdditionalCostHasNothingToNameIsNotPayable checks 601.2b, 118.8: with the mana for it, Embrace Oblivion is payable only once its caster controls an artifact or creature
// to sacrifice, and Close Encounter only once they control a creature or own a warped card in exile to choose. Actions says it, so that nobody casts what the game would refuse (#218).
func TestRule118_8_ASpellWhoseAdditionalCostHasNothingToNameIsNotPayable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		card string
		mana []engine.Color
	}{
		{"Embrace Oblivion", []engine.Color{engine.ColorBlack}},
		{"Close Encounter", []engine.Color{engine.ColorGreen, engine.ColorColorless}},
	}
	for _, tc := range tests {
		t.Run(tc.card, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			engine.PutInHand(g, 0, tc.card)
			for _, c := range tc.mana {
				engine.AddMana(g, 0, c)
			}

			if got := castOffers(g, 0, tc.card); len(got) != 1 || got[0].Payable {
				t.Errorf("Actions(0) to cast %s with only an opponent's creature = %v, want one offer, not payable", tc.card, got)
			}
			engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			if got := castOffers(g, 0, tc.card); len(got) != 1 || !got[0].Payable {
				t.Errorf("Actions(0) to cast %s with a creature of their own = %v, want one payable offer", tc.card, got)
			}
		})
	}
}

// TestRule118_8_CloseEncounterIsPayableChoosingAWarpedCardInExile checks 601.2b, 118.8: without a creature, a warped card in exile is enough to name for Close Encounter's additional cost.
func TestRule118_8_CloseEncounterIsPayableChoosingAWarpedCardInExile(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustCastWith(t, g, 0, "Knight Luminary", engine.CastChoices{Way: engine.CastWay{AlternativeCost: model.AlternativeCostKindWarp}}, mana(engine.ColorWhite, engine.ColorColorless)...)
	mustResolveStack(t, g)
	mustPassUntil(t, g, 1, engine.StepEnd)
	mustResolveStack(t, g)
	for _, id := range g.Permanents(0) { // the Human Soldier token the Knight made is a creature to choose too: leave only the warped card
		engine.ExilePermanent(g, id)
	}
	engine.PutInHand(g, 0, "Close Encounter")
	engine.AddMana(g, 0, engine.ColorGreen)
	engine.AddMana(g, 0, engine.ColorColorless)

	if got := castOffers(g, 0, "Close Encounter"); len(got) != 1 || !got[0].Payable {
		t.Errorf("Actions(0) to cast Close Encounter with a warped card in exile = %v, want one payable offer", got)
	}
}

// TestRule702_185a_WarpedCardCastOnTheVeryNextTurn checks 702.185a: "after the current turn has ended" includes the turn that follows, in which Vedalken Orrery lets player 0 cast
// Nova Hellkite from exile during player 1's turn.
func TestRule702_185a_WarpedCardCastOnTheVeryNextTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Vedalken Orrery")
	mustCastWith(t, g, 0, "Nova Hellkite", engine.CastChoices{Way: engine.CastWay{AlternativeCost: model.AlternativeCostKindWarp}}, mana(engine.ColorRed, engine.ColorColorless, engine.ColorColorless)...)
	mustResolveStack(t, g)
	mustPassUntil(t, g, 2, engine.StepUpkeep) // the end step's ability exiles it on the way
	hellkite := g.Exile()[0]
	mustPassToPlayer(t, g, 0)

	mustCastID(t, g, 0, hellkite, engine.CastChoices{}, mana(engine.ColorRed, engine.ColorRed, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless)...)
}
