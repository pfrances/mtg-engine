package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule601_2b_XIsAskedForTheAdditionalCostListed checks 601.2b, 107.3a: the player who performs the cast of a spell with "pay 1 life or pay X life",
// listed with "pay X life", is asked X up to their life.
func TestRule601_2b_XIsAskedForTheAdditionalCostListed(t *testing.T) {
	t.Parallel()

	offering := model.Instant(model.CopiableValues{
		Name: "Blood Offering", Types: model.NewTypeSet(model.CardTypeInstant),
		AdditionalCostChoice: []model.Cost{{Life: 1}, {XLife: 1}},
		Abilities:            []model.Ability{model.SpellAbility{Effect: model.Do(func(model.Ctx) {})}},
	})
	rec := &asked{}
	g := newPlayerGame(t, 0, rec, offering)
	card := engine.PutInHand(g, 0, "Blood Offering")[0]
	engine.SetLife(g, 0, 2)
	actions := g.Actions(0)
	forX := slices.IndexFunc(actions, func(a engine.Action) bool { return a.Object == card && a.AdditionalChoice == 1 })
	if forX < 0 {
		t.Fatalf("Actions(0) = %+v, want the cast of Blood Offering paying X life", actions)
	}

	mustPerform(t, g, actions[forX])

	if got, want := numbers(rec.about(model.ActionChooseX)), []int{0, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("X offered = %v, want %v", got, want)
	}
}

// TestRule608_2g_TheChoicesOfASpellCastDuringAResolutionAreAskedAboutTheResolvingSpellOrTheCard checks 601.2b, 608.2g: of a modal spell with replicate cast as another
// spell resolves, how many times it is replicated is asked about that spell, and its mode about its card, as with priority.
func TestRule608_2g_TheChoicesOfASpellCastDuringAResolutionAreAskedAboutTheResolvingSpellOrTheCard(t *testing.T) {
	t.Parallel()

	var card model.ObjectID
	caster := instant("Test Caster", model.Do(func(ctx model.Ctx) { ctx.MayCastWithoutPaying(card, model.AtLeast(0)) }))
	charm := model.Instant(model.CopiableValues{
		Name: "Replicated Charm", Types: model.NewTypeSet(model.CardTypeInstant),
		Abilities: []model.Ability{model.SpellAbility{Effect: destroyOrGain()}, model.Replicate(redMana())},
	})
	rec := &asked{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionChooseMode {
			return []int{1}
		}
		return nil
	}}
	g := newPlayerGame(t, 0, rec, caster, charm)
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutInGraveyard(g, 0, "Replicated Charm")
	card = g.Graveyard(0)[0]
	engine.AddMana(g, 0, model.ColorRed)

	spell := mustCastWith(t, g, 0, "Test Caster", engine.CastChoices{})
	resolveStack(t, g)

	if got := rec.about(model.ActionChooseTimes).Object; got != spell {
		t.Errorf("the times asked about object %d, want the resolving spell %d", got, spell)
	}
	if got := rec.about(model.ActionChooseMode).Object; got != card {
		t.Errorf("the mode asked about object %d, want the spell's card %d", got, card)
	}
}
