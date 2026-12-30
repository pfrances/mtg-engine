package engine_test

// Copying a permanent (707): Chameleon, Master of Disguise enters as a copy of a creature, which is a copy effect of layer 1a (613.2a).

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

const (
	chameleon  = "Chameleon, Master of Disguise"
	voidwing   = "Voidwing Hybrid" // a 2/1 Phyrexian Bat with flying and toxic 1
	wayfarer   = "Galactic Wayfarer"
	bearsName  = "Grizzly Bears"
	rollicker  = "Nyxborn Rollicker"
	humilityCd = "Humility"
	servant    = "Servant of the Scale" // a 0/0 that enters with a +1/+1 counter
)

// copyChooser has the player enter as a copy of the permanent *of; none, if *of is 0.
func copyChooser(of *model.ObjectID) picker {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionCopy {
			return nil
		}
		if *of == 0 {
			return []int{}
		}
		return indexes(c, *of)
	}}
}

// mustEnterChameleon has player 0 cast Chameleon, which resolves, and returns the permanent it becomes.
func mustEnterChameleon(t *testing.T, g *engine.Game) model.ObjectID {
	t.Helper()

	mustCastWithManaInPool(t, g, 0, chameleon, model.ColorBlue, model.ColorBlue, model.ColorBlue, model.ColorBlue)
	mustResolveStack(t, g)
	permanents := g.Permanents(0)
	return permanents[len(permanents)-1]
}

// TestRule707_5_AnObjectEntersAsACopyOfACreatureYouControl checks 707.5, 707.2, 707.2a, 707.9b, 614.1c: Chameleon becomes a copy as it enters, with the copiable values
// of the creature: its mana cost, types, power and toughness, keywords and abilities, but for the name the exception gives, and not its own legendary supertype.
func TestRule707_5_AnObjectEntersAsACopyOfACreatureYouControl(t *testing.T) {
	t.Parallel()

	var of model.ObjectID
	g := mustNewGameInMainPhaseWith(t, copyChooser(&of))
	of = engine.PutOntoBattlefield(g, 0, voidwing)

	id := mustEnterChameleon(t, g)

	if got := g.Name(id); got != chameleon {
		t.Errorf("Name = %q, want %q: the exception (707.9b)", got, chameleon)
	}
	if got, want := g.Toughness(id), 1; got != want {
		t.Errorf("Toughness = %d, want %d", got, want)
	}
	if got := engine.ManaValue(g, id); got != 2 {
		t.Errorf("ManaValue = %d, want 2, from the mana cost it copied", got)
	}
	if !engine.HasKeyword(g, id, model.KeywordFlying) {
		t.Error("HasKeyword(flying) = false, want it, copied")
	}
	if !engine.HasSubtype(g, id, "Bat") || engine.HasSubtype(g, id, "Shapeshifter") {
		t.Error("subtypes aren't the Hybrid's: want Bat and not Shapeshifter")
	}
	if engine.ObjectAsSeen(g, id).Supertypes.Has(model.SupertypeLegendary) {
		t.Error("it is legendary, want only what it copied")
	}
	if got := g.Name(of); got != voidwing {
		t.Errorf("Name of the creature copied = %q, want it unchanged", got)
	}
}

// TestRule614_1c_YouMayHaveItEnterAsACopy checks 614.1c, 707.5: the player may decline, and what it may copy is a creature they control.
func TestRule614_1c_YouMayHaveItEnterAsACopy(t *testing.T) {
	t.Parallel()

	t.Run("declined", func(t *testing.T) {
		t.Parallel()

		var of model.ObjectID
		g := mustNewGameInMainPhaseWith(t, copyChooser(&of))
		engine.PutOntoBattlefield(g, 0, voidwing)

		id := mustEnterChameleon(t, g)

		if got, want := g.Name(id), chameleon; got != want || g.Toughness(id) != 3 {
			t.Errorf("Name, Toughness = %q, %d, want %q, 3: it isn't a copy", got, g.Toughness(id), want)
		}
	})

	t.Run("only creatures you control", func(t *testing.T) {
		t.Parallel()

		var options []model.ObjectID
		g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
			if c.Purpose.Action == model.ActionCopy {
				for _, o := range c.Options {
					options = append(options, o.Object)
				}
			}
			return nil
		}})
		mine := engine.PutOntoBattlefield(g, 0, voidwing)
		engine.PutOntoBattlefield(g, 1, bearsName)
		engine.PutOntoBattlefield(g, 0, "Glorious Anthem")

		mustEnterChameleon(t, g)

		if want := []model.ObjectID{mine}; !slices.Equal(options, want) {
			t.Errorf("options to copy = %v, want %v: not an opponent's creature, nor an enchantment", options, want)
		}
	})
}

// TestRule707_5_TheCopysEntersTriggersTrigger checks 707.5: the enters-the-battlefield triggered abilities of the copy have a chance to trigger.
func TestRule707_5_TheCopysEntersTriggersTrigger(t *testing.T) {
	t.Parallel()

	var of model.ObjectID
	g := mustNewGameInMainPhaseWith(t, copyChooser(&of))
	of = engine.PutOntoBattlefield(g, 0, wayfarer)
	before := len(g.Permanents(0))

	mustEnterChameleon(t, g)
	mustResolveStack(t, g) // Galactic Wayfarer's trigger: create a Lander token

	if got, want := len(g.Permanents(0)), before+2; got != want { // the copy and the Lander
		t.Errorf("len(Permanents(0)) = %d, want %d", got, want)
	}
}

// TestRule707_5_ACopyEntersWithWhatTheTextItCopiedSays checks 707.5, 614.1c, 614.12, 616.1f: Servant of the Scale, a 0/0, enters with a +1/+1 counter;
// Chameleon entering as a copy of it enters with one too, as the copy's "enters with" applies to the permanent as it would exist once the copy effect has, and lives.
func TestRule707_5_ACopyEntersWithWhatTheTextItCopiedSays(t *testing.T) {
	t.Parallel()

	var of model.ObjectID
	g := mustNewGameInMainPhaseWith(t, copyChooser(&of))
	of = mustCastEntering(t, g, servant, model.ColorGreen)
	if got := g.Counters(of, model.CounterKindPlusOnePlusOne); got != 1 {
		t.Fatalf("Counters(Servant of the Scale, +1/+1) = %d, want 1", got)
	}

	id := mustEnterChameleon(t, g)

	if !slices.Contains(g.Permanents(0), id) || g.Name(id) != chameleon {
		t.Fatalf("Permanents(0) = %q, want Chameleon as a copy of Servant of the Scale", names(g, g.Permanents(0)))
	}
	if got := g.Counters(id, model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Counters(the copy, +1/+1) = %d, want 1", got)
	}
	if g.Power(id) != 1 || g.Toughness(id) != 1 {
		t.Errorf("Power(the copy), Toughness(the copy) = %d/%d, want 1/1", g.Power(id), g.Toughness(id))
	}
}

// TestRule707_2_ACopyEntersWithWhatTheCopiedTextSaysWhateverItHasLost checks 707.2, 707.5, 614.12: Turn to Frog has taken Servant of the Scale's abilities (layer 6),
// which aren't copiable values, so Chameleon entering as a copy of it has "enters with a +1/+1 counter", read on the copy as it would exist, and lives as a 1/1.
func TestRule707_2_ACopyEntersWithWhatTheCopiedTextSaysWhateverItHasLost(t *testing.T) {
	t.Parallel()

	var of model.ObjectID
	g := mustNewGameInMainPhaseWith(t, copyChooser(&of))
	of = engine.PutOntoBattlefield(g, 0, servant)
	engine.PutCounters(g, of, model.CounterKindPlusOnePlusOne, 1)
	mustCastWith(t, g, 0, "Turn to Frog", engine.CastChoices{Targets: oneEach(model.TargetObject(of))}, model.ColorBlue, model.ColorColorless)
	mustResolveStack(t, g)

	id := mustEnterChameleon(t, g)

	if !slices.Contains(g.Permanents(0), id) || g.Name(id) != chameleon {
		t.Fatalf("Permanents(0) = %q, want Chameleon as a copy of Servant of the Scale", names(g, g.Permanents(0)))
	}
	if got := g.Counters(id, model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Counters(the copy, +1/+1) = %d, want 1", got)
	}
}

// TestRule616_1b_TheCopyIsChosenAmongTheCreaturesOfThePlayerItEntersUnder checks 616.1b, 616.1c, 614.12a: with player 1's Test Usurper ("Creatures enter under
// your control") out, Chameleon cast by player 0 enters under player 1's control, so player 1 chooses what it copies among the creatures player 1 controls.
func TestRule616_1b_TheCopyIsChosenAmongTheCreaturesOfThePlayerItEntersUnder(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	g := mustNewReplacementGame(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionCopy {
			return nil
		}
		asked = append(asked, c)
		return []int{}
	}})
	engine.PutOntoBattlefield(g, 1, testUsurper)
	engine.PutOntoBattlefield(g, 0, bearsName)
	elves := engine.PutOntoBattlefield(g, 1, "Llanowar Elves")

	mustCastWithManaInPool(t, g, 0, chameleon, model.ColorBlue, model.ColorBlue, model.ColorBlue, model.ColorBlue)
	mustResolveStack(t, g)

	if len(asked) != 1 || asked[0].Player != 1 {
		t.Fatalf("choices of what to copy = %+v, want one, of player 1", asked)
	}
	var options []model.ObjectID
	for _, o := range asked[0].Options {
		options = append(options, o.Object)
	}
	if want := []model.ObjectID{elves}; !slices.Equal(options, want) {
		t.Errorf("options to copy = %v, want %v: the creatures of player 1, whom it enters under", options, want)
	}
}

// mustBestowRollicker has player 0 cast Nyxborn Rollicker bestowed onto the creature, which resolves, and returns the Aura it becomes.
func mustBestowRollicker(t *testing.T, g *engine.Game, onto model.ObjectID) model.ObjectID {
	t.Helper()

	mustCastWith(t, g, 0, rollicker, bestowed(onto), model.ColorRed, model.ColorRed)
	mustResolveStack(t, g)
	permanents := g.Permanents(0)
	aura := permanents[len(permanents)-1]
	wantBestowedForm(t, g, aura, false)
	return aura
}

// TestRule707_2_CountersStatusAndAttachmentsAreNotCopied checks 707.2: the copy of a tapped creature with a counter and an Aura attached is untapped, without the counter,
// and not enchanted.
func TestRule707_2_CountersStatusAndAttachmentsAreNotCopied(t *testing.T) {
	t.Parallel()

	var of model.ObjectID
	g := mustNewGameInMainPhaseWith(t, copyChooser(&of))
	of = engine.PutOntoBattlefield(g, 0, bearsName)
	engine.PutCounters(g, of, model.CounterKindPlusOnePlusOne, 1)
	engine.Tap(g, of)
	mustBestowRollicker(t, g, of)
	if got := g.Power(of); got != 4 { // 2/2, the counter, the Aura's +1/+1
		t.Fatalf("Power of the creature copied = %d, want 4", got)
	}

	id := mustEnterChameleon(t, g)

	if got, want := g.Power(id), 2; got != want {
		t.Errorf("Power = %d, want %d: no counter, not enchanted", got, want)
	}
	if got := g.Counters(id, model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("counters = %d, want 0", got)
	}
	if tapped, _ := g.IsTapped(id); tapped {
		t.Error("IsTapped = true, want it untapped: status isn't copied")
	}
}

// TestRule707_2_BestowIsNotACopiableValue checks 707.2, 702.103b: bestow makes a spell or permanent an Aura through an effect, which isn't copiable values.
// A bestowed Aura is no creature to copy, and the copy of the creature that has bestow is that creature, with its bestow ability, never bestowed.
func TestRule707_2_BestowIsNotACopiableValue(t *testing.T) {
	t.Parallel()

	var of model.ObjectID
	var options []model.ObjectID
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionCopy {
			return nil
		}
		options = nil
		for _, o := range c.Options {
			options = append(options, o.Object)
		}
		return indexes(c, of)
	}})
	bears := engine.PutOntoBattlefield(g, 0, bearsName)
	of = bears
	aura := mustBestowRollicker(t, g, bears)

	mustEnterChameleon(t, g)
	if slices.Contains(options, aura) {
		t.Errorf("options to copy = %v, want the bestowed Aura %d not among them", options, aura)
	}

	satyr := engine.PutOntoBattlefield(g, 0, rollicker)
	of = satyr
	id := mustEnterChameleon(t, g)
	wantBestowedForm(t, g, id, true)
	if got := g.Power(id); got != 1 {
		t.Errorf("Power of the copy of Nyxborn Rollicker = %d, want 1", got)
	}
}

// TestRule707_2_ChargeCountersAreNotCopied checks 707.2, 613.1d: a Spacecraft that is a creature because of its charge counters is copied as the Spacecraft it is printed:
// the copy has no counters, so it is no creature.
func TestRule707_2_ChargeCountersAreNotCopied(t *testing.T) {
	t.Parallel()

	var of model.ObjectID
	g := mustNewGameInMainPhaseWith(t, copyChooser(&of))
	of = engine.PutOntoBattlefield(g, 0, lumenClassFrigate)
	engine.PutCounters(g, of, model.CounterKindCharge, 12)
	if !engine.HasType(g, of, model.CardTypeCreature) {
		t.Fatal("HasType(Lumen-Class Frigate with 12 charge counters, creature) = false, want true")
	}

	id := mustEnterChameleon(t, g)

	if got := g.Name(id); got != chameleon {
		t.Errorf("Name = %q, want %q", got, chameleon)
	}
	if engine.HasType(g, id, model.CardTypeCreature) {
		t.Error("the copy is a creature, want it a Spacecraft with no charge counters")
	}
	if !engine.HasSubtype(g, id, "Spacecraft") || !engine.HasType(g, id, model.CardTypeArtifact) {
		t.Error("the copy isn't an artifact Spacecraft, want the printed types")
	}
	if got := g.Counters(id, model.CounterKindCharge); got != 0 {
		t.Errorf("charge counters = %d, want 0", got)
	}
}

// TestRule707_3_ACopyOfACopyHasTheCopiedValues checks 707.3: the copy of a Chameleon that is a copy of the Hybrid has the Hybrid's values, not Chameleon's.
func TestRule707_3_ACopyOfACopyHasTheCopiedValues(t *testing.T) {
	t.Parallel()

	var of model.ObjectID
	g := mustNewGameInMainPhaseWith(t, copyChooser(&of))
	of = engine.PutOntoBattlefield(g, 0, voidwing)
	first := mustEnterChameleon(t, g)

	of = first
	second := mustEnterChameleon(t, g)

	if got, want := g.Toughness(second), 1; got != want {
		t.Errorf("Toughness of the copy of the copy = %d, want %d", got, want)
	}
	if !engine.HasKeyword(g, second, model.KeywordFlying) {
		t.Error("HasKeyword(flying) = false, want it, copied twice")
	}
	if got := g.Name(second); got != chameleon {
		t.Errorf("Name = %q, want %q", got, chameleon)
	}
}

// TestRule707_2_ACopyOfThaliaTaxesSpells checks 707.2, 613.2a, 601.2f: Chameleon entering as a copy of Thalia, Guardian of Thraben has its static ability,
// so noncreature spells cost {1} more for each of the two.
func TestRule707_2_ACopyOfThaliaTaxesSpells(t *testing.T) {
	t.Parallel()

	var of model.ObjectID
	g := mustNewGameInMainPhaseWith(t, copyChooser(&of))
	of = engine.PutOntoBattlefield(g, 0, "Thalia, Guardian of Thraben")
	engine.PutInHand(g, 0, "Swords to Plowshares")
	wantOffers(t, g, "Swords to Plowshares", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(1, W)})
	mustEnterChameleon(t, g)
	wantOffers(t, g, "Swords to Plowshares", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(2, W)})
}

// TestRule707_8_ACopyOfADoubleFacedPermanentCopiesItsFrontFaceWhileItIsUp checks 707.8, 202.3b: the copy of Archangel Avacyn is the creature of its front face.
func TestRule707_8_ACopyOfADoubleFacedPermanentCopiesItsFrontFaceWhileItIsUp(t *testing.T) {
	t.Parallel()

	var of model.ObjectID
	g := mustNewGameInMainPhaseWith(t, copyChooser(&of))
	of = engine.PutOntoBattlefield(g, 0, avacyn)

	front := mustEnterChameleon(t, g)
	if got, want := g.Power(front), 4; got != want {
		t.Errorf("Power of the copy of the front face = %d, want %d", got, want)
	}
	if !engine.HasKeyword(g, front, model.KeywordVigilance) {
		t.Error("HasKeyword(vigilance) = false, want it: the front face has it")
	}
	if got := engine.ManaValue(g, front); got != 5 {
		t.Errorf("ManaValue of the copy of the front face = %d, want 5", got)
	}
}

// TestRule707_8_ACopyOfADoubleFacedPermanentCopiesItsBackFaceOnceItHasTransformed checks 707.8, 712.6d, 202.3b: once Archangel Avacyn has transformed, the copy of it is the creature
// of its back face, red by its color indicator, with a mana value of 0.
func TestRule707_8_ACopyOfADoubleFacedPermanentCopiesItsBackFaceOnceItHasTransformed(t *testing.T) {
	t.Parallel()

	var of model.ObjectID
	g := mustNewGameInMainPhaseWith(t, copyChooser(&of))
	of = engine.PutOntoBattlefield(g, 0, avacyn)
	engine.TransformPermanent(g, of)
	mustResolveStack(t, g) // Avacyn, the Purifier's trigger: 3 damage to each other creature, which the 4/4 copy survives
	back := mustEnterChameleon(t, g)

	if got, want := g.Power(back), 6; got != want {
		t.Errorf("Power of the copy of the back face = %d, want %d", got, want)
	}
	if engine.HasKeyword(g, back, model.KeywordVigilance) || !engine.HasKeyword(g, back, model.KeywordFlying) {
		t.Error("the copy of the back face has the front face's vigilance, or no flying: want the back face's keywords only")
	}
	if got := engine.Colors(g, back); !got.Has(model.ColorRed) || got.Has(model.ColorWhite) {
		t.Errorf("Colors = %v, want only red, from the color indicator (707.2a)", got)
	}
	if got := engine.ManaValue(g, back); got != 0 {
		t.Errorf("ManaValue of the copy of the back face = %d, want 0 (712.6d)", got)
	}
	if got := engine.TransformPermanent(g, back); len(got) != 0 {
		t.Errorf("Transform of the copy = %v, want nothing: it isn't a double-faced permanent (701.27c)", got)
	}
}

// TestRule613_2_LayersApplyToACopyAndLeaveItsCopiableValues checks 613.2a, 613.2c, 707.2: a copy is a copy before the other layers apply to it, which leave what it copied:
// under Humility the copy of the Hybrid has lost its abilities and is 1/1, and when it ends it is the Hybrid again.
func TestRule613_2_LayersApplyToACopyAndLeaveItsCopiableValues(t *testing.T) {
	t.Parallel()

	var of model.ObjectID
	g := mustNewGameInMainPhaseWith(t, copyChooser(&of))
	of = engine.PutOntoBattlefield(g, 0, voidwing)
	id := mustEnterChameleon(t, g)
	humility := engine.PutOntoBattlefield(g, 0, humilityCd)

	if g.Toughness(id) != 1 || engine.HasKeyword(g, id, model.KeywordFlying) {
		t.Errorf("Toughness, flying = %d, %t, want 1, false: Humility applies to the copy", g.Toughness(id), engine.HasKeyword(g, id, model.KeywordFlying))
	}
	if got := g.Name(id); got != chameleon {
		t.Errorf("Name under Humility = %q, want %q", got, chameleon)
	}

	engine.ExilePermanent(g, humility)

	if g.Toughness(id) != 1 || !engine.HasKeyword(g, id, model.KeywordFlying) {
		t.Errorf("Toughness, flying without Humility = %d, %t, want 1, true: the copiable values didn't change", g.Toughness(id), engine.HasKeyword(g, id, model.KeywordFlying))
	}
}

// TestRule707_2_OtherEffectsAreNotCopied checks 707.2: Berserk's +X/+0 on the Hybrid isn't copied: the copy is of the Hybrid's copiable values.
func TestRule707_2_OtherEffectsAreNotCopied(t *testing.T) {
	t.Parallel()

	var of model.ObjectID
	g := mustNewGameInMainPhaseWith(t, copyChooser(&of))
	of = engine.PutOntoBattlefield(g, 0, voidwing)
	mustCastWith(t, g, 0, "Berserk", engine.CastChoices{Targets: oneEach(model.TargetObject(of))}, model.ColorGreen)
	mustResolveStack(t, g)
	if got := g.Power(of); got != 4 {
		t.Fatalf("Power of the Hybrid after Berserk = %d, want 4", got)
	}

	id := mustEnterChameleon(t, g)

	if got := g.Power(id); got != 2 {
		t.Errorf("Power of the copy = %d, want 2: Berserk's effect on the Hybrid isn't copied", got)
	}
}

// TestRule614_12_UnderHumilityItDoesntEnterAsACopy checks 614.12: whether Chameleon's own replacement effect applies as it enters is read from the permanent
// as it would exist on the battlefield, with the continuous effects that would then apply to it. Under Humility it would have no abilities, so it doesn't
// enter as a copy: it enters as itself, a 1/1 under Humility. No Gatherer ruling of Clone or Chameleon says so; the Judges of Southeast Asia's
// "Delving Deeper - Dress Down" (2024-04-15) does, for Clone under Dress Down: "CR 614.12 will apply ... Clone also does not get to copy anything." (Clone dies there as a 0/0.)
func TestRule614_12_UnderHumilityItDoesntEnterAsACopy(t *testing.T) {
	t.Parallel()

	var offered bool
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionCopy {
			offered = true
		}
		return nil
	}})
	engine.PutOntoBattlefield(g, 0, voidwing)
	engine.PutOntoBattlefield(g, 0, humilityCd)

	id := mustEnterChameleon(t, g)

	if offered {
		t.Error("a creature to copy was offered, want none: Chameleon would have no abilities on the battlefield")
	}
	if got := g.Name(id); got != chameleon {
		t.Errorf("Name = %q, want %q: it isn't a copy", got, chameleon)
	}
}

// TestRule707_5_XInTheCopiedManaCostIsZero checks 202.3e, 707.2 and Clone's ruling "If the copied creature has {X} in its mana cost, X is considered to be 0":
// the copy of Walking Ballista has mana value 0, and none of the counters the Ballista has.
func TestRule707_5_XInTheCopiedManaCostIsZero(t *testing.T) {
	t.Parallel()

	var of model.ObjectID
	g := mustNewGameInMainPhaseWith(t, copyChooser(&of))
	of = engine.PutOntoBattlefield(g, 0, "Walking Ballista")
	engine.PutCounters(g, of, model.CounterKindPlusOnePlusOne, 2)
	engine.PutOntoBattlefield(g, 0, "Glorious Anthem") // so that the 0/0 copy survives

	id := mustEnterChameleon(t, g)

	if got := engine.ManaValue(g, id); got != 0 {
		t.Errorf("ManaValue of the copy = %d, want 0: X is 0", got)
	}
	if got := g.Toughness(id); got != 1 {
		t.Errorf("Toughness of the copy = %d, want 1: 0, with Glorious Anthem's +1/+1", got)
	}
}

// TestRule707_5_ACopyOfATokenHasWhatTheEffectThatCreatedItSays checks 111.4, 707.2 and Clone's ruling "If the copied creature is a token, Clone copies
// the original characteristics of that token as stated by the effect that created the token": the copy of Docent of Perfection's Human Wizard is a 1/1
// blue Human Wizard creature, with Chameleon's name.
func TestRule707_5_ACopyOfATokenHasWhatTheEffectThatCreatedItSays(t *testing.T) {
	t.Parallel()

	var of model.ObjectID
	g := mustNewGameInMainPhaseWith(t, copyChooser(&of))
	engine.PutOntoBattlefield(g, 0, docent)
	before := g.Permanents(0)
	mustCastInstant(t, g)
	mustResolveStack(t, g)
	for _, p := range g.Permanents(0) {
		if !slices.Contains(before, p) {
			of = p
		}
	}
	if of == 0 {
		t.Fatal("Docent of Perfection created no token")
	}

	id := mustEnterChameleon(t, g)

	if g.Power(id) != 1 || g.Toughness(id) != 1 || !engine.HasSubtype(g, id, "Wizard") || !engine.HasSubtype(g, id, "Human") || !engine.Colors(g, id).Has(model.ColorBlue) {
		t.Errorf("copy = %d/%d, Human Wizard %t, blue %t, want a 1/1 blue Human Wizard", g.Power(id), g.Toughness(id),
			engine.HasSubtype(g, id, "Human") && engine.HasSubtype(g, id, "Wizard"), engine.Colors(g, id).Has(model.ColorBlue))
	}
	if got := g.Name(id); got != chameleon {
		t.Errorf("Name = %q, want %q (the exception)", got, chameleon)
	}
}

// TestRule614_12a_ItCantCopyWhatEntersWithIt checks 614.12a and Clone's ruling "If Clone somehow enters at the same time as another creature, Clone can't
// become a copy of that creature. You may choose only a creature that's already on the battlefield": Chameleon and the Hybrid return from exile at once,
// and the Hybrid isn't offered.
func TestRule614_12a_ItCantCopyWhatEntersWithIt(t *testing.T) {
	t.Parallel()

	var options []model.ObjectID
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionCopy {
			for _, o := range c.Options {
				options = append(options, o.Object)
			}
		}
		return nil
	}})
	bears := engine.PutOntoBattlefield(g, 0, bearsName)
	engine.ExilePermanent(g, engine.PutOntoBattlefield(g, 0, voidwing))
	engine.ExilePermanent(g, engine.PutOntoBattlefield(g, 0, chameleon))
	exiled := g.Exile()

	engine.Simultaneously(g, func() {
		for _, id := range exiled {
			engine.ReturnFromExile(g, id)
		}
	})

	if want := []model.ObjectID{bears}; !slices.Equal(options, want) {
		t.Errorf("options to copy = %v, want %v: only what was already on the battlefield", options, want)
	}
}

// TestRule614_12a_ItCantCopyWhatEntersWithItAfterAnotherPermanentLeft checks 614.12, 614.12a: in the batch of the test before it, a Grizzly Bears also leaves the battlefield
// before Chameleon and the Hybrid return from exile. The Hybrid, which enters in the Bears' place on the battlefield, still isn't offered, and the Hill Giant that stayed is.
// Whether the Bears that left is offered is not claimed.
func TestRule614_12a_ItCantCopyWhatEntersWithItAfterAnotherPermanentLeft(t *testing.T) {
	t.Parallel()

	var options []model.ObjectID
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionCopy {
			for _, o := range c.Options {
				options = append(options, o.Object)
			}
		}
		return nil
	}})
	bears := engine.PutOntoBattlefield(g, 0, bearsName)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	engine.ExilePermanent(g, engine.PutOntoBattlefield(g, 0, voidwing))
	engine.ExilePermanent(g, engine.PutOntoBattlefield(g, 0, chameleon))
	exiled := g.Exile()

	engine.Simultaneously(g, func() {
		engine.ExilePermanent(g, bears)
		for _, id := range exiled[len(exiled)-2:] {
			engine.ReturnFromExile(g, id)
		}
	})

	if !slices.Contains(options, giant) || slices.ContainsFunc(options, func(id model.ObjectID) bool { return g.Name(id) == voidwing }) {
		t.Errorf("options to copy = %v, want the Hill Giant %d and not the Hybrid, which enters with Chameleon", options, giant)
	}
}

// TestRule107_3m_ThePermanentsXIsZero checks 107.3m, 202.3e: Walking Ballista cast with X 2 is a permanent whose X is 0, with mana value 0,
// though it still had its costs paid (400.7d).
func TestRule107_3m_ThePermanentsXIsZero(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Glorious Anthem") // so that the 0/0 Ballista survives
	c := model.ColorColorless
	mustCastWith(t, g, 0, "Walking Ballista", engine.CastChoices{X: 2}, c, c, c, c)
	mustResolveStack(t, g)
	permanents := g.Permanents(0)
	ballista := permanents[len(permanents)-1]

	if got := engine.ObjectAsSeen(g, ballista).X; got != 0 {
		t.Errorf("X of the permanent = %d, want 0", got)
	}
	if got := engine.ManaValue(g, ballista); got != 0 {
		t.Errorf("ManaValue = %d, want 0", got)
	}
}
