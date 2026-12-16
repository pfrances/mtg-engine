package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule611_2a_TreasureNabberGainsControlOfAnArtifactAnOpponentTapsForManaUntilTheEndOfItsControllersNextTurn checks 603.2, 611.2a, 605.3b: the artifact's mana goes to the opponent
// who tapped it, and its controller then has it until the end of their next turn, when it goes back to its owner.
func TestRule611_2a_TreasureNabberGainsControlOfAnArtifactAnOpponentTapsForManaUntilTheEndOfItsControllersNextTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Treasure Nabber")
	ring := engine.PutOntoBattlefield(g, 1, "Sol Ring")
	g.PassPriority()
	mustTapForMana(t, g, 1, ring)
	passAll(g)

	if !controls(g, 0, ring) {
		t.Fatalf("Permanents(0) = %q, Permanents(1) = %q, want Sol Ring player 0's", permanentNames(g, 0), permanentNames(g, 1))
	}
	if got := g.ManaInPool(1, engine.ColorColorless); got != 2 {
		t.Errorf("colorless mana in player 1's pool = %d, want 2: the mana is theirs", got)
	}
	mustPassUntil(t, g, 5, engine.StepEnd)
	if !controls(g, 0, ring) {
		t.Errorf("Permanents(0) = %q, want Sol Ring still theirs during their next turn", permanentNames(g, 0))
	}
	mustPassUntil(t, g, 6, engine.StepUpkeep)
	if !controls(g, 1, ring) || controls(g, 0, ring) {
		t.Errorf("Permanents(1) = %q, Permanents(0) = %q, want Sol Ring back with player 1 once their next turn ended", permanentNames(g, 1), permanentNames(g, 0))
	}
}

// TestRule603_2_TreasureNabberTriggersOnlyForAnOpponentTappingAnArtifact checks 603.2: tapping a land, or its own controller tapping an artifact, doesn't trigger it.
func TestRule603_2_TreasureNabberTriggersOnlyForAnOpponentTappingAnArtifact(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Treasure Nabber")
	ring := engine.PutOntoBattlefield(g, 0, "Sol Ring")
	island := engine.PutOntoBattlefield(g, 1, "Island")
	mustTapForMana(t, g, 0, ring)
	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %q after its controller tapped Sol Ring, want none", names(g, got))
	}
	g.PassPriority()
	mustTapForMana(t, g, 1, island)
	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %q after an opponent tapped an Island, want none", names(g, got))
	}
}

// TestRule611_2a_TreasureNabberTriggeredOnAnOpponentsTurnEndsAtTheEndOfItsControllersNextTurn checks 611.2a: "your next turn" is the next turn of the Nabber's controller,
// who isn't the active player when it triggers, so they keep the artifact through the turns of the others before it.
func TestRule611_2a_TreasureNabberTriggeredOnAnOpponentsTurnEndsAtTheEndOfItsControllersNextTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Treasure Nabber")
	ring := engine.PutOntoBattlefield(g, 1, "Sol Ring")
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	mustTapForMana(t, g, 1, ring)
	passAll(g)

	if !controls(g, 0, ring) {
		t.Fatalf("Permanents(0) = %q, want Sol Ring player 0's", permanentNames(g, 0))
	}
	mustPassUntil(t, g, 4, engine.StepEnd)
	if !controls(g, 0, ring) {
		t.Errorf("Permanents(0) = %q, want Sol Ring still theirs at the end of turn 4: their next turn is the fifth", permanentNames(g, 0))
	}
	mustPassUntil(t, g, 5, engine.StepEnd)
	if !controls(g, 0, ring) {
		t.Errorf("Permanents(0) = %q, want Sol Ring still theirs during their next turn", permanentNames(g, 0))
	}
	mustPassUntil(t, g, 6, engine.StepUpkeep)
	if !controls(g, 1, ring) {
		t.Errorf("Permanents(1) = %q, want Sol Ring back with player 1 once their next turn ended", permanentNames(g, 1))
	}
}

// TestRule605_1a_TreasureNabberTriggersForAnArtifactLandTappedForMana checks 605.1a, 603.2: a land that is also an artifact is an artifact an opponent taps for mana.
func TestRule605_1a_TreasureNabberTriggersForAnArtifactLandTappedForMana(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Treasure Nabber")
	seat := engine.PutOntoBattlefield(g, 1, "Seat of the Synod")
	g.PassPriority()
	mustTapForMana(t, g, 1, seat)
	passAll(g)

	if !controls(g, 0, seat) {
		t.Errorf("Permanents(0) = %q, Permanents(1) = %q, want Seat of the Synod player 0's", permanentNames(g, 0), permanentNames(g, 1))
	}
	if got := g.ManaInPool(1, engine.ColorBlue); got != 1 {
		t.Errorf("blue mana in player 1's pool = %d, want 1", got)
	}
}

// TestRule611_2a_TreasureNabberTriggeredRightBeforeItsControllersTurnEndsWithThatTurn checks 611.2a: triggered on the turn before its controller's, "until the end of your next turn"
// is the end of the turn that follows at once.
func TestRule611_2a_TreasureNabberTriggeredRightBeforeItsControllersTurnEndsWithThatTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Treasure Nabber")
	ring := engine.PutOntoBattlefield(g, 0, "Sol Ring")
	mustTapForMana(t, g, 0, ring)
	passAll(g)
	if !controls(g, 1, ring) {
		t.Fatalf("Permanents(1) = %q, want Sol Ring player 1's", permanentNames(g, 1))
	}

	mustPassUntil(t, g, 3, engine.StepUpkeep)

	if !controls(g, 0, ring) {
		t.Errorf("Permanents(0) = %q, want Sol Ring back with player 0 once player 1's next turn, the one that followed, ended", permanentNames(g, 0))
	}
}

// TestRule106_12a_AnArtifactThatAddsNoManaIsNotTappedForMana checks 106.12a, 903.4f: Arcane Signet, tapped by a player without a commander, adds nothing, so Treasure Nabber doesn't trigger.
func TestRule106_12a_AnArtifactThatAddsNoManaIsNotTappedForMana(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Treasure Nabber")
	signet := engine.PutOntoBattlefield(g, 1, "Arcane Signet")
	g.PassPriority()
	mustTapForMana(t, g, 1, signet)

	if tapped, _ := g.IsTapped(signet); !tapped {
		t.Errorf("IsTapped(Arcane Signet) = false, want true: its ability was activated")
	}
	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %q, want none: no mana was produced", names(g, got))
	}
}

// TestRule106_12a_TreasureNabberTriggersForATreasureSacrificedForItsMana checks 106.12a, 605.3b, 608.2h: an opponent's Treasure is tapped and sacrificed, the cost of its mana ability, before the ability resolves
// and adds the mana. It was an artifact tapped for mana as it last existed, so Treasure Nabber triggers.
func TestRule106_12a_TreasureNabberTriggersForATreasureSacrificedForItsMana(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 1, nil, model.TreasureToken())
	engine.PutOntoBattlefield(g, 0, "Treasure Nabber")
	treasure := engine.PutTokenOntoBattlefield(g, 1, treasureName)

	if err := g.TapForMana(1, treasure, engine.ManaChoice{Color: engine.ColorRed}); err != nil {
		t.Fatalf("TapForMana(1, Treasure, red) returned unexpected error: %v", err)
	}

	if o, _ := g.Object(treasure); controls(g, 1, treasure) || !o.Tapped {
		t.Errorf("the Treasure as it last existed = %+v, Permanents(1) = %q, want it tapped and sacrificed", o, permanentNames(g, 1))
	}
	if got := names(g, g.Stack()); !slices.Equal(got, []string{"Treasure Nabber"}) {
		t.Errorf("Stack() = %q, want Treasure Nabber's ability", got)
	}
}

// ensoulArtifact is Ensoul Artifact: "Enchant artifact. Enchanted artifact is a creature with base power and toughness 5/5 in addition to its other types".
func ensoulArtifact() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Ensoul Artifact", ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlue: 1}},
		Types: model.NewTypeSet(model.CardTypeEnchantment), Subtypes: model.ListOf("Aura"), Enchant: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact)},
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
			Mods:    []model.Mod{model.AddTypes{Types: model.NewTypeSet(model.CardTypeCreature)}, model.SetPT{PT: model.Fixed(model.PT{Power: 5, Toughness: 5})}},
		}}},
	})
}

// bloodArtist is Blood Artist: "Whenever this creature or another creature dies, target player loses 1 life and you gain 1 life".
func bloodArtist() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Blood Artist", ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlack: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Vampire"), Power: 0, Toughness: 1,
		Abilities: []model.Ability{model.Whenever(model.Dies(model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})),
			model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) {
				ctx.LoseLife(1, players...)
				ctx.GainLife(1, ctx.You())
			}))},
	})
}

// TestRule106_12a_AManaAbilitysCostIsPaidBeforeItsPermanentIsTappedForMana checks 106.12a, 605.3b, 603.3b: an opponent's Treasure that Ensoul Artifact makes a creature dies as the cost of its mana ability is paid,
// and is tapped for mana once the ability resolves, so Blood Artist triggers before Treasure Nabber. Their controller may order them as they like, and DefaultChooser keeps the order they triggered in.
func TestRule106_12a_AManaAbilitysCostIsPaidBeforeItsPermanentIsTappedForMana(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 1, nil, model.TreasureToken(), ensoulArtifact(), bloodArtist())
	engine.PutOntoBattlefield(g, 0, "Treasure Nabber")
	engine.PutOntoBattlefield(g, 0, "Blood Artist")
	treasure := engine.PutTokenOntoBattlefield(g, 1, treasureName)
	engine.Attach(g, engine.PutOntoBattlefield(g, 1, "Ensoul Artifact"), treasure)
	mustPassUntil(t, g, 2+g.PlayerCount(), engine.StepPrecombatMain) // the Treasure is a creature with {T} (302.6)
	if err := g.TapForMana(1, treasure, engine.ManaChoice{Color: engine.ColorRed}); err != nil {
		t.Fatalf("TapForMana(1, the Treasure) returned unexpected error: %v", err)
	}

	if got, want := names(g, g.Stack()), []string{"Blood Artist", "Treasure Nabber"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %q, want %q, the last on top", got, want)
	}
}
