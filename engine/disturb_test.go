package engine_test

// Nonmodal double-faced cards (712.2) and disturb (702.146): Lunarch Veteran // Luminous Phantom.

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

const (
	lunarchVeteran  = "Lunarch Veteran"
	luminousPhantom = "Luminous Phantom"
)

// TestRule712_8_ANonmodalDoubleFacedCardIsCastWithItsFrontFaceUpOnly checks 712.8, 712.6a, 202.3: in a hand, Lunarch Veteran is its front face, a {W} 1/1,
// and is cast as that face only, never as Luminous Phantom.
func TestRule712_8_ANonmodalDoubleFacedCardIsCastWithItsFrontFaceUpOnly(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	id := engine.PutInHand(g, 0, lunarchVeteran)[0]
	if got := g.Name(id); got != lunarchVeteran {
		t.Errorf("Name = %q, want the front face's %q", got, lunarchVeteran)
	}
	if got := engine.ManaValue(g, id); got != 1 {
		t.Errorf("ManaValue = %d, want 1", got)
	}
	wantOffers(t, g, lunarchVeteran, castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, W)})
	err := g.CastSpell(0, id, engine.CastChoices{Way: spellcast.Way{Form: model.FormBackFace}})
	if !errors.Is(err, engine.ErrNoSuchWay) {
		t.Errorf("CastSpell(as Luminous Phantom from the hand) = %v, want %v: it is cast transformed only through disturb (712.8)", err, engine.ErrNoSuchWay)
	}
}

// TestRule702_146a_DisturbCastsTheCardTransformedFromYourGraveyard checks 702.146a, 712.8a, 712.6b: Lunarch Veteran in its owner's graveyard is cast for its disturb cost {1}{W},
// as Luminous Phantom, which the spell is, with flying; no other player may, and the hand gives no disturb.
func TestRule702_146a_DisturbCastsTheCardTransformedFromYourGraveyard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, lunarchVeteran)
	disturb := castOffer{Way: spellcast.Way{From: model.ZoneGraveyard, AlternativeCost: model.AlternativeCostKindDisturb, Form: model.FormBackFace}, Via: lunarchVeteran, Cost: manaCost(1, W)}
	wantOffers(t, g, lunarchVeteran, castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, W)})

	engine.PutInGraveyard(g, 1, lunarchVeteran)
	wantOffers(t, g, lunarchVeteran, castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, W)}) // not their graveyard (400.1)

	engine.PutInGraveyard(g, 0, lunarchVeteran)
	id := lastIn(g.Graveyard(0))
	wantOffers(t, g, lunarchVeteran, castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, W)}, disturb)
	mustCastID(t, g, 0, id, engine.CastChoices{Way: disturb.Way}, W, W)
	spell := lastIn(g.Stack())
	if got := g.Name(spell); got != luminousPhantom {
		t.Errorf("Name of the spell = %q, want %q: it is on the stack with its back face up (712.8a, 712.6b)", got, luminousPhantom)
	}
	if !engine.HasKeyword(g, spell, model.KeywordFlying) {
		t.Error("the spell has no flying, want the back face's")
	}
}

// TestRule702_146a_DisturbIsACostOfTheBackFaceCastOnly checks 702.146a, 712.8a: Lunarch Veteran in the graveyard is cast for its disturb cost as Luminous Phantom,
// the back face, and never as itself.
func TestRule702_146a_DisturbIsACostOfTheBackFaceCastOnly(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInGraveyard(g, 0, lunarchVeteran)
	id := lastIn(g.Graveyard(0))
	err := g.CastSpell(0, id, engine.CastChoices{Way: spellcast.Way{From: model.ZoneGraveyard, AlternativeCost: model.AlternativeCostKindDisturb}})
	if !errors.Is(err, engine.ErrNoSuchWay) {
		t.Errorf("CastSpell(as Lunarch Veteran from the graveyard for disturb) = %v, want %v", err, engine.ErrNoSuchWay)
	}
	wantOffers(t, g, lunarchVeteran, castOffer{Way: spellcast.Way{From: model.ZoneGraveyard, AlternativeCost: model.AlternativeCostKindDisturb, Form: model.FormBackFace}, Via: lunarchVeteran, Cost: manaCost(1, W)})
}

// mustDisturbVeteran puts Lunarch Veteran into player 0's graveyard and casts it for its disturb cost, and returns the spell.
func mustDisturbVeteran(t *testing.T, g *engine.Game) model.ObjectID {
	t.Helper()

	engine.PutInGraveyard(g, 0, lunarchVeteran)
	way := spellcast.Way{From: model.ZoneGraveyard, AlternativeCost: model.AlternativeCostKindDisturb, Form: model.FormBackFace}
	mustCastID(t, g, 0, lastIn(g.Graveyard(0)), engine.CastChoices{Way: way}, W, W)
	return lastIn(g.Stack())
}

// TestRule702_146b_ASpellCastWithDisturbEntersTransformed checks 702.146b, 712.10, 712.6d: Luminous Phantom resolves into a 1/1 flier with its back face up.
func TestRule702_146b_ASpellCastWithDisturbEntersTransformed(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustDisturbVeteran(t, g)
	mustResolveStack(t, g)
	permanent := lastIn(g.Permanents(0))
	if g.Name(permanent) != luminousPhantom || g.Power(permanent) != 1 || g.Toughness(permanent) != 1 || !engine.HasKeyword(g, permanent, model.KeywordFlying) {
		t.Errorf("the permanent = %s %d/%d flying %t, want %s 1/1 with flying", g.Name(permanent), g.Power(permanent), g.Toughness(permanent),
			engine.HasKeyword(g, permanent, model.KeywordFlying), luminousPhantom)
	}
}

// TestRule712_8a_ADisturbedSpellExiledInsteadOfEnteringIsItsCardAgain checks 712.8a, 400.7, 614.1a: Luminous Phantom, which a permanent exiles instead of letting onto
// the battlefield, is Lunarch Veteran in exile, with no memory of the cost its spell was cast for.
func TestRule712_8a_ADisturbedSpellExiledInsteadOfEnteringIsItsCardAgain(t *testing.T) {
	t.Parallel()

	doorward := model.Permanent(model.CopiableValues{
		Name: "Test Doorward", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text:    "If a card would be put onto the battlefield, exile it instead.",
				Applies: func(_ model.View, m model.ProposedZoneChange) bool { return m.To == model.ZoneBattlefield },
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.To = model.ZoneExile
					return m
				},
			}}}}},
		},
	})
	cfg, decks := testConfig(t, doorward)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Test Doorward")
	mustDisturbVeteran(t, g)

	mustResolveStack(t, g)

	if got, want := names(g, g.Exile()), []string{lunarchVeteran}; !slices.Equal(got, want) {
		t.Fatalf("Exile() = %q, want %q", got, want)
	}
	if got := engine.ObjectAsSeen(g, g.Exile()[0]).AlternativeCost; got != 0 {
		t.Errorf("the alternative cost of the card in exile = %v, want none", got)
	}
}

// TestRule202_3b_ATransformedSpellOrPermanentHasItsFrontFacesManaValue checks 202.3b, 712.6b, 712.6d: Luminous Phantom has no mana cost,
// but its mana value is Lunarch Veteran's, 1, on the stack and on the battlefield.
func TestRule202_3b_ATransformedSpellOrPermanentHasItsFrontFacesManaValue(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	spell := mustDisturbVeteran(t, g)
	if got := engine.ManaValue(g, spell); got != 1 {
		t.Errorf("ManaValue of the spell = %d, want 1", got)
	}
	mustResolveStack(t, g)
	if got := engine.ManaValue(g, lastIn(g.Permanents(0))); got != 1 {
		t.Errorf("ManaValue of the permanent = %d, want 1", got)
	}
}

// TestRule204_2_TheBackFaceIsTheColorOfItsColorIndicator checks 204.2, 202.2, 712.6b: Luminous Phantom has no mana cost but a white color indicator,
// so the spell is white, as Lunarch Veteran is from its {W}.
func TestRule204_2_TheBackFaceIsTheColorOfItsColorIndicator(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	white := model.NewColors(model.ColorWhite)
	veteran := engine.PutInHand(g, 0, lunarchVeteran)[0]
	if got := engine.Colors(g, veteran); got != white {
		t.Errorf("Colors(Lunarch Veteran) = %v, want %v", got, white)
	}
	spell := mustDisturbVeteran(t, g)
	if got := engine.Colors(g, spell); got != white {
		t.Errorf("Colors(Luminous Phantom) = %v, want %v", got, white)
	}
}

const (
	testDisturbFront = "Test Disturb Front"
	testDisturbBack  = "Test Disturb Back"
)

// testDisturbCard is a card of the test's own: a {1}{G} creature with "Disturb {1}" and "This spell can't be cast.", whose back face is a green artifact.
func testDisturbCard() *model.OracleCard {
	front := model.Permanent(model.CopiableValues{
		Name: testDisturbFront, ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorGreen: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Power: 2, Toughness: 2,
		Own: model.CastRules{
			Permissions:  []model.CastPermission{model.Disturb(model.Cost{Mana: model.Generic(1)})},
			Prohibitions: []model.CastProhibition{{Spells: model.AnySpell, Text: "This spell can't be cast."}},
		},
	})
	back := model.Permanent(model.CopiableValues{Name: testDisturbBack, Types: model.NewTypeSet(model.CardTypeArtifact), ColorIndicator: model.NewColors(model.ColorGreen)})
	return model.NonmodalDoubleFaced(front, back)
}

// TestRule712_8d_OnlyTheBackFaceAndTheDisturbAbilityAreEvaluated checks 712.8c, 712.8d, 601.3e, 601.2f: the card cast with disturb is the noncreature back face,
// which Thalia, Guardian of Thraben taxes; the front face's "can't be cast" doesn't apply to it, though its disturb does.
func TestRule712_8d_OnlyTheBackFaceAndTheDisturbAbilityAreEvaluated(t *testing.T) {
	t.Parallel()

	g := mustNewModalDoubleFacedGame(t, testDisturbCard())
	engine.PutOntoBattlefield(g, 1, "Thalia, Guardian of Thraben")
	engine.PutInHand(g, 0, testDisturbFront)
	wantOffers(t, g, testDisturbFront)
	engine.PutInGraveyard(g, 0, testDisturbFront)
	wantOffers(t, g, testDisturbFront,
		castOffer{Way: spellcast.Way{From: model.ZoneGraveyard, AlternativeCost: model.AlternativeCostKindDisturb, Form: model.FormBackFace}, Via: testDisturbFront, Cost: manaCost(2)}) // {1} and Thalia's {1}
}

// TestRule712_6b_ATransformedSpellHasTheManaValueOfItsFrontFaceForProhibitions checks 712.6b, 202.3b, 601.3: Void Winnower: the opponent can't cast spells
// with even mana values: the back face has no mana cost, but its mana value is its front face's 2.
func TestRule712_6b_ATransformedSpellHasTheManaValueOfItsFrontFaceForProhibitions(t *testing.T) {
	t.Parallel()

	g := mustNewModalDoubleFacedGame(t, testDisturbCard())
	engine.PutOntoBattlefield(g, 1, "Void Winnower")
	engine.PutInGraveyard(g, 0, testDisturbFront)
	id := lastIn(g.Graveyard(0))
	wantOffers(t, g, testDisturbFront)
	err := g.CastSpell(0, id, engine.CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindDisturb, Form: model.FormBackFace}})
	wantProhibitedBy(t, g, err, "Void Winnower", winnower)
}

// TestRule614_1a_LuminousPhantomIsExiledInsteadOfPutIntoAGraveyard checks 614.1a, 712.6a: "If Luminous Phantom would be put into a graveyard from anywhere, exile it instead":
// countered on the stack or put into a graveyard from the battlefield, the card goes to exile, where it is Lunarch Veteran again.
func TestRule614_1a_LuminousPhantomIsExiledInsteadOfPutIntoAGraveyard(t *testing.T) {
	t.Parallel()

	t.Run("countered", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		spell := mustDisturbVeteran(t, g)
		mustCastWith(t, g, 0, "Reject Imperfection", engine.CastChoices{Targets: oneEach(model.TargetObject(spell))}, U, U, U)
		mustResolveStack(t, g)
		wantExiledNotInGraveyard(t, g)
	})
	t.Run("from the battlefield", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		mustDisturbVeteran(t, g)
		mustResolveStack(t, g)
		engine.PutIntoGraveyard(g, lastIn(g.Permanents(0)))
		wantExiledNotInGraveyard(t, g)
	})
}

func wantExiledNotInGraveyard(t *testing.T, g *engine.Game) {
	t.Helper()

	if _, ok := hasCardNamed(g, g.Exile(), lunarchVeteran); !ok {
		t.Errorf("Exile() = %q, want Lunarch Veteran", names(g, g.Exile()))
	}
	if _, ok := hasCardNamed(g, g.Graveyard(0), lunarchVeteran); ok {
		t.Errorf("Graveyard(0) = %q, want no Lunarch Veteran", names(g, g.Graveyard(0)))
	}
}

// TestRule614_1a_LunarchVeteranGoesToTheGraveyard checks 614.1a, 712.6c: the front face has no such replacement: Lunarch Veteran dies into the graveyard.
func TestRule614_1a_LunarchVeteranGoesToTheGraveyard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustCastWith(t, g, 0, lunarchVeteran, engine.CastChoices{}, W)
	mustResolveStack(t, g)
	engine.PutIntoGraveyard(g, lastIn(g.Permanents(0)))
	if _, ok := hasCardNamed(g, g.Graveyard(0), lunarchVeteran); !ok {
		t.Errorf("Graveyard(0) = %q, want Lunarch Veteran", names(g, g.Graveyard(0)))
	}
}

// TestRule614_1a_LuminousPhantomWithoutAbilitiesGoesToTheGraveyard checks 614.1a, 613.1f: under Dress Down ("Creatures lose all abilities"),
// a Luminous Phantom has no replacement left.
func TestRule614_1a_LuminousPhantomWithoutAbilitiesGoesToTheGraveyard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustDisturbVeteran(t, g)
	mustResolveStack(t, g)
	permanent := lastIn(g.Permanents(0))
	engine.PutOntoBattlefield(g, 1, "Dress Down")
	engine.PutIntoGraveyard(g, permanent)
	if _, ok := hasCardNamed(g, g.Graveyard(0), lunarchVeteran); !ok {
		t.Errorf("Graveyard(0) = %q, want Lunarch Veteran", names(g, g.Graveyard(0)))
	}
}

// TestRule614_1a_GrizzlyBearsDieIntoTheGraveyardBesideLuminousPhantom checks 614.1a, 113.6b: Luminous Phantom's replacement watches Luminous Phantom only,
// so Grizzly Bears dying beside it go to the graveyard.
func TestRule614_1a_GrizzlyBearsDieIntoTheGraveyardBesideLuminousPhantom(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustDisturbVeteran(t, g)
	mustResolveStack(t, g)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutIntoGraveyard(g, bears)
	if _, ok := hasCardNamed(g, g.Graveyard(0), "Grizzly Bears"); !ok {
		t.Errorf("Graveyard(0) = %q, want Grizzly Bears", names(g, g.Graveyard(0)))
	}
	if _, ok := hasCardNamed(g, g.Exile(), "Grizzly Bears"); ok {
		t.Errorf("Exile() = %q, want no Grizzly Bears", names(g, g.Exile()))
	}
}

// TestLunarchVeteranGainsLifeAsAnotherCreatureEnters checks Lunarch Veteran's front face: another creature its controller controls entering gains them 1 life.
func TestLunarchVeteranGainsLifeAsAnotherCreatureEnters(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustCastWith(t, g, 0, lunarchVeteran, engine.CastChoices{}, W)
	mustResolveStack(t, g)
	life := g.Life(0)
	engine.ReturnFromExile(g, exiled(g, 0, "Grizzly Bears"))
	mustPass(t, g, 0) // the trigger goes on the stack
	mustResolveStack(t, g)
	if got, want := g.Life(0), life+1; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}

// TestLuminousPhantomGainsLifeAsAnotherCreatureLeaves checks Luminous Phantom (603.10a): another creature its controller controls leaving the battlefield,
// to exile here, gains them 1 life.
func TestLuminousPhantomGainsLifeAsAnotherCreatureLeaves(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustDisturbVeteran(t, g)
	mustResolveStack(t, g)
	life := g.Life(0)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.ExilePermanent(g, bears)
	mustPass(t, g, 0) // the trigger goes on the stack
	mustResolveStack(t, g)
	if got, want := g.Life(0), life+1; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}
