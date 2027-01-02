package engine_test

import (
	"cmp"
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule702_51a_ConvokeTapsCreaturesForGenericAndColoredMana checks "For each colored mana in this spell's total cost, you may tap an untapped creature of that color
// you control rather than pay that mana. For each generic mana in this spell's total cost, you may tap an untapped creature you control rather than pay that mana.",
// with Ephemeral Shields, which costs {1}{W}, and with Gather Courage, which costs {G}: a creature under summoning sickness convokes, as 302.6 holds {T} abilities and attacks only.
func TestRule702_51a_ConvokeTapsCreaturesForGenericAndColoredMana(t *testing.T) {
	t.Parallel()

	lions, bears := engine.Permanent{Card: savannahLions}, engine.Permanent{Card: "Grizzly Bears"}
	tests := []struct {
		name        string
		card        string // Ephemeral Shields if empty
		battlefield []engine.Permanent
		want        error
	}{
		{name: "creatures pay it all", battlefield: []engine.Permanent{lions, bears}},
		{name: "no creature of another color pays the colored mana", battlefield: []engine.Permanent{bears, bears}, want: engine.ErrNotEnoughMana},
		{name: "a tapped creature isn't untapped", battlefield: []engine.Permanent{bears, {Card: savannahLions, Tapped: true}}, want: engine.ErrNotEnoughMana},
		{name: "an opponent's creature isn't yours", battlefield: []engine.Permanent{bears, {Card: savannahLions, Owner: 1, EnteredUnder: 1}}, want: engine.ErrNotEnoughMana},
		{name: "a land is no creature", battlefield: []engine.Permanent{lions, {Card: "Mountain", Tapped: true}}, want: engine.ErrNotEnoughMana},
		{name: "a summoning sick creature", battlefield: []engine.Permanent{{Card: savannahLions, SummoningSick: true}, bears}},
		{name: "a creature makes mana of another color than it convokes for", card: gatherCourage, battlefield: []engine.Permanent{{Card: elvesOfDeepShadow}}},
		{name: "a creature is tapped for its mana, not to convoke", battlefield: []engine.Permanent{{Card: avacynsPilgrim}, bears}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			card := cmp.Or(tc.card, ephemeralShields)
			g := mustConvokeGameOf(t, card, nil, tc.battlefield...)

			err := g.CastSpell(0, g.Hand(0)[0], onACreature(g))

			if !errors.Is(err, tc.want) {
				t.Errorf("CastSpell(0, %s) returned error %v, want %v", card, err, tc.want)
			}
		})
	}
}

// TestRule702_51a_ConvokeIsAChoiceOfTheCreaturesAndTheManaTheyPay checks "you may tap": the caster picks the creatures, one at a time, and which mana each pays.
func TestRule702_51a_ConvokeIsAChoiceOfTheCreaturesAndTheManaTheyPay(t *testing.T) {
	t.Parallel()

	chooser := &convokeFirst{}
	plains := engine.Permanent{Card: "Plains"}
	g := mustConvokeGame(t, chooser, plains, plains, engine.Permanent{Card: savannahLions})

	if err := g.CastSpell(0, g.Hand(0)[0], onACreature(g)); err != nil {
		t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", ephemeralShields, err)
	}

	creature := g.Permanents(0)[2]
	want := []choices.Option{{Kind: choices.OptionKindObject, Object: creature, Color: model.ColorWhite}, {Kind: choices.OptionKindObject, Object: creature}}
	if !slices.Equal(chooser.options, want) {
		t.Errorf("the options = %v, want %v", chooser.options, want)
	}
	if chooser.least != 0 {
		t.Errorf("the least asked for = %d, want 0: the lands pay it all", chooser.least)
	}
	if object, _ := g.Object(creature); !object.Tapped {
		t.Error("the creature is untapped, want it tapped: it was chosen")
	}
}

// TestRule702_51a_ConvokeTapsAreCompulsoryWhileTheCostIsUnpayableWithout checks that the caster, who may decline a tap, must make one while their mana can't pay what is left,
// and that engine.DefaultChooser is offered the creatures that make no mana first, so that it keeps a mana creature it doesn't need.
func TestRule702_51a_ConvokeTapsAreCompulsoryWhileTheCostIsUnpayableWithout(t *testing.T) {
	t.Parallel()

	chooser := &convokeFirst{}
	pilgrim, lions, bears := engine.Permanent{Card: avacynsPilgrim}, engine.Permanent{Card: savannahLions}, engine.Permanent{Card: "Grizzly Bears"}
	g := mustConvokeGame(t, chooser, pilgrim, lions, bears)

	if err := g.CastSpell(0, g.Hand(0)[0], onACreature(g)); err != nil {
		t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", ephemeralShields, err)
	}

	if chooser.least != 1 {
		t.Errorf("the least asked for = %d, want 1: the creatures pay what no land does", chooser.least)
	}
	if first := chooser.options[0].Object; first == g.Permanents(0)[0] {
		t.Errorf("the first option = %d, the mana creature, want one that makes no mana", first)
	}
}

// TestRule702_51a_ConvokePaysTheGenericManaOfX checks that {X} is generic mana the creatures pay, so that they raise the value of X its caster can announce.
func TestRule702_51a_ConvokePaysTheGenericManaOfX(t *testing.T) {
	t.Parallel()

	merfolk := engine.Permanent{Card: pearlTridentMerfolk}
	g := mustConvokeGameOf(t, transcendentMessage, nil, engine.Permanent{Card: "Island"}, merfolk, merfolk, merfolk, merfolk, merfolk)

	got := g.CastOptions(0, g.Hand(0)[0], engine.CastChoices{}).X

	if want := []int{0, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("CastOptions(0, %s).X = %v, want %v", transcendentMessage, got, want)
	}
}

// TestRule609_4b_ManaOfAnyColorLeavesColoredManaToTheCreaturesOfItsColor checks "it doesn't change that cost": under the "mana of any color" of Chromatic Orrery, a colored mana
// of the cost is still convoked only by a creature of that color, and improvise, which pays generic mana, never pays it (702.51a, 702.126a). Chief Engineer gives Vault Skirge convoke.
func TestRule609_4b_ManaOfAnyColorLeavesColoredManaToTheCreaturesOfItsColor(t *testing.T) {
	t.Parallel()

	orrery := engine.Permanent{Card: "Chromatic Orrery", Tapped: true}
	lions, bears := engine.Permanent{Card: savannahLions}, engine.Permanent{Card: "Grizzly Bears"}
	merfolk, rats := engine.Permanent{Card: pearlTridentMerfolk}, engine.Permanent{Card: "Typhoid Rats"}
	tests := []struct {
		name        string
		card        string
		battlefield []engine.Permanent
		life        int // 20 if 0
		want        error
	}{
		{name: "a creature of the color", card: ephemeralShields, battlefield: []engine.Permanent{orrery, lions, bears}},
		{name: "no creature of another color", card: ephemeralShields, battlefield: []engine.Permanent{orrery, bears, bears}, want: engine.ErrNotEnoughMana},
		{name: "mana of another color, and a creature for the generic mana", card: ephemeralShields, battlefield: []engine.Permanent{orrery, {Card: "Mountain"}, bears}},
		{name: "a creature of a color of a hybrid symbol", card: merrowSkyswimmer, battlefield: []engine.Permanent{orrery, merfolk, merfolk, rats, rats, rats}},
		{name: "no creature of another color than a hybrid symbol's", card: merrowSkyswimmer, battlefield: []engine.Permanent{orrery, rats, rats, rats, rats, rats}, want: engine.ErrNotEnoughMana},
		{name: "no creature of another color than a Phyrexian symbol's, which leaves it to life the caster lacks", card: vaultSkirge, battlefield: []engine.Permanent{orrery, {Card: chiefEngineer}, lions}, life: 1, want: engine.ErrNotEnoughLife},
		{name: "improvise", card: improvisedSpell, battlefield: []engine.Permanent{orrery, {Card: improviseThopter}, {Card: improviseThopter}, {Card: improviseThopter}}, want: engine.ErrNotEnoughMana},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, append(convokeCards(), improviseCards()...)...)}, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: cmp.Or(tc.life, 20), Hand: []string{tc.card}}, {Life: 20}},
				Battlefield: tc.battlefield,
			})

			err := g.CastSpell(0, g.Hand(0)[0], onACreature(g))

			if !errors.Is(err, tc.want) {
				t.Errorf("CastSpell(0, %s) returned error %v, want %v", tc.card, err, tc.want)
			}
		})
	}
}

// TestRule702_51a_ConvokeTapsACreatureWhoseFreeManaWouldDamageItsController checks that a creature is tapped to convoke although it could make the mana it would pay, when that
// mana deals damage to a caster who has no life to spare beside the cost's (119.4): at 2 life, which pays the {B/P} of Vault Skirge, the Elves of Deep Shadow, black under
// Darkest Hour, convokes the {1} rather than add {B}. Chief Engineer gives Vault Skirge convoke.
func TestRule702_51a_ConvokeTapsACreatureWhoseFreeManaWouldDamageItsController(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, convokeCards()...)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 2, Hand: []string{vaultSkirge}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: chiefEngineer, Tapped: true}, {Card: darkestHour}, {Card: elvesOfDeepShadow}},
	})

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Errorf("CastSpell(0, %s) returned unexpected error: %v", vaultSkirge, err)
	}
}

// TestRule702_51c_AnArtifactTappedToImproviseDidNotConvokeTheSpell checks "A creature tapped to pay for mana in a spell's total cost this way is said to have convoked that spell",
// with Lethal Scheme, to which Inspiring Statuary gives improvise: the Bears that convoked it connives, and the Statuary tapped to improvise it doesn't.
func TestRule702_51c_AnArtifactTappedToImproviseDidNotConvokeTheSpell(t *testing.T) {
	t.Parallel()

	swamp := engine.Permanent{Card: "Swamp"}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, convokeCards()...)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{lethalScheme}, Library: engine.NewLibrary("Forest", "Forest")}, {Life: 20}},
		Battlefield: []engine.Permanent{swamp, swamp, {Card: inspiringStatuary}, {Card: "Grizzly Bears"}, {Card: "Typhoid Rats", Owner: 1, EnteredUnder: 1}},
	})
	statuary := g.Permanents(0)[2]
	rats := model.TargetObject(g.Permanents(1)[0])

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{rats}}}); err != nil {
		t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", lethalScheme, err)
	}
	mustPass(t, g, 0)
	mustPass(t, g, 1)

	if o, _ := g.Object(statuary); !o.Tapped {
		t.Error("Inspiring Statuary is untapped, want it tapped: it improvised the spell")
	}
	if got := len(g.Graveyard(0)); got != 2 {
		t.Errorf("len(Graveyard(0)) = %d, want 2: the spell, and the card the Bears discarded to connive", got)
	}
}

const (
	lethalScheme        = "Lethal Scheme"
	inspiringStatuary   = "Inspiring Statuary"
	ephemeralShields    = "Ephemeral Shields"
	gatherCourage       = "Gather Courage"
	transcendentMessage = "Transcendent Message"
	merrowSkyswimmer    = "Merrow Skyswimmer"
	vaultSkirge         = "Vault Skirge"
	savannahLions       = "Savannah Lions"
	pearlTridentMerfolk = "Merfolk of the Pearl Trident"
	avacynsPilgrim      = "Avacyn's Pilgrim"
	elvesOfDeepShadow   = "Elves of Deep Shadow"
	chiefEngineer       = "Chief Engineer"
	darkestHour         = "Darkest Hour"
)

// onACreature targets a creature of player 0 with the card they hold, if it is one of these tests' with a target.
func onACreature(g *engine.Game) engine.CastChoices {
	if card, _ := g.Object(g.Hand(0)[0]); card.Name != ephemeralShields && card.Name != gatherCourage {
		return engine.CastChoices{}
	}
	creatures := slices.DeleteFunc(g.Permanents(0), func(id model.ObjectID) bool {
		permanent, _ := g.Object(id)
		return !permanent.Types.Has(model.CardTypeCreature)
	})
	return engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(creatures[0])}}}
}

// convokeFirst takes the first option of each choice of a creature to convoke with, and records what it was offered at the first.
type convokeFirst struct {
	engine.DefaultChooser

	options []choices.Option
	least   int
}

func (c *convokeFirst) Choose(v engine.PlayerView, choice choices.Choice) (chosen []int, ok bool) {
	if choice.Purpose.Action != model.ActionConvoke {
		return c.DefaultChooser.Choose(v, choice)
	}
	if c.options == nil {
		c.options, c.least = slices.Clone(choice.Options), choice.Least
	}
	return []int{0}, true
}

func mustConvokeGame(t *testing.T, chooser engine.Chooser, battlefield ...engine.Permanent) *engine.Game {
	t.Helper()

	return mustConvokeGameOf(t, ephemeralShields, chooser, battlefield...)
}

// mustConvokeGameOf is a game in which player 0, with the permanents, holds the card in their main phase.
func mustConvokeGameOf(t *testing.T, card string, chooser engine.Chooser, battlefield ...engine.Permanent) *engine.Game {
	t.Helper()

	catalog := mustCatalog(t, append(convokeCards(), improviseCards()...)...)
	return mustStartAt(t, engine.Config{Catalog: catalog, Chooser: chooser}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{card}}, {Life: 20}},
		Battlefield: battlefield,
	})
}

// convokeCards are the printed cards these tests play that no fixture is.
func convokeCards() []*model.OracleCard {
	const convokeText = "Convoke (Your creatures can help cast this spell. Each creature you tap while casting this spell pays for {1} or one mana of that creature's color.)\n"
	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	convoked := func(v model.CopiableValues, effect model.Effect) model.CopiableValues {
		v.Keywords, v.Abilities = model.NewKeywordSet(model.KeywordConvoke), []model.Ability{model.SpellAbility{Effect: effect}}
		v.Oracle = convokeText + v.Oracle
		return v
	}
	onCreature := func(mods ...model.Mod) model.Effect {
		return model.On(model.TargetPermanent(creatures), func(ctx model.Ctx, targets []model.ObjectID) {
			ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: mods})
		})
	}
	creature := func(name string, color model.Color, power int, subtypes model.List[string], abilities ...model.Ability) *model.OracleCard {
		var symbols model.Mana
		symbols[color] = 1
		return model.Permanent(model.CopiableValues{
			Name: name, ManaCost: model.ManaCost{Symbols: symbols}, Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: subtypes,
			Power: power, Toughness: 1, Abilities: abilities,
		})
	}
	return []*model.OracleCard{
		model.Instant(convoked(model.CopiableValues{
			Name: lethalScheme, ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlack: 2}}, Types: model.NewTypeSet(model.CardTypeInstant),
			Oracle: "Destroy target creature or planeswalker. Each creature that convoked this spell connives.",
		}, model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature, model.CardTypePlaneswalker)}), func(ctx model.Ctx, targets []model.ObjectID) {
			ctx.Destroy(targets...)
			ctx.Connive(1, ctx.Convoked()...)
		}))),
		model.Permanent(model.CopiableValues{
			Name: inspiringStatuary, ManaCost: model.ManaCost{Generic: 3}, Types: model.NewTypeSet(model.CardTypeArtifact),
			Oracle: "Nonartifact spells you cast have improvise.",
			Abilities: []model.Ability{model.Static{Effect: model.Continuous{
				Objects: model.Matching{Zones: model.NewZoneSet(model.ZoneStack), Filter: model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeArtifact), Controller: model.You()}},
				Mods:    []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordImprovise)}},
			}}},
		}),
		model.Instant(convoked(model.CopiableValues{
			Name: ephemeralShields, ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 1}}, Types: model.NewTypeSet(model.CardTypeInstant),
			Oracle: "Target creature gains indestructible until end of turn.",
		}, onCreature(model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordIndestructible)}))),
		model.Instant(convoked(model.CopiableValues{
			Name: gatherCourage, ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}}, Types: model.NewTypeSet(model.CardTypeInstant),
			Oracle: "Target creature gets +2/+2 until end of turn.",
		}, onCreature(model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}))),
		model.Instant(convoked(model.CopiableValues{
			Name: transcendentMessage, ManaCost: model.ManaCost{X: 1, Symbols: model.Mana{model.ColorBlue: 4}}, Types: model.NewTypeSet(model.CardTypeInstant),
			Oracle: "Draw X cards.",
		}, model.Do(func(ctx model.Ctx) { ctx.Draw(ctx.X(), ctx.You()) }))),
		model.Permanent(model.CopiableValues{
			Name: merrowSkyswimmer, ManaCost: model.ManaCost{Generic: 3, Hybrid: model.HybridMana{model.HybridSymbolWU: 2}},
			Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Merfolk", "Soldier"), Power: 2, Toughness: 2,
			Keywords: model.NewKeywordSet(model.KeywordConvoke, model.KeywordFlying, model.KeywordVigilance),
			Oracle:   convokeText + "Flying, vigilance\nWhen this creature enters, create a 1/1 white and blue Merfolk creature token.",
			Abilities: []model.Ability{model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(model.CreatureToken(1, 1, model.NewColors(model.ColorWhite, model.ColorBlue), "Merfolk"), 1)
			})).Paragraph(2)},
		}),
		model.Permanent(model.CopiableValues{
			Name: vaultSkirge, ManaCost: model.ManaCost{Generic: 1, Phyrexian: model.Mana{model.ColorBlack: 1}},
			Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf("Phyrexian", "Imp"), Power: 1, Toughness: 1,
			Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordLifelink), Oracle: "Flying\nLifelink",
		}),
		creature(savannahLions, model.ColorWhite, 2, model.ListOf("Cat")),
		creature(pearlTridentMerfolk, model.ColorBlue, 1, model.ListOf("Merfolk")),
		creature(avacynsPilgrim, model.ColorGreen, 1, model.ListOf("Human", "Monk"), model.AddsMana(model.Mana{model.ColorWhite: 1})),
		creature(elvesOfDeepShadow, model.ColorGreen, 1, model.ListOf("Elf", "Druid"),
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorBlack: 1}, Damage: 1}),
		model.Permanent(model.CopiableValues{
			Name: chiefEngineer, ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlue: 1}},
			Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Vedalken", "Artificer"), Power: 1, Toughness: 3,
			Oracle: "Artifact spells you cast have convoke.",
			Abilities: []model.Ability{model.Static{Effect: model.Continuous{
				Objects: model.Matching{Zones: model.NewZoneSet(model.ZoneStack), Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact), Controller: model.You()}},
				Mods:    []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordConvoke)}},
			}}},
		}),
		model.Permanent(model.CopiableValues{
			Name: darkestHour, ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}}, Types: model.NewTypeSet(model.CardTypeEnchantment),
			Oracle: "All creatures are black.",
			Abilities: []model.Ability{model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: creatures},
				Mods:    []model.Mod{model.SetColors{Colors: model.NewColors(model.ColorBlack)}},
			}}},
		}),
	}
}
