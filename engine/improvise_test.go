package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule702_126a_ImproviseTapsArtifactsForGenericManaOnly checks "For each generic mana in this spell's total cost, you may tap an untapped artifact you control
// rather than pay that mana": not a colored mana, and no artifact that is tapped or another player's.
func TestRule702_126a_ImproviseTapsArtifactsForGenericManaOnly(t *testing.T) {
	t.Parallel()

	mountain, thopter := engine.Permanent{Card: "Mountain"}, engine.Permanent{Card: improviseThopter}
	tests := []struct {
		name        string
		battlefield []engine.Permanent
		want        error
	}{
		{name: "colored mana from a land, generic from artifacts", battlefield: []engine.Permanent{mountain, thopter, thopter, thopter}},
		{name: "no artifact pays the colored mana", battlefield: []engine.Permanent{thopter, thopter, thopter, thopter}, want: engine.ErrNotEnoughMana},
		{name: "a tapped artifact isn't untapped", battlefield: []engine.Permanent{mountain, thopter, thopter, {Card: improviseThopter, Tapped: true}}, want: engine.ErrNotEnoughMana},
		{name: "an opponent's artifact isn't yours", battlefield: []engine.Permanent{mountain, thopter, thopter, {Card: improviseThopter, Owner: 1, EnteredUnder: 1}}, want: engine.ErrNotEnoughMana},
		{name: "an artifact creature that is summoning sick", battlefield: []engine.Permanent{mountain, thopter, thopter, {Card: improviseThopter, SummoningSick: true}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustImproviseGame(t, nil, tc.battlefield...)

			err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{})

			if !errors.Is(err, tc.want) {
				t.Errorf("CastSpell(0, %s) returned error %v, want %v", improvisedSpell, err, tc.want)
			}
		})
	}
}

// TestRule702_126a_ImproviseNeverTapsASourceTheManaNeeds checks that an artifact that makes mana is tapped for it, not improvised, if improvising it would leave the cost unpaid,
// and that one whose mana takes mana, a signet's, or adds none (107.1b), Arcane Signet's with no commander (903.4f), may be improvised.
func TestRule702_126a_ImproviseNeverTapsASourceTheManaNeeds(t *testing.T) {
	t.Parallel()

	mountain, thopter := engine.Permanent{Card: "Mountain"}, engine.Permanent{Card: improviseThopter}
	tests := []struct {
		name        string
		battlefield []engine.Permanent
	}{
		{name: "a source of two mana is tapped for them", battlefield: []engine.Permanent{mountain, {Card: "Sol Ring"}, thopter}},
		{name: "a signet improvises", battlefield: []engine.Permanent{mountain, {Card: "Azorius Signet"}, thopter, thopter}},
		{name: "a source that adds no mana improvises", battlefield: []engine.Permanent{mountain, {Card: "Arcane Signet"}, thopter, thopter}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustImproviseGame(t, nil, tc.battlefield...)

			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
				t.Errorf("CastSpell(0, %s) returned unexpected error: %v", improvisedSpell, err)
			}
		})
	}
}

// TestRule702_126a_ImproviseIsAChoiceOfTheArtifacts checks "you may tap": the caster picks them, none if their other mana pays it all.
func TestRule702_126a_ImproviseIsAChoiceOfTheArtifacts(t *testing.T) {
	t.Parallel()

	chooser := &improviseNone{}
	mountain := engine.Permanent{Card: "Mountain"}
	g := mustImproviseGame(t, chooser, mountain, mountain, mountain, mountain, engine.Permanent{Card: improviseThopter})

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", improvisedSpell, err)
	}

	if got, want := chooser.asked, []int{0}; !slices.Equal(got, want) { // one choice, of at least none
		t.Errorf("the least artifacts asked for = %v, want %v", got, want)
	}
	thopter, _ := g.Object(g.Permanents(0)[4])
	if thopter.Tapped {
		t.Error("the artifact is tapped, want it untapped: none was chosen")
	}
}

// TestRule702_126a_ImprovisePaysTheGenericManaOfX checks that {X} is generic mana the artifacts pay, so that they raise the value of X its caster can announce.
func TestRule702_126a_ImprovisePaysTheGenericManaOfX(t *testing.T) {
	t.Parallel()

	thopter := engine.Permanent{Card: improviseThopter}
	g := mustImproviseGameOf(t, improvisedX, nil, engine.Permanent{Card: "Swamp"}, thopter, thopter)

	got := g.CastOptions(0, g.Hand(0)[0], engine.CastChoices{}).X

	if want := []int{0, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("CastOptions(0, %s).X = %v, want %v", improvisedX, got, want)
	}
}

const (
	improvisedSpell  = "Sweatworks Brawler"
	improvisedX      = "Battle at the Bridge"
	improviseThopter = "Ornithopter"
)

// improviseNone improvises nothing when it may, and records the least it is asked to.
type improviseNone struct {
	engine.DefaultChooser

	asked []int
}

func (c *improviseNone) Choose(v engine.PlayerView, choice choices.Choice) (chosen []int, now bool) {
	if choice.Purpose.Action != model.ActionImprovise {
		return c.DefaultChooser.Choose(v, choice)
	}
	c.asked = append(c.asked, choice.Least)
	return nil, true
}

func mustImproviseGame(t *testing.T, chooser engine.Chooser, battlefield ...engine.Permanent) *engine.Game {
	t.Helper()

	return mustImproviseGameOf(t, improvisedSpell, chooser, battlefield...)
}

// mustImproviseGameOf is a game in which player 0, with the permanents, holds the card in their main phase.
func mustImproviseGameOf(t *testing.T, card string, chooser engine.Chooser, battlefield ...engine.Permanent) *engine.Game {
	t.Helper()

	catalog := mustCatalog(t, improviseCards()...)
	return mustStartAt(t, engine.Config{Catalog: catalog, Chooser: chooser}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{card}}, {Life: 20}},
		Battlefield: battlefield,
	})
}

// improviseCards are the printed cards these tests play that no fixture is.
func improviseCards() []*model.OracleCard {
	const improviseText = "Improvise (Your artifacts can help cast this spell. Each artifact you tap after you're done activating mana abilities pays for {1}.)\n"
	return []*model.OracleCard{
		model.Permanent(model.CopiableValues{
			Name: "Sol Ring", ManaCost: model.ManaCost{Generic: 1}, Types: model.NewTypeSet(model.CardTypeArtifact), Oracle: "{T}: Add {C}{C}.",
			Abilities: []model.Ability{model.AddsMana(model.Mana{model.ColorColorless: 2})},
		}),
		model.Permanent(model.CopiableValues{
			Name: improvisedSpell, ManaCost: model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorRed: 1}},
			Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Human", "Artificer"), Power: 3, Toughness: 3,
			Keywords: model.NewKeywordSet(model.KeywordImprovise, model.KeywordMenace),
			Oracle:   improviseText + "Menace",
		}),
		model.Sorcery(model.CopiableValues{
			Name: improvisedX, ManaCost: model.ManaCost{X: 1, Symbols: model.Mana{model.ColorBlack: 1}},
			Types: model.NewTypeSet(model.CardTypeSorcery), Keywords: model.NewKeywordSet(model.KeywordImprovise),
			Oracle: improviseText + "Target creature gets -X/-X until end of turn. You gain X life.",
			Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}), func(ctx model.Ctx, targets []model.ObjectID) {
				x := ctx.X()
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: -x, Toughness: -x})}}})
				ctx.GainLife(x, ctx.You())
			})}},
		}),
		model.Permanent(model.CopiableValues{
			Name: improviseThopter, Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf("Thopter"), Toughness: 2,
			Keywords: model.NewKeywordSet(model.KeywordFlying), Oracle: "Flying",
		}),
	}
}
