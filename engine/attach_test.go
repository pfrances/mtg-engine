package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// mustAttachHolyStrength has Holy Strength cast at the creature resolve, and returns the Aura it becomes.
func mustAttachHolyStrength(t *testing.T, g *engine.Game, creature model.ObjectID) model.ObjectID {
	t.Helper()

	mustCastWith(t, g, 0, "Holy Strength", engine.CastChoices{Targets: oneEach(model.TargetObject(creature))}, W)
	mustResolveStack(t, g)
	ps := g.Permanents(0)
	return ps[len(ps)-1]
}

// TestRule701_3a_AnAuraIsAttachedToAnotherObjectItCanEnchant checks 701.3a, 701.3c, 613.7e, 613.1b: player 1's Control Magic enchants player 0's Grizzly Bears,
// and player 0's Act of Treason then gains control of player 1's Hill Giant. Attached to the Giant, Control Magic enchants it instead, and receives a new timestamp,
// later than Act of Treason's effect: player 1 controls the Giant again, and player 0 their Bears.
func TestRule701_3a_AnAuraIsAttachedToAnotherObjectItCanEnchant(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	aura := engine.PutOntoBattlefield(g, 1, "Control Magic")
	mustAttach(t, g, aura, bears)
	castActOfTreason(t, g, 0, giant)
	passAll(t, g)
	if !controls(g, 0, giant) {
		t.Fatalf("Permanents(0) = %q, want Hill Giant under player 0 after Act of Treason", permanentNames(g, 0))
	}

	mustAttach(t, g, aura, giant)

	if got := g.AttachedTo(aura); got != giant {
		t.Errorf("AttachedTo(Control Magic) = %d, want Hill Giant (%d)", got, giant)
	}
	if !controls(g, 1, giant) || !controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, Permanents(1) = %q, want Grizzly Bears under player 0 and Hill Giant under player 1", permanentNames(g, 0), permanentNames(g, 1))
	}
}

// TestRule701_3b_AnAuraDoesntMoveToWhatItCantEnchantNorToWhatItEnchants checks 701.3b, 701.3a, 613.7e: attaching player 1's Control Magic to an object it can't enchant,
// or to the Grizzly Bears it already enchants, does nothing: it keeps its timestamp, earlier than player 0's Act of Treason on the Bears, and player 0 keeps them.
func TestRule701_3b_AnAuraDoesntMoveToWhatItCantEnchantNorToWhatItEnchants(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	island := engine.PutOntoBattlefield(g, 0, "Island")
	aura := engine.PutOntoBattlefield(g, 1, "Control Magic")
	mustAttach(t, g, aura, bears)
	castActOfTreason(t, g, 0, bears)
	passAll(t, g)

	for _, to := range []model.ObjectID{island, bears} {
		if engine.Attach(g, aura, to) {
			t.Errorf("Attach(Control Magic, %s) = true, want false", g.Name(to))
		}
		if got := g.AttachedTo(aura); got != bears {
			t.Errorf("AttachedTo(Control Magic) = %d after attaching it to %s, want Grizzly Bears (%d)", got, g.Name(to), bears)
		}
		if !controls(g, 0, bears) {
			t.Errorf("Permanents(0) = %q after attaching Control Magic to %s, want Grizzly Bears under player 0, Act of Treason being later", permanentNames(g, 0), g.Name(to))
		}
	}
}

// TestRule701_3b_AnEquipmentDoesntMoveToACreatureCard checks 701.3b, 301.5, 109.2: a creature card in a graveyard is no creature, so an Equipment can't be attached to it.
func TestRule701_3b_AnEquipmentDoesntMoveToACreatureCard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	hammer := engine.PutOntoBattlefield(g, 0, "Colossus Hammer")
	engine.PutInGraveyard(g, 0, "Grizzly Bears")

	if engine.Attach(g, hammer, lastIn(g.Graveyard(0))) {
		t.Errorf("Attach(Colossus Hammer, a Grizzly Bears card in a graveyard) = true, want false")
	}
}

// TestAttachMovesOnlyAPermanent checks that the engine attaches a permanent only: an Equipment card in a graveyard stays unattached there, as no card attaches one
// from another zone (#277).
func TestAttachMovesOnlyAPermanent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutInGraveyard(g, 0, "Colossus Hammer")

	if engine.Attach(g, lastIn(g.Graveyard(0)), bears) {
		t.Errorf("Attach(a Colossus Hammer card in a graveyard, Grizzly Bears) = true, want false")
	}
}

// spiritBond is a test Aura that can enchant any permanent, itself included as far as its enchant ability goes:
//
//	Enchant permanent
func spiritBond() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Spirit Bond", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}},
		Types: model.NewTypeSet(model.CardTypeEnchantment), Subtypes: model.ListOf(model.SubtypeAura),
		Enchant: &model.ObjectFilter{},
	})
}

// animateAuras is a test enchantment that makes Auras creatures, which no card of the catalog does:
//
//	Each Aura on the battlefield is a 2/2 creature in addition to its other types.
func animateAuras() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Animate Auras", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Subtypes: model.ListOf(model.SubtypeAura)}},
				Mods:    []model.Mod{model.AddTypes{Types: model.NewTypeSet(model.CardTypeCreature)}, model.SetPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}},
			}},
		},
	})
}

// shortSword is an Equipment, whose equip ability the test doesn't need:
//
//	Equipped creature gets +1/+1.
func shortSword() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Short Sword", ManaCost: model.ManaCost{Generic: 1},
		Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf(model.SubtypeEquipment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
			}},
		},
	})
}

// lizardBlades is an artifact creature Equipment, whose reconfigure and double strike the test doesn't need.
func lizardBlades() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Lizard Blades", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}, Generic: 1},
		Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf(model.SubtypeEquipment, "Lizard"),
		Power: 1, Toughness: 1,
	})
}

// TestRule303_4d_AnAuraCantEnchantItself checks 303.4d, 701.3b: an Aura whose enchant ability allows any permanent still can't be attached to itself.
func TestRule303_4d_AnAuraCantEnchantItself(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, spiritBond())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustCastWith(t, g, 0, "Spirit Bond", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, W)
	mustResolveStack(t, g)
	aura := g.Permanents(0)[1]

	if engine.Attach(g, aura, aura) {
		t.Errorf("Attach(Spirit Bond, itself) = true, want false")
	}
	if got := g.AttachedTo(aura); got != bears {
		t.Errorf("AttachedTo(Spirit Bond) = %d, want Grizzly Bears (%d)", got, bears)
	}
}

// TestRule303_4d_AnAuraThatsAlsoACreatureCantEnchant checks 303.4d, 704.5m: an Aura that is also a creature can't be attached to anything,
// and one attached to something is put into its owner's graveyard.
func TestRule303_4d_AnAuraThatsAlsoACreatureCantEnchant(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, holyStrength(), animateAuras())
	first := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	second := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	aura := mustAttachHolyStrength(t, g, first)
	engine.PutOntoBattlefield(g, 1, "Animate Auras")

	if engine.Attach(g, aura, second) {
		t.Errorf("Attach(Holy Strength, the other Grizzly Bears) as a creature = true, want false")
	}
	engine.PerformStateBasedActions(g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Holy Strength"}) {
		t.Errorf("Graveyard(0) = %v, want Holy Strength", got)
	}
	wantPT(t, g, first, 2, 2)
}

// TestRule301_5c_AnEquipmentThatsAlsoACreatureCantEquip checks 301.5, 301.5c, 701.3a-b: an Equipment is attached to a creature, not to a land,
// and an Equipment that is also a creature can't be.
func TestRule301_5c_AnEquipmentThatsAlsoACreatureCantEquip(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, shortSword(), lizardBlades())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	island := engine.PutOntoBattlefield(g, 0, "Island")
	sword := engine.PutOntoBattlefield(g, 0, "Short Sword")
	blades := engine.PutOntoBattlefield(g, 0, "Lizard Blades")

	if engine.Attach(g, sword, island) {
		t.Errorf("Attach(Short Sword, Island) = true, want false")
	}
	if engine.Attach(g, blades, bears) {
		t.Errorf("Attach(Lizard Blades, Grizzly Bears) = true, want false")
	}
	if !engine.Attach(g, sword, bears) {
		t.Fatalf("Attach(Short Sword, Grizzly Bears) = false, want true")
	}
	if got := g.AttachedTo(sword); got != bears {
		t.Errorf("AttachedTo(Short Sword) = %d, want Grizzly Bears (%d)", got, bears)
	}
	wantPT(t, g, bears, 3, 3)
}

// marchOfTheMachines is March of the Machines, which no card of the catalog is yet:
//
//	Each noncreature artifact is an artifact creature with power and toughness each equal to its mana value.
func marchOfTheMachines() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "March of the Machines", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 3},
		Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact), ExcludedTypes: model.NewTypeSet(model.CardTypeCreature)}},
				Mods: []model.Mod{model.AddTypes{Types: model.NewTypeSet(model.CardTypeCreature)}, model.SetPT{PT: model.Dynamic(func(_ model.View, o model.Object) model.PT {
					return model.PT{Power: o.ManaValue(), Toughness: o.ManaValue()}
				})}},
			}},
		},
	})
}

// TestRule704_5n_AnEquipmentAttachedIllegallyBecomesUnattached checks 704.5n, 301.5c: an Equipment that becomes a creature can no longer equip,
// and state-based actions have it become unattached, on the battlefield.
func TestRule704_5n_AnEquipmentAttachedIllegallyBecomesUnattached(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, shortSword(), marchOfTheMachines())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	sword := engine.PutOntoBattlefield(g, 0, "Short Sword")
	if !engine.Attach(g, sword, bears) {
		t.Fatalf("Attach(Short Sword, Grizzly Bears) = false, want true")
	}
	engine.PutOntoBattlefield(g, 1, "March of the Machines")
	engine.PerformStateBasedActions(g)

	if got := names(g, g.Permanents(0)); !slices.Equal(got, []string{"Grizzly Bears", "Short Sword"}) {
		t.Errorf("Permanents(0) = %v, want Grizzly Bears and Short Sword", got)
	}
	if got := g.AttachedTo(sword); got != 0 {
		t.Errorf("AttachedTo(Short Sword) = %d, want 0", got)
	}
	wantPT(t, g, bears, 2, 2)
}

// TestRule702_103f_ABestowedAuraCeasesToBeBestowedAsItBecomesUnattached checks 702.103f, 701.3d: the bestowed Aura is a creature again as soon as
// the creature it enchants leaves, before state-based actions are checked.
func TestRule702_103f_ABestowedAuraCeasesToBeBestowedAsItBecomesUnattached(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustCastWith(t, g, 0, "Nyxborn Rollicker", bestowed(bears), R, R)
	mustResolveStack(t, g)
	rollicker := g.Permanents(0)[1]
	engine.ExilePermanent(g, bears)

	wantBestowedForm(t, g, rollicker, true)
	if got := g.AttachedTo(rollicker); got != 0 {
		t.Errorf("AttachedTo(Nyxborn Rollicker) = %d, want 0", got)
	}
}

// TestRule702_103f_ABestowedAuraAttachedIllegallyBecomesUnattached checks 702.103f, 303.4d: a bestowed Aura that becomes a creature is attached illegally,
// and becomes unattached and ceases to be bestowed instead of being put into its owner's graveyard.
func TestRule702_103f_ABestowedAuraAttachedIllegallyBecomesUnattached(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, animateAuras())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustCastWith(t, g, 0, "Nyxborn Rollicker", bestowed(bears), R, R)
	mustResolveStack(t, g)
	rollicker := g.Permanents(0)[1]
	engine.PutOntoBattlefield(g, 1, "Animate Auras")
	engine.PerformStateBasedActions(g)

	if got := names(g, g.Permanents(0)); !slices.Equal(got, []string{"Grizzly Bears", "Nyxborn Rollicker"}) {
		t.Fatalf("Permanents(0) = %v, want Grizzly Bears and Nyxborn Rollicker", got)
	}
	wantBestowedForm(t, g, rollicker, true)
	if got := g.AttachedTo(rollicker); got != 0 {
		t.Errorf("AttachedTo(Nyxborn Rollicker) = %d, want 0", got)
	}
	wantPT(t, g, bears, 2, 2)
}

// unfold is a test sorcery that puts every card in its controller's hand onto the battlefield, without saying what an Aura among them enchants:
//
//	Put all cards from your hand onto the battlefield.
func unfold() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{Name: "Unfold",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.PutOntoBattlefield(model.Entering{}, ctx.Hand(ctx.You(), model.ObjectFilter{})...)
			})},
		},
	})
}

// TestRule303_4f_AnAuraPutOntoTheBattlefieldEnchantsWhatItsPlayerChooses checks 303.4f: an Aura put onto the battlefield other than by resolving
// enters attached to what the player putting it there, the second here, chooses among what it can legally enchant, without targeting: an opponent's creature.
func TestRule303_4f_AnAuraPutOntoTheBattlefieldEnchantsWhatItsPlayerChooses(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	cfg, decks := testConfig(t, holyStrength(), unfold())
	cfg.Chooser = picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionAttach {
			return nil
		}
		asked = append(asked, c)
		return []int{1}
	}}
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mine := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	theirs := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutInHand(g, 1, "Holy Strength")
	mustCastWith(t, g, 1, "Unfold", engine.CastChoices{})
	mustResolveStack(t, g)

	if len(asked) != 1 {
		t.Fatalf("choices to attach = %+v, want one", asked)
	}
	want := []choices.Option{{Kind: choices.OptionKindObject, Object: mine}, {Kind: choices.OptionKindObject, Object: theirs}}
	if c := asked[0]; c.Player != 1 || c.Least != 1 || c.Most != 1 || !slices.Equal(c.Options, want) {
		t.Errorf("choice to attach = %+v, want player 1 to choose one of %+v", c, want)
	}
	aura := lastIn(g.Permanents(1))
	if g.Name(aura) != "Holy Strength" {
		t.Fatalf("last of Permanents(1) = %s, want Holy Strength", g.Name(aura))
	}
	if got := g.AttachedTo(aura); got != theirs {
		t.Errorf("AttachedTo(Holy Strength) = %d, want the opponent's Grizzly Bears (%d)", got, theirs)
	}
	wantPT(t, g, theirs, 3, 4)
}

// TestRule303_4g_AnAuraWithNothingToEnchantStaysWhereItIs checks 303.4g: an Aura put onto the battlefield with nothing it could enchant
// stays in its current zone.
func TestRule303_4g_AnAuraWithNothingToEnchantStaysWhereItIs(t *testing.T) {
	t.Parallel()

	cfg, decks := testConfig(t, holyStrength(), unfold())
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	aura := engine.PutInHand(g, 0, "Holy Strength")[0]
	mustCastWith(t, g, 0, "Unfold", engine.CastChoices{})
	mustResolveStack(t, g)

	if !slices.Contains(g.Hand(0), aura) {
		t.Errorf("Hand(0) = %v, want Holy Strength (%d) still there", names(g, g.Hand(0)), aura)
	}
	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Unfold"}) {
		t.Errorf("Graveyard(0) = %v, want Unfold only", got)
	}
}

// TestRule303_4g_AnAuraSpellWithNothingToEnchantGoesToTheGraveyard checks 303.4g, 303.4d, 614.12: under Animate Auras, Rune of Flight would enter as a creature,
// which can't enchant anything, though its spell could target the Grizzly Bears. From the stack, it is put into its owner's graveyard instead
// of entering the battlefield: Enchantment Watcher, which gains its controller 2 life for each enchantment that enters, sees none.
func TestRule303_4g_AnAuraSpellWithNothingToEnchantGoesToTheGraveyard(t *testing.T) {
	t.Parallel()

	watcher := testCreature("Enchantment Watcher", model.WheneverThat(model.Each(func(v model.View, e model.EnteredZone) bool {
		return e.To == model.ZoneBattlefield && v.Object(e.Object).Types.Has(model.CardTypeEnchantment)
	}), model.DoThat(func(ctx model.Ctx, _ model.EnteredZone) { ctx.GainLife(2, ctx.You()) })))
	g := mustNewTestGameInMainPhase(t, animateAuras(), watcher)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Animate Auras")
	engine.PutOntoBattlefield(g, 0, "Enchantment Watcher")
	life := g.Life(0)
	mustCastWith(t, g, 0, "Rune of Flight", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorColorless, model.ColorBlue)

	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Rune of Flight"}) {
		t.Errorf("Graveyard(0) = %v, want Rune of Flight", got)
	}
	if got := g.Life(0); got != life {
		t.Errorf("Life(0) = %d, want %d: Rune of Flight never entered the battlefield", got, life)
	}
}

// lastRites is a test Aura that triggers on the creature it enchants leaving the battlefield, which looks back in time:
//
//	Enchant creature
//	When enchanted creature leaves the battlefield, you gain 1 life.
func lastRites() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Last Rites", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}},
		Types: model.NewTypeSet(model.CardTypeEnchantment), Subtypes: model.ListOf(model.SubtypeAura),
		Enchant: model.EnchantCreature(),
		Abilities: []model.Ability{
			model.WheneverThat(model.Each(func(v model.View, e model.LeftZone) bool {
				return e.From == model.ZoneBattlefield && e.Object == v.Object(v.Source()).AttachedTo
			}), model.DoThat(func(ctx model.Ctx, _ model.LeftZone) { ctx.GainLife(1, ctx.You()) })),
		},
	})
}

// TestRule603_10a_AnAuraSeesWhatItEnchantedLeave checks 603.10a, 701.3d: what an Aura is attached to as the creature leaves is what its trigger looks back on,
// though the Aura becomes unattached as it leaves.
func TestRule603_10a_AnAuraSeesWhatItEnchantedLeave(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, lastRites())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustCastWith(t, g, 0, "Last Rites", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, W)
	mustResolveStack(t, g)
	life := g.Life(0)
	engine.ExilePermanent(g, bears)
	mustPass(t, g, 0) // the triggered ability is put on the stack before player 1 receives priority
	if got := names(g, g.Stack()); !slices.Equal(got, []string{"Last Rites"}) {
		t.Fatalf("Stack() = %v, want the ability of Last Rites", got)
	}
	mustResolveStack(t, g)

	if got := g.Life(0); got != life+1 {
		t.Errorf("Life(0) = %d, want %d", got, life+1)
	}
}
