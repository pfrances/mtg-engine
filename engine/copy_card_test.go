package engine_test

// A permanent that enters as a copy of a card in a graveyard (707.2, 707.5, 614.12a).

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule707_5_ACopyOfAPermanentOffersNoCardInAGraveyard checks 707.5: a permanent entering as a copy of a creature on the battlefield isn't offered a creature card.
func TestRule707_5_ACopyOfAPermanentOffersNoCardInAGraveyard(t *testing.T) {
	t.Parallel()

	clone := model.Permanent(model.CopiableValues{
		Name: "Mimic", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.MayEnterAsCopy("You may have Mimic enter as a copy of a creature on the battlefield.",
			model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}, nil)},
	})
	var options []model.ObjectID
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		for _, o := range c.Options {
			options = append(options, o.Object)
		}
		return nil
	}})
	bears := engine.PutOntoBattlefield(g, 0, bearsName)
	engine.PutInGraveyard(g, 0, "Hill Giant")

	mustCastFree(t, g, clone)

	if want := []model.ObjectID{bears}; !slices.Equal(options, want) {
		t.Errorf("options to copy = %v, want %v", options, want)
	}
}

// TestRule707_2_ItMayCopyACreatureCardInAnyGraveyard checks 707.2, 707.5: the creature cards of each graveyard are offered, neither a creature on the battlefield nor
// another kind of card, and the permanent has the values of the one chosen, which stays in its graveyard.
func TestRule707_2_ItMayCopyACreatureCardInAnyGraveyard(t *testing.T) {
	t.Parallel()

	var options []model.ObjectID
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionCopy {
			return nil
		}
		for _, o := range c.Options {
			options = append(options, o.Object)
		}
		return []int{len(c.Options) - 1}
	}})
	engine.PutOntoBattlefield(g, 0, "Typhoid Rats")
	engine.PutInGraveyard(g, 0, bearsName)
	engine.PutInGraveyard(g, 1, "Glorious Anthem")
	engine.PutInGraveyard(g, 1, "Hill Giant")

	mustCastFree(t, g, graveyardMimic())
	permanents := g.Permanents(0)
	id := permanents[len(permanents)-1]

	if want := []model.ObjectID{g.Graveyard(0)[0], g.Graveyard(1)[1]}; !slices.Equal(options, want) {
		t.Errorf("options to copy = %v, want %v: the creature cards in graveyards", options, want)
	}
	if got := g.Name(id); got != "Hill Giant" || g.Power(id) != 3 {
		t.Errorf("Name = %q with power %d, want a copy of Hill Giant", got, g.Power(id))
	}
	if got := len(g.Graveyard(1)); got != 2 {
		t.Errorf("len(Graveyard(1)) = %d, want 2: the card copied stays there", got)
	}
}

// TestRule614_12a_ItMayCopyACardThatEntersWithIt checks 614.12a: a Hill Giant and Mimic return from graveyards at once, the Giant moving first; the choice is made before
// either enters, so the Giant's card is still offered.
func TestRule614_12a_ItMayCopyACardThatEntersWithIt(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, engine.DefaultChooser{})
	engine.PutInGraveyard(g, 0, "Hill Giant")
	mustCastFree(t, g, graveyardMimic()) // a 3/3 copy of the Giant, which dies to the damage and returns to its own card
	engine.MarkDamage(g, g.Permanents(0)[0], 3)
	engine.PerformStateBasedActions(g)

	mustCastFree(t, g, massRaise())

	permanents := g.Permanents(0)
	if got := names(g, permanents); len(got) != 2 || got[0] != "Hill Giant" || got[1] != "Hill Giant" {
		t.Errorf("Permanents(0) = %q, want the Giant and Mimic as a copy of it", got)
	}
}

// graveyardMimic is a 1/1 creature that may enter as a copy of a creature card in a graveyard.
func graveyardMimic() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Mimic", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.MayEnterAsCopyOfCard("You may have Mimic enter as a copy of a creature card in a graveyard.",
			model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}, nil)},
	})
}

// massRaise is a free sorcery that returns every creature card of every graveyard to the battlefield at once.
func massRaise() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name: "Mass Raise",
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			var cards []model.ObjectID
			for _, p := range ctx.Players() {
				cards = append(cards, ctx.Graveyard(p, model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})...)
			}
			ctx.PutOntoBattlefield(model.Entering{Under: model.OwnersControl{}}, cards...)
		})}},
	})
}

// TestRule700_4_AnEffectMayAskWhichCardsDiedThisTurn checks 700.4, 400.7: of the creature cards in graveyards, the one put there from the battlefield this turn is
// offered, neither one put there from elsewhere nor, later, any.
func TestRule700_4_AnEffectMayAskWhichCardsDiedThisTurn(t *testing.T) {
	t.Parallel()

	var offered []string
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionCopy {
			chosen, _ := engine.DefaultChooser{}.Choose(v, c) // the cleanup step's discard
			return chosen
		}
		for _, o := range c.Options {
			offered = append(offered, v.Name(o.Object))
		}
		return nil
	}})
	engine.PutInGraveyard(g, 0, bearsName)
	engine.MarkDamage(g, engine.PutOntoBattlefield(g, 0, "Hill Giant"), 3)
	engine.PerformStateBasedActions(g)

	mustCastFree(t, g, deathMimic())
	if want := []string{"Hill Giant"}; !slices.Equal(offered, want) {
		t.Errorf("offered this turn = %q, want %q", offered, want)
	}

	offered = nil
	mustPassUntil(t, g, g.Turn()+g.PlayerCount(), model.StepPrecombatMain)
	mustCastFree(t, g, deathMimic())
	if len(offered) != 0 {
		t.Errorf("offered a turn of each player later = %q, want none", offered)
	}
}

// deathMimic is a 1/1 creature that may enter as a copy of a creature card in a graveyard that was put there from the battlefield this turn.
func deathMimic() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Death Mimic", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.MayEnterAsCopyOfCard("You may have Death Mimic enter as a copy of a creature card in a graveyard that died this turn.",
			model.ObjectFilter{
				Types: model.NewTypeSet(model.CardTypeCreature),
				Where: func(v model.View, o model.Object) bool { return v.DiedThisTurn(o.ID) },
			}, nil)},
	})
}

// TestRule611_2a_ACopyUntilEndOfTurnLeavesTheLastingOneUnderIt checks 707.5, 611.2a, 514.2: Clever Impersonator enters as a copy of Cursed Mirror, and by the Mirror's ability
// then becomes a copy of Hill Giant until end of turn: on the next turn it is the Cursed Mirror it was copying, not itself.
func TestRule611_2a_ACopyUntilEndOfTurnLeavesTheLastingOneUnderIt(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionCopy {
			chosen, _ := engine.DefaultChooser{}.Choose(v, c) // the cleanup step's discard
			return chosen
		}
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return v.Name(o.Object) != bearsName })}
	}})
	engine.PutCardOntoBattlefield(g, 0, cursedMirror())
	engine.PutOntoBattlefield(g, 0, "Hill Giant")

	impersonator := engine.PutCardInHand(g, 0, cleverImpersonator())
	for range 4 {
		engine.AddMana(g, 0, model.ColorBlue)
	}
	if err := g.CastSpell(0, impersonator, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Clever Impersonator) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	permanents := g.Permanents(0)
	copied := permanents[len(permanents)-1]
	if got := g.Name(copied); got != "Hill Giant" {
		t.Fatalf("Name = %q, want Hill Giant", got)
	}
	mustPassUntil(t, g, g.Turn()+1, model.StepUpkeep)

	if got := g.Name(copied); got != "Cursed Mirror" {
		t.Errorf("Name = %q a turn later, want Cursed Mirror", got)
	}
}

// cursedMirror is Cursed Mirror, without its mana ability:
//
//	As this artifact enters, you may have it become a copy of any creature on the battlefield until end of turn, except it has haste.
func cursedMirror() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Cursed Mirror", ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorRed: 1}},
		Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.MayEnterAsCopyUntil(model.UntilEndOfTurn,
			"As this artifact enters, you may have it become a copy of any creature on the battlefield until end of turn, except it has haste.",
			model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}, func(v *model.CopiableValues) { v.Keywords |= model.NewKeywordSet(model.KeywordHaste) })},
	})
}
