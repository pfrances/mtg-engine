package engine_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule113_2c_AnActionNamesItsAbilityWhateverTheObjectGainsOrLoses checks 113.2c: of the two instances of Fire Whip's ability that Grizzly Bears has, the action listed for the second
// performs it once the first Fire Whip is gone, and the action listed for the first is refused rather than performing the second's.
func TestRule113_2c_AnActionNamesItsAbilityWhateverTheObjectGainsOrLoses(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Chooser: targetingPlayer(1)}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Fire Whip", AttachedTo: 1}, engine.Permanent{Card: "Fire Whip", AttachedTo: 1}))
	bears, first := g.Permanents(0)[0], g.Permanents(0)[1]
	listed := listedOf(g, engine.ActionKindActivate, bears)
	if len(listed) != 2 || listed[0].Ability == listed[1].Ability {
		t.Fatalf("Actions(0) lists %+v for Grizzly Bears, want the two instances of Fire Whip's ability told apart", listed)
	}

	mustPerform(t, g, mustListed(t, g, engine.ActionKindActivate, first)) // "Sacrifice this Aura"
	resolveStack(t, g)

	if got, want := abilitiesOf(listedOf(g, engine.ActionKindActivate, bears)), []model.AbilityID{listed[1].Ability}; !slices.Equal(got, want) {
		t.Errorf("abilities listed once one Fire Whip is gone = %+v, want %+v", got, want)
	}
	if err := g.Perform(0, listed[0]); !errors.Is(err, engine.ErrNoActivatedAbility) {
		t.Errorf("Perform() of the ability of the Fire Whip that left error = %v, want %v", err, engine.ErrNoActivatedAbility)
	}
	mustPerform(t, g, listed[1])
	resolveStack(t, g)
	if got := g.Life(1); got != 18 {
		t.Errorf("Life(1) = %d, want 18", got)
	}
}

// TestRule113_2c_AnActionNamesItsManaAbilityWhateverTheObjectLoses checks 113.2c, 605.3a: of the two instances of Cryptolith Rite's ability that Birds of Paradise has,
// the action listed for the second performs it once the first Cryptolith Rite is gone, and the action listed for the first is refused.
func TestRule113_2c_AnActionNamesItsManaAbilityWhateverTheObjectLoses(t *testing.T) {
	t.Parallel()

	var first model.ObjectID
	chooser := &asked{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionTarget {
			return indexes(c, first)
		}
		return nil
	}}
	g := mustAbilityStart(t, chooser, []string{"Birds of Paradise", "Cryptolith Rite", "Cryptolith Rite", "Grizzly Bears", "Island"}, "Banishing Knack")
	birds, bears := g.Permanents(0)[0], g.Permanents(0)[3]
	first = g.Permanents(0)[1]
	listed := listedOf(g, engine.ActionKindMana, birds)
	if len(listed) != 3 || listed[1].Ability == listed[2].Ability {
		t.Fatalf("Actions(0) lists %+v for Birds of Paradise, want its ability and two instances of Cryptolith Rite's", listed)
	}

	mustKnackReturn(t, g, bears)

	if err := g.Perform(0, listed[1]); !errors.Is(err, engine.ErrNoManaAbility) {
		t.Errorf("Perform() of the ability of the Cryptolith Rite that left error = %v, want %v", err, engine.ErrNoManaAbility)
	}
	mustPerform(t, g, listed[2])
	if tapped, _ := g.IsTapped(birds); !tapped {
		t.Error("Birds of Paradise is untapped, want tapped for mana")
	}
}

// TestRule400_7_AnActionIsRefusedForANewObject checks 400.7: the Birds of Paradise returned to its owner's hand and cast again is a new object,
// whose ability has the id the old one's had, and the action listed for the old one is refused.
func TestRule400_7_AnActionIsRefusedForANewObject(t *testing.T) {
	t.Parallel()

	var birds model.ObjectID
	chooser := &asked{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionTarget {
			return indexes(c, birds)
		}
		return nil
	}}
	g := mustAbilityStart(t, chooser, []string{"Birds of Paradise", "Grizzly Bears", "Island", "Forest"}, "Banishing Knack")
	birds = g.Permanents(0)[0]
	listed := listedOf(g, engine.ActionKindMana, birds)[0]

	mustKnackReturn(t, g, g.Permanents(0)[1])
	mustCastID(t, g, 0, g.Hand(0)[0], engine.CastChoices{}, model.ColorGreen)
	resolveStack(t, g)

	if err := g.Perform(0, listed); !errors.Is(err, engine.ErrNoSuchPermanent) {
		t.Errorf("Perform() of the action of the Birds that left error = %v, want %v", err, engine.ErrNoSuchPermanent)
	}
	permanents := g.Permanents(0)
	if again := listedOf(g, engine.ActionKindMana, permanents[len(permanents)-1])[0]; again.Ability != listed.Ability || again.Object == listed.Object {
		t.Errorf("Actions(0) lists %+v for the Birds cast again, want a new object with the ability %+v", again, listed.Ability)
	}
}

// TestRule400_7_AnActivationListedIsRefusedOnceTheObjectLeft checks 400.7: the action listed for Cryptbreaker's ability is refused once Cryptbreaker is in its owner's hand.
func TestRule400_7_AnActivationListedIsRefusedOnceTheObjectLeft(t *testing.T) {
	t.Parallel()

	var cryptbreaker model.ObjectID
	chooser := &asked{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionTarget {
			return indexes(c, cryptbreaker)
		}
		return nil
	}}
	g := mustAbilityStart(t, chooser, []string{"Cryptbreaker", "Grizzly Bears", "Island"}, "Banishing Knack")
	cryptbreaker = g.Permanents(0)[0]
	listed := listedOf(g, engine.ActionKindActivate, cryptbreaker)[0]

	mustKnackReturn(t, g, g.Permanents(0)[1])

	if err := g.Perform(0, listed); !errors.Is(err, engine.ErrNoSuchPermanent) {
		t.Errorf("Perform() of the action of the Cryptbreaker that left error = %v, want %v", err, engine.ErrNoSuchPermanent)
	}
	listed.Object = 1 << 20
	if err := g.Perform(0, listed); !errors.Is(err, engine.ErrNoSuchPermanent) {
		t.Errorf("Perform() of an activation of an ID no object has had error = %v, want %v", err, engine.ErrNoSuchPermanent)
	}
}

// TestRule113_2c_AnAbilityGrantedUntilEndOfTurnIsNamedWhileItLasts checks 113.2c, 514.2: Banishing Knack cast twice on Grizzly Bears gives it two instances of the same ability,
// told apart, which actions name until the turn ends.
func TestRule113_2c_AnAbilityGrantedUntilEndOfTurnIsNamedWhileItLasts(t *testing.T) {
	t.Parallel()

	g := mustAbilityStart(t, nil, []string{"Grizzly Bears", "Island", "Island"}, "Banishing Knack", "Banishing Knack")
	bears := g.Permanents(0)[0]
	mustKnack(t, g, bears)
	once := listedOf(g, engine.ActionKindActivate, bears)
	mustKnack(t, g, bears)
	twice := listedOf(g, engine.ActionKindActivate, bears)
	if len(once) != 1 || len(twice) != 2 || twice[0].Ability != once[0].Ability || twice[1].Ability == once[0].Ability {
		t.Fatalf("Actions(0) lists %+v then %+v for Grizzly Bears, want one ability, then it and another", once, twice)
	}

	mustPassUntil(t, g, 4, model.StepUpkeep)
	mustPassToPlayer(t, g, 0)

	if err := g.Perform(0, twice[0]); !errors.Is(err, engine.ErrNoActivatedAbility) {
		t.Errorf("Perform() of an ability granted until the end of the last turn error = %v, want %v", err, engine.ErrNoActivatedAbility)
	}
}

// TestRule113_2c_TheAbilitiesOneEffectGrantsAreToldApart checks 113.2c, 607.5: of the two abilities one static ability grants Grizzly Bears, the action listed for the second performs it.
func TestRule113_2c_TheAbilitiesOneEffectGrantsAreToldApart(t *testing.T) {
	t.Parallel()

	gains := func(n int) model.Mod {
		return model.GrantAbility{Ability: model.ActivatedAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.GainLife(n, ctx.You()) })}}
	}
	gift := model.Permanent(model.CopiableValues{
		Name: "Test Twin Gift", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}},
			Mods:    []model.Mod{gains(1), gains(2)},
		}}},
	})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, gift)}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Test Twin Gift"}))
	listed := listedOf(g, engine.ActionKindActivate, g.Permanents(0)[0])
	if len(listed) != 2 || listed[0].Ability == listed[1].Ability {
		t.Fatalf("Actions(0) lists %+v for Grizzly Bears, want the two abilities told apart", listed)
	}

	mustPerform(t, g, listed[1])
	resolveStack(t, g)

	if got := g.Life(0); got != 22 {
		t.Errorf("Life(0) = %d, want 22", got)
	}
}

// TestRule113_2c_StaticAbilitiesOfOneSourceGrantAbilitiesToldApart checks 113.2c, 607.5: an enchantment that has a static ability granting an ability, and is given two more by a resolution,
// gives Grizzly Bears three, each activated once each turn on its own (602.5b), and the action listed for each performs it.
func TestRule113_2c_StaticAbilitiesOfOneSourceGrantAbilitiesToldApart(t *testing.T) {
	t.Parallel()

	once := func(n int) model.ActivatedAbility {
		a := gainingLife(n)
		a.OncePerTurn = true
		return a
	}
	gift := grantingPermanent("Test Gift", model.CardTypeEnchantment, model.CardTypeCreature, once(1))
	lend := model.Instant(model.CopiableValues{
		Name: "Test Lend", Types: model.NewTypeSet(model.CardTypeInstant), ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}},
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeEnchantment)}), func(ctx model.Ctx, targets []model.ObjectID) {
			creatures := model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}}
			ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
				model.GrantAbility{Ability: granting(creatures, once(5))},
				model.GrantAbility{Ability: granting(creatures, once(7))},
			}})
		})}},
	})
	g := mustPerformStart(t, mustCatalog(t, gift, lend), nil, []string{"Test Lend"}, []string{"Grizzly Bears", "Test Gift", "Island"}, nil)
	bears := g.Permanents(0)[0]
	mustCastOn(t, g, "Test Lend", g.Permanents(0)[1], model.ColorBlue)
	listed := listedOf(g, engine.ActionKindActivate, bears)
	if len(listed) != 3 {
		t.Fatalf("Actions(0) lists %+v for Grizzly Bears, want three abilities", listed)
	}

	for i, want := range []int{21, 26, 33} {
		mustPerform(t, g, listed[i])
		resolveStack(t, g)
		if got := g.Life(0); got != want {
			t.Errorf("Life(0) = %d once ability %d listed resolved, want %d", got, i, want)
		}
	}
}

// TestRule613_7a_AnActionIsRefusedOnceItsGrantorBecomesACopy checks 613.7a, 707.2: a creature that grants an ability, made a copy of another that grants one, grants the copy's,
// and the action listed for its own is refused rather than performing the other.
func TestRule613_7a_AnActionIsRefusedOnceItsGrantorBecomesACopy(t *testing.T) {
	t.Parallel()

	one := grantingPermanent("Test One", model.CardTypeCreature, model.CardTypeCreature, gainingLife(1))
	five := grantingPermanent("Test Five", model.CardTypeCreature, model.CardTypeCreature, gainingLife(5))
	g := mustPerformStart(t, mustCatalog(t, one, five, mirrorweave()), nil, []string{"Mirrorweave"}, []string{"Test One", "Test Five", "Island"}, nil)
	listed := listedOf(g, engine.ActionKindActivate, g.Permanents(0)[0])

	mustCastOn(t, g, "Mirrorweave", g.Permanents(0)[1], model.ColorBlue, model.ColorBlue, model.ColorBlue, model.ColorBlue)

	if err := g.Perform(0, listed[0]); !errors.Is(err, engine.ErrNoActivatedAbility) {
		t.Errorf("Perform() of the ability the creature granted before it became a copy error = %v, want %v", err, engine.ErrNoActivatedAbility)
	}
}

// TestRule113_2c_TheZeroAbilityIDNamesNone checks 113.2c: the ability of Karn's emblem, printed first on what has no name, is listed with an id, and an action naming none is refused.
func TestRule113_2c_TheZeroAbilityIDNamesNone(t *testing.T) {
	t.Parallel()

	g := mustEmblemGame(t, karn())
	emblem := mustGetKarnEmblem(t, g)
	engine.PutOntoBattlefield(g, 0, "Lightning Greaves")

	if got := listedOf(g, engine.ActionKindActivate, emblem); len(got) != 1 || got[0].Ability == (model.AbilityID{}) {
		t.Fatalf("Actions(0) lists %+v for the emblem, want its ability named", got)
	}
	if err := g.Perform(0, engine.Action{Kind: engine.ActionKindActivate, Object: emblem}); !errors.Is(err, engine.ErrNoActivatedAbility) {
		t.Errorf("Perform() of an action naming no ability error = %v, want %v", err, engine.ErrNoActivatedAbility)
	}
}

// TestRule613_1f_AnActionIsRefusedOnceTheAbilityIsLost checks 613.1f: under Humility, which takes all abilities from creatures, the actions listed for them before are refused.
func TestRule613_1f_AnActionIsRefusedOnceTheAbilityIsLost(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Fire Whip", AttachedTo: 1}, engine.Permanent{Card: "Birds of Paradise"}))
	whipped := listedOf(g, engine.ActionKindActivate, g.Permanents(0)[0])[0]
	mana := listedOf(g, engine.ActionKindMana, g.Permanents(0)[2])[0]

	engine.PutOntoBattlefield(g, 0, "Humility")

	if err := g.Perform(0, whipped); !errors.Is(err, engine.ErrNoActivatedAbility) {
		t.Errorf("Perform() of the ability Fire Whip granted, under Humility, error = %v, want %v", err, engine.ErrNoActivatedAbility)
	}
	if err := g.Perform(0, mana); !errors.Is(err, engine.ErrNoManaAbility) {
		t.Errorf("Perform() of Birds of Paradise's ability under Humility error = %v, want %v", err, engine.ErrNoManaAbility)
	}
}

// TestRule707_2_AnActionNamesACopiedAbility checks 707.2, 613.1a, 613.7a: the Grizzly Bears that Mirrorweave makes a copy of Cryptbreaker has its abilities, named as Cryptbreaker's are
// but for the timestamp of the copy effect that gives them,
// and the Birds of Paradise and the Drana it makes copies too have lost their own; once the turn ends, the Bears have Cryptbreaker's no longer.
func TestRule707_2_AnActionNamesACopiedAbility(t *testing.T) {
	t.Parallel()

	g := mustAbilityStart(t, nil, []string{"Cryptbreaker", "Grizzly Bears", "Birds of Paradise", "Swamp", "Island", "Island", "Island", "Island", "Drana, Kalastria Bloodchief"}, "Mirrorweave", "Island")
	cryptbreaker := g.Permanents(0)[0]
	bears, birds := g.Permanents(0)[1], g.Permanents(0)[2]
	mana := listedOf(g, engine.ActionKindMana, birds)[0]
	permanents := g.Permanents(0)
	pump := listedOf(g, engine.ActionKindActivate, permanents[len(permanents)-1])[0] // Drana's
	printed := abilitiesOf(listedOf(g, engine.ActionKindActivate, cryptbreaker))

	mustCastOn(t, g, "Mirrorweave", cryptbreaker, model.ColorBlue, model.ColorBlue, model.ColorBlue, model.ColorBlue)

	copied := listedOf(g, engine.ActionKindActivate, bears)
	given := abilitiesOf(copied)
	for i := range given {
		if given[i].GrantedAt == 0 {
			t.Errorf("ability %+v of the copy has no timestamp, want the copy effect's", given[i])
		}
		given[i].GrantedAt = 0
	}
	if len(given) != 2 || !slices.Equal(given, printed) {
		t.Fatalf("abilities listed for the copy = %+v, want Cryptbreaker's %+v", given, printed)
	}
	if err := g.Perform(0, mana); !errors.Is(err, engine.ErrNoManaAbility) {
		t.Errorf("Perform() of the ability Birds of Paradise lost as it became a copy error = %v, want %v", err, engine.ErrNoManaAbility)
	}
	if err := g.Perform(0, pump); !errors.Is(err, engine.ErrNoActivatedAbility) {
		t.Errorf("Perform() of the ability Drana lost as it became a copy error = %v, want %v", err, engine.ErrNoActivatedAbility)
	}
	mustPerform(t, g, copied[0])
	resolveStack(t, g)

	mustPassUntil(t, g, 4, model.StepUpkeep)
	mustPassToPlayer(t, g, 0)

	if err := g.Perform(0, copied[1]); !errors.Is(err, engine.ErrNoActivatedAbility) {
		t.Errorf("Perform() of a copied ability once the copy ended error = %v, want %v", err, engine.ErrNoActivatedAbility)
	}
}

// TestAClonedAndAReplayedGameNameAbilitiesAlike checks a promise of the API (#112): a clone, and the same game played again with a catalog compiled again,
// name each ability as the game does, printed or granted, so that an action listed in one is performed in another.
func TestAClonedAndAReplayedGameNameAbilitiesAlike(t *testing.T) {
	t.Parallel()

	play := func() *engine.Game {
		g := mustAbilityStart(t, nil, []string{"Birds of Paradise", "Cryptolith Rite", "Cryptbreaker", "Island", "Grizzly Bears"}, "Banishing Knack")
		mustKnack(t, g, g.Permanents(0)[0]) // the Birds
		return g
	}
	named := func(g *engine.Game) []string {
		var names []string
		for _, a := range g.Actions(0) {
			if a.Kind == engine.ActionKindActivate || a.Kind == engine.ActionKindMana {
				names = append(names, fmt.Sprintf("%d %+v", a.Object, a.Ability))
			}
		}
		return names
	}
	g, replayed := play(), play()
	clone := g.Clone()

	want := named(g)
	if len(want) == 0 {
		t.Fatal("Actions(0) lists no ability")
	}
	for name, other := range map[string]*engine.Game{"clone": clone, "replay": replayed} {
		if got := named(other); !slices.Equal(got, want) {
			t.Errorf("abilities the %s lists = %q, want %q", name, got, want)
		}
	}
	for _, a := range g.Actions(0) {
		if a.Kind == engine.ActionKindMana {
			mustPerform(t, replayed.Clone(), a)
			mustPerform(t, clone.Clone(), a)
		}
	}
}

// targetingPlayer returns a chooser that targets the player where a target is asked.
func targetingPlayer(p model.PlayerID) engine.Chooser {
	return &asked{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionTarget {
			return nil
		}
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Kind == choices.OptionKindPlayer && o.Player == p })}
	}}
}

// listedOf returns the actions of the kind about the object that player 0 is listed.
func listedOf(g *engine.Game, kind engine.ActionKind, id model.ObjectID) []engine.Action {
	return slices.DeleteFunc(g.Actions(0), func(a engine.Action) bool { return a.Kind != kind || a.Object != id })
}

func abilitiesOf(actions []engine.Action) []model.AbilityID {
	ids := make([]model.AbilityID, len(actions))
	for i, a := range actions {
		ids[i] = a.Ability
	}
	return ids
}

// mustAbilityStart is [mustPerformStart] for player 0 alone, with Banishing Knack, Cryptolith Rite and Mirrorweave, in a catalog compiled for this game.
func mustAbilityStart(t *testing.T, chooser engine.Chooser, mine []string, hand ...string) *engine.Game {
	t.Helper()

	return mustPerformStart(t, mustCatalog(t, banishingKnack(), cryptolithRite(), mirrorweave()), chooser, hand, mine, nil)
}

// gainingLife is the ability "{0}: You gain n life.", for the n given.
func gainingLife(n int) model.ActivatedAbility {
	return model.ActivatedAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.GainLife(n, ctx.You()) })}
}

// granting is the static ability by which the objects have the ability.
func granting(objects model.Scope, ability model.Ability) model.Static {
	return model.Static{Effect: model.Continuous{Objects: objects, Mods: []model.Mod{model.GrantAbility{Ability: ability}}}}
}

// grantingPermanent is a permanent of the name and type whose permanents of the granted type its controller controls have the ability.
func grantingPermanent(name string, is, granted model.CardType, ability model.Ability) *model.OracleCard {
	to := model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(granted), Controller: model.You()}}
	return model.Permanent(model.CopiableValues{
		Name: name, Types: model.NewTypeSet(is), Power: 1, Toughness: 1,
		Abilities: []model.Ability{granting(to, ability)},
	})
}

// mustCastOn casts the card of the name from player 0's hand on the target, with the mana, and lets it resolve.
func mustCastOn(t *testing.T, g *engine.Game, name string, target model.ObjectID, mana ...model.Color) {
	t.Helper()

	i := slices.IndexFunc(g.Hand(0), func(id model.ObjectID) bool { return g.Name(id) == name })
	mustCastID(t, g, 0, g.Hand(0)[i], engine.CastChoices{Targets: oneEach(model.TargetObject(target))}, mana...)
	resolveStack(t, g)
}

// mustKnack casts Banishing Knack on the creature.
func mustKnack(t *testing.T, g *engine.Game, creature model.ObjectID) {
	t.Helper()

	mustCastOn(t, g, "Banishing Knack", creature, model.ColorBlue)
}

// mustKnackReturn casts Banishing Knack on the creature, then has it return what the chooser targets.
func mustKnackReturn(t *testing.T, g *engine.Game, creature model.ObjectID) {
	t.Helper()

	mustKnack(t, g, creature)
	listed := listedOf(g, engine.ActionKindActivate, creature)
	mustPerform(t, g, listed[len(listed)-1])
	resolveStack(t, g)
}

func banishingKnack() *model.OracleCard {
	ability := model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: model.On(model.TargetPermanent(model.ObjectFilter{Where: func(_ model.View, o model.Object) bool {
		return !o.Types.Has(model.CardTypeLand)
	}}), func(ctx model.Ctx, targets []model.ObjectID) {
		ctx.ReturnToHand(targets...)
	})}
	return model.Instant(model.CopiableValues{
		Name:     "Banishing Knack",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Until end of turn, target creature gains \"{T}: Return target nonland permanent to its owner's hand.\"",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.GrantAbility{Ability: ability}}})
			})},
		},
	})
}

func mirrorweave() *model.OracleCard {
	nonlegendary := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Where: func(_ model.View, o model.Object) bool {
		return !o.Supertypes.Has(model.SupertypeLegendary)
	}}
	return model.Instant(model.CopiableValues{
		Name:     "Mirrorweave",
		ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlue: 2}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Each other creature becomes a copy of target nonlegendary creature until end of turn.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(nonlegendary), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, id := range ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}) {
					if id != targets[0] {
						ctx.BecomeCopy(model.UntilEndOfTurn, id, targets[0], func(*model.CopiableValues) {})
					}
				}
			})},
		},
	})
}

// TestAPermissionListedNamesItsAbilityWhereverTheGameIsPlayed checks a promise of the API (#112): the permission Lurrus of the Dream-Den gives, as an action lists it,
// is the one the same game played again with a catalog compiled again gives.
func TestAPermissionListedNamesItsAbilityWhereverTheGameIsPlayed(t *testing.T) {
	t.Parallel()

	_, cast := mustListLurrusCast(t)
	replayed, _ := mustListLurrusCast(t)

	mustPerform(t, replayed, cast)
}

// TestRule601_3_ACastListedIsRefusedOnceItsPermissionIsLost checks 601.3, 613.1f: under Humility, Lurrus of the Dream-Den has lost the ability that permits
// the cast listed before, which is refused.
func TestRule601_3_ACastListedIsRefusedOnceItsPermissionIsLost(t *testing.T) {
	t.Parallel()

	g, cast := mustListLurrusCast(t)

	engine.PutOntoBattlefield(g, 0, "Humility")

	if err := g.Perform(0, cast); !errors.Is(err, engine.ErrNoPermission) {
		t.Errorf("Perform() of a cast Lurrus permitted, under Humility, error = %v, want %v", err, engine.ErrNoPermission)
	}
}

// TestRule613_7a_ACastListedIsRefusedOnceItsPermissionIsGivenByACopy checks 613.7a, 601.3: a land's permission to cast from the graveyard, granted by a creature that becomes a copy of one
// granting another, is another permission, and the cast listed through the first is refused.
func TestRule613_7a_ACastListedIsRefusedOnceItsPermissionIsGivenByACopy(t *testing.T) {
	t.Parallel()

	permitting := func(name string, atMost int) *model.OracleCard {
		return grantingPermanent(name, model.CardTypeCreature, model.CardTypeLand, model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
			From: model.ZoneGraveyard, Spells: model.AnySpell, ManaValue: model.Always(model.AtMost(atMost)),
		}}}}})
	}
	s := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Test Two"}, engine.Permanent{Card: "Test Three"}, engine.Permanent{Card: "Forest"})
	s.Players[0].Graveyard = []string{"Grizzly Bears"}
	s.Players[0].Hand = []string{"Mirrorweave"}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, permitting("Test Two", 2), permitting("Test Three", 3), mirrorweave())}, s)
	three := g.Permanents(0)[1]
	bears := g.Graveyard(0)[0]
	listed := mustListed(t, g, engine.ActionKindCast, bears) // the first listed: through the permission Test Two grants, the earlier

	mustCastOn(t, g, "Mirrorweave", three, model.ColorBlue, model.ColorBlue, model.ColorBlue, model.ColorBlue)

	if err := g.Perform(0, listed); !errors.Is(err, engine.ErrNoSuchWay) {
		t.Errorf("Perform() of a cast through a permission given anew by a copy error = %v, want %v", err, engine.ErrNoSuchWay)
	}
}

// mustListLurrusCast starts a game, with a catalog compiled for it, in which player 0 may cast the Grizzly Bears in their graveyard through Lurrus of the Dream-Den,
// and returns it with the action listed to do so.
func mustListLurrusCast(t *testing.T) (*engine.Game, engine.Action) {
	t.Helper()

	s := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Lurrus of the Dream-Den"}, engine.Permanent{Card: "Forest"}, engine.Permanent{Card: "Forest"})
	s.Players[0].Graveyard = []string{"Grizzly Bears"}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, lurrusOfTheDreamDen())}, s)
	return g, mustListed(t, g, engine.ActionKindCast, g.Graveyard(0)[0])
}

// lurrusOfTheDreamDen is Lurrus but for its companion ability (702.139a), which the engine has none of.
func lurrusOfTheDreamDen() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:       "Lurrus of the Dream-Den",
		ManaCost:   model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlack: 1}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature),
		Subtypes:   model.ListOf("Cat", "Nightmare"),
		Power:      3,
		Toughness:  2,
		Keywords:   model.NewKeywordSet(model.KeywordLifelink),
		Oracle:     "Lifelink\nDuring each of your turns, you may cast one permanent spell with mana value 2 or less from your graveyard.",
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
			From: model.ZoneGraveyard, PerTurn: 1, OnYourTurn: true,
			Spells:    func(_ model.View, c model.Casting) bool { return c.Spell.Types.IsPermanent() },
			ManaValue: model.Always(model.AtMost(2)),
		}}}}}},
	})
}
