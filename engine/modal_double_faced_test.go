package engine_test

// Modal double-faced cards (712) and playing lands through the rules that permit it (116.2a, 305): Shatterskull Smashing // Shatterskull, the Hammer Pass
// (a sorcery with X, a land), Valentin, Dean of the Vein // Lisette, Dean of the Root (two creatures), and a card of the test's own with a sorcery and a creature face.

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

const (
	hammerPass = "Shatterskull, the Hammer Pass"
	lisette    = "Lisette, Dean of the Root"
	valentin   = "Valentin, Dean of the Vein"
)

// modalDoubleFacedNames are the faces of the test's own card: a sorcery with mana value 2 and a creature with mana value 3.
const (
	testSorceryFace  = "Test Sorcery Face"
	testCreatureFace = "Test Creature Face"
)

func testModalDoubleFaced() *model.OracleCard {
	sorcery := model.Sorcery(model.CopiableValues{Name: testSorceryFace, ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorRed: 1}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(model.Ctx) {})},
		},
	})
	creature := model.Permanent(model.CopiableValues{
		Name: testCreatureFace, ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorGreen: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Power: 2, Toughness: 2,
	})
	return model.ModalDoubleFaced(sorcery, creature)
}

// mustNewModalDoubleFacedGame starts a stocked game with the test's own card in the catalog and moves it to player 0's first precombat main phase.
func mustNewModalDoubleFacedGame(t *testing.T, own ...*model.OracleCard) *engine.Game {
	t.Helper()

	cfg := engine.Config{Catalog: mustCatalog(t, append(own, testModalDoubleFaced())...)}
	decks := make([]engine.Deck, 4)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	g := mustNewGameFrom(t, cfg, decks)
	passAll(t, g) // upkeep
	passAll(t, g) // draw
	return g
}

func hasCardNamed(g *engine.Game, ids []model.ObjectID, name string) (model.ObjectID, bool) {
	for _, id := range ids {
		if g.Name(id) == name {
			return id, true
		}
	}
	return 0, false
}

// TestRule712_6a_AModalDoubleFacedCardInHandHasOnlyItsFrontFace checks 712.6a, 202.3e: in a hand a modal double-faced card has its front face's name, types and mana value only.
func TestRule712_6a_AModalDoubleFacedCardInHandHasOnlyItsFrontFace(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	smashing := engine.PutInHand(g, 0, "Shatterskull Smashing")[0]
	if got := g.Name(smashing); got != "Shatterskull Smashing" {
		t.Errorf("Name = %q, want the front face's", got)
	}
	if got := engine.ManaValue(g, smashing); got != 2 { // {X}{R}{R}, X being 0 outside the stack
		t.Errorf("ManaValue = %d, want 2", got)
	}
	if !engine.HasType(g, smashing, model.CardTypeSorcery) || engine.HasType(g, smashing, model.CardTypeLand) {
		t.Errorf("types of Shatterskull Smashing in hand: sorcery %t, land %t, want a sorcery and no land",
			engine.HasType(g, smashing, model.CardTypeSorcery), engine.HasType(g, smashing, model.CardTypeLand))
	}
	valentinID := engine.PutInHand(g, 0, valentin)[0]
	if got, want := engine.ManaValue(g, valentinID), 1; got != want {
		t.Errorf("ManaValue(Valentin) = %d, want %d, not Lisette's 4", got, want)
	}
}

// TestRule712_8b_TheCasterChoosesTheFaceAndTheSpellHasOnlyThatFace checks 712.8b, 712.6e, 400.7: Valentin // Lisette: each face is a way to cast the card,
// the spell and the permanent are the face chosen, and the card in a hand again is its front face.
func TestRule712_8b_TheCasterChoosesTheFaceAndTheSpellHasOnlyThatFace(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	id := engine.PutInHand(g, 0, valentin)[0]
	wantOffers(t, g, valentin,
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, B)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormBackFace}, Cost: manaCost(2, G, G)},
	)
	choice := engine.CastChoices{Way: spellcast.Way{Form: model.FormBackFace}}
	mustCastID(t, g, 0, id, choice, G, G, B, B)
	spell := lastIn(g.Stack())
	if got, want := g.Name(spell), lisette; got != want {
		t.Errorf("Name of the spell = %q, want %q: only the face that is up (712.6e)", got, want)
	}
	if got := g.Power(spell); got != 4 {
		t.Errorf("Power of the spell = %d, want Lisette's 4", got)
	}
	mustResolveStack(t, g)
	permanent := lastIn(g.Permanents(0))
	if g.Name(permanent) != lisette || g.Power(permanent) != 4 || g.Toughness(permanent) != 4 {
		t.Errorf("the permanent = %s %d/%d, want %s 4/4", g.Name(permanent), g.Power(permanent), g.Toughness(permanent), lisette)
	}
	engine.ReturnToHand(g, permanent)
	back, ok := hasCardNamed(g, g.Hand(0), valentin)
	if !ok {
		t.Fatalf("Hand(0) = %q, want Valentin: a card is its front face again in a hand (712.6a, 400.7)", names(g, g.Hand(0)))
	}
	if got := engine.ManaValue(g, back); got != 1 {
		t.Errorf("ManaValue after leaving the battlefield = %d, want 1", got)
	}
}

// TestRule712_8c_ThaliaTaxesTheFaceCastOnly checks 712.8c, 601.3e, 601.2f: Thalia, Guardian of Thraben: noncreature spells cost {1} more, which only the sorcery face is.
func TestRule712_8c_ThaliaTaxesTheFaceCastOnly(t *testing.T) {
	t.Parallel()

	g := mustNewModalDoubleFacedGame(t)
	engine.PutOntoBattlefield(g, 1, "Thalia, Guardian of Thraben")
	engine.PutInHand(g, 0, testSorceryFace)
	wantOffers(t, g, testSorceryFace,
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(2, R)},                           // {1}{R} and {1} more
		castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormBackFace}, Cost: manaCost(2, G)}, // {2}{G}, a creature spell
	)
}

// TestRule712_8c_VoidWinnowerReadsTheManaValueOfTheFaceCast checks 712.8c, 601.3e, 202.3: Void Winnower: the opponent can't cast spells with even mana values:
// the sorcery face's is 2, the creature face's 3, whichever the card has in a hand.
func TestRule712_8c_VoidWinnowerReadsTheManaValueOfTheFaceCast(t *testing.T) {
	t.Parallel()

	g := mustNewModalDoubleFacedGame(t)
	engine.PutOntoBattlefield(g, 1, "Void Winnower")
	id := engine.PutInHand(g, 0, testSorceryFace)[0]
	wantOffers(t, g, testSorceryFace, castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormBackFace}, Cost: manaCost(2, G)})
	err := g.CastSpell(0, id, engine.CastChoices{})
	wantProhibitedBy(t, g, err, "Void Winnower", "Your opponents can't cast spells with even mana values.")

	v := engine.PutInHand(g, 0, valentin)[0] // 1 and 4
	wantOffers(t, g, valentin, castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, B)})
	err = g.CastSpell(0, v, engine.CastChoices{Way: spellcast.Way{Form: model.FormBackFace}})
	wantProhibitedBy(t, g, err, "Void Winnower", "Your opponents can't cast spells with even mana values.")
}

// TestRule712_8c_ShatterskullSmashingIsCastForXAndTheLandFaceIsNotACard checks 712.8c, 305.9, 107.3: the sorcery face is cast with X, never as the land face.
func TestRule712_8c_ShatterskullSmashingIsCastForXAndTheLandFaceIsNotACard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	id := engine.PutInHand(g, 0, "Shatterskull Smashing")[0]
	wantOffers(t, g, "Shatterskull Smashing", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: withX(manaCost(0, R, R))})
	err := g.CastSpell(0, id, engine.CastChoices{Way: spellcast.Way{Form: model.FormBackFace}})
	if !errors.Is(err, engine.ErrCantCastLand) {
		t.Errorf("CastSpell(as the land face) = %v, want %v (305.9)", err, engine.ErrCantCastLand)
	}
	mustCastID(t, g, 0, id, engine.CastChoices{X: 2, Targets: oneEach(model.TargetObject(bears)), Division: [][]int{{2}}}, R, R, R, R)
	mustResolveStack(t, g)
	if slices.Contains(g.Permanents(1), bears) {
		t.Errorf("Permanents(1) = %q, want Grizzly Bears, a 2/2, dead to 2 damage", names(g, g.Permanents(1)))
	}
}

// TestRule712_9_TheLandFaceIsPlayedAsALand checks 712.9, 305.9, 116.2a, 400.7: Shatterskull, the Hammer Pass is played from the hand as that face,
// is a land with that face's mana ability, and is the sorcery again once it leaves the battlefield.
func TestRule712_9_TheLandFaceIsPlayedAsALand(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	id := engine.PutInHand(g, 0, "Shatterskull Smashing")[0]
	wantLandPlays(t, g, "Shatterskull Smashing", model.FormBackFace) // the front face is no land
	if _, err := g.PlayLand(0, id); !errors.Is(err, engine.ErrNotALand) {
		t.Errorf("PlayLand(Shatterskull Smashing) = %v, want %v", err, engine.ErrNotALand)
	}
	permanent, err := g.PlayLandAs(0, id, model.FormBackFace)
	if err != nil {
		t.Fatalf("PlayLandAs(%s) returned unexpected error: %v", hammerPass, err)
	}
	if got := g.Name(permanent); got != hammerPass {
		t.Errorf("Name of the permanent = %q, want %q (712.6e)", got, hammerPass)
	}
	if !engine.HasType(g, permanent, model.CardTypeLand) || engine.HasType(g, permanent, model.CardTypeSorcery) {
		t.Errorf("types of the permanent: land %t, sorcery %t, want a land only", engine.HasType(g, permanent, model.CardTypeLand), engine.HasType(g, permanent, model.CardTypeSorcery))
	}
	if got := engine.ManaValue(g, permanent); got != 0 {
		t.Errorf("ManaValue of the land = %d, want 0", got)
	}
	if err := g.TapForMana(0, permanent, engine.ManaChoice{Ability: 1}); err != nil { // after "As this land enters, you may pay 3 life"
		t.Fatalf("TapForMana(%s) returned unexpected error: %v", hammerPass, err)
	}
	if got := g.ManaInPool(0, R); got != 1 {
		t.Errorf("{R} in the pool after tapping the land = %d, want 1", got)
	}

	engine.ExilePermanent(g, permanent)
	card, ok := hasCardNamed(g, g.Exile(), "Shatterskull Smashing")
	if !ok {
		t.Fatalf("Exile() = %q, want Shatterskull Smashing: the card has its front face off the battlefield (712.6a, 400.7)", names(g, g.Exile()))
	}
	if !engine.HasType(g, card, model.CardTypeSorcery) || engine.HasType(g, card, model.CardTypeLand) {
		t.Error("the exiled card isn't the sorcery alone")
	}
}

// TestRule305_2_ALandPlayedFromAnotherFaceCountsAgainstTheLandDrop checks 305.2: a modal double-faced card played as a land is the turn's land.
func TestRule305_2_ALandPlayedFromAnotherFaceCountsAgainstTheLandDrop(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	id := engine.PutInHand(g, 0, "Shatterskull Smashing")[0]
	if _, err := g.PlayLandAs(0, id, model.FormBackFace); err != nil {
		t.Fatalf("PlayLandAs(%s) returned unexpected error: %v", hammerPass, err)
	}
	if _, err := g.PlayLand(0, inHand(t, g, 0, "Island")); !errors.Is(err, engine.ErrLandAlreadyPlayed) {
		t.Errorf("PlayLand(Island) after the modal double-faced card = %v, want %v", err, engine.ErrLandAlreadyPlayed)
	}
	wantLandPlays(t, g, "Island")
}

// TestRule712_9_AModalDoubleFacedCardOnTopOfTheLibraryIsPlayedAsItsLandFace checks 712.9, 116.2a: Bolas's Citadel and a modal double-faced card on top: the land face is played, the sorcery face cast.
func TestRule712_9_AModalDoubleFacedCardOnTopOfTheLibraryIsPlayedAsItsLandFace(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Bolas's Citadel")
	engine.PutOnTopOfLibrary(g, 0, "Shatterskull Smashing")
	wantLandPlays(t, g, "Shatterskull Smashing", model.FormBackFace)
	wantOffers(t, g, "Shatterskull Smashing", castOffer{Way: spellcast.Way{From: model.ZoneLibrary, AlternativeCost: model.AlternativeCostKindFromAnotherEffect}, Via: "Bolas's Citadel", Cost: withLife(manaCost(0), 2), Payable: true})
	wantValuesOfX(t, g, lastIn(g.Library(0))) // no value to choose: X is 0 for a cost without {X} (107.3b)
	permanent, err := g.PlayLandAs(0, lastIn(g.Library(0)), model.FormBackFace)
	if err != nil {
		t.Fatalf("PlayLandAs(%s from the library) returned unexpected error: %v", hammerPass, err)
	}
	if got := g.Name(permanent); got != hammerPass {
		t.Errorf("Name of the permanent = %q, want %q", got, hammerPass)
	}
}

// TestRule116_2a_ResolutionLetsYouPlayTheExiledCardsAsLands checks 116.2a, 611.2a: Light Up the Stage: "you may play those cards": the land among them, and one land only.
func TestRule116_2a_ResolutionLetsYouPlayTheExiledCardsAsLands(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOnTopOfLibrary(g, 0, "Mountain", "Shatterskull Smashing")
	mustCastID(t, g, 0, engine.PutInHand(g, 0, "Light Up the Stage")[0], engine.CastChoices{}, R, R, R)
	mustResolveStack(t, g)
	wantLandPlays(t, g, "Mountain", model.FormNormal)
	wantLandPlays(t, g, "Shatterskull Smashing", model.FormBackFace)
	exiled, _ := hasCardNamed(g, g.Exile(), "Mountain")
	if _, err := g.PlayLand(0, exiled); err != nil {
		t.Fatalf("PlayLand(Mountain from exile) returned unexpected error: %v", err)
	}
	wantLandPlays(t, g, "Shatterskull Smashing") // the land drop is used
	other, _ := hasCardNamed(g, g.Exile(), "Shatterskull Smashing")
	if _, err := g.PlayLandAs(0, other, model.FormBackFace); !errors.Is(err, engine.ErrLandAlreadyPlayed) {
		t.Errorf("PlayLandAs(second land) = %v, want %v", err, engine.ErrLandAlreadyPlayed)
	}
	wantOffers(t, g, "Shatterskull Smashing", castOffer{Way: spellcast.Way{From: model.ZoneExile}, Via: "Light Up the Stage", Cost: withX(manaCost(0, R, R))}) // "cast" still
}

// anthemFace and taxFace are the faces of a card of the test's own whose front has a static ability that gives creatures +1/+1 and whose back has another: Thalia's.
const (
	anthemFace = "Test Anthem Face"
	taxFace    = "Test Tax Face"
	ownFront   = "Test Own Front"
	ownBack    = "Test Own Back"
)

func testStaticsCards() []*model.OracleCard {
	anthem := model.Permanent(model.CopiableValues{
		Name: anthemFace, ManaCost: model.ManaCost{Generic: 1}, Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
			}},
		},
	})
	tax := model.Permanent(model.CopiableValues{
		Name: taxFace, ManaCost: model.ManaCost{Generic: 1}, Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.SpellCostEffect{
				Spells:  func(_ model.View, c model.AnnouncedCasting) bool { return !c.Spell.Types.Has(model.CardTypeCreature) },
				Generic: 1,
			}}}}},
		},
	})
	front := model.Permanent(model.CopiableValues{Name: ownFront, ManaCost: model.ManaCost{Generic: 1}, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1})
	back := model.Permanent(model.CopiableValues{
		Name: ownBack, ManaCost: model.ManaCost{Generic: 1}, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Own: model.CastRules{Prohibitions: []model.CastProhibition{{Spells: model.AnySpell, Text: "Can't be cast."}}},
	})
	return []*model.OracleCard{model.ModalDoubleFaced(anthem, tax), model.ModalDoubleFaced(front, back)}
}

// TestRule712_6e_OnlyTheFaceThatIsUpHasItsStaticAbilities checks 712.6e, 604.2: a permanent that is a modal double-faced card has the static abilities of the face that's up:
// the front's +1/+1 for creatures, or the back's {1} more for noncreature spells, not both.
func TestRule712_6e_OnlyTheFaceThatIsUpHasItsStaticAbilities(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		face       model.Form
		wantPower  int
		wantSwords model.Cost
	}{
		{name: "front face", face: model.FormNormal, wantPower: 3, wantSwords: manaCost(0, W)},
		{name: "back face", face: model.FormBackFace, wantPower: 2, wantSwords: manaCost(1, W)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewModalDoubleFacedGame(t, testStaticsCards()...)
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			engine.PutInHand(g, 0, "Swords to Plowshares")
			mustCastID(t, g, 0, engine.PutInHand(g, 0, anthemFace)[0], engine.CastChoices{Way: spellcast.Way{Form: tc.face}}, B)
			mustResolveStack(t, g)
			if got := g.Power(bears); got != tc.wantPower {
				t.Errorf("Power(Grizzly Bears) = %d, want %d", got, tc.wantPower)
			}
			wantOffers(t, g, "Swords to Plowshares", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: tc.wantSwords})
		})
	}
}

// TestRule712_8c_OnlyTheFaceCastCountsForItsOwnCastingRules checks 712.8c, 601.3: a rule the back face has about casting it doesn't stop the front face from being cast.
func TestRule712_8c_OnlyTheFaceCastCountsForItsOwnCastingRules(t *testing.T) {
	t.Parallel()

	g := mustNewModalDoubleFacedGame(t, testStaticsCards()...)
	id := engine.PutInHand(g, 0, ownFront)[0]
	wantOffers(t, g, ownFront, castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(1)})
	err := g.CastSpell(0, id, engine.CastChoices{Way: spellcast.Way{Form: model.FormBackFace}})
	if !errors.Is(err, spellcast.ErrProhibited) {
		t.Errorf("CastSpell(as the back face) = %v, want %v", err, spellcast.ErrProhibited)
	}
}

// TestRule118_9_EachFaceIsCastForItsOwnWarpCost checks 118.9, 712.8c, 702.185a: a modal double-faced card with warp on each face is cast with warp
// for the warp cost of the face cast, {R} for the front face and {G}{G}{G} for the back face, never for the other face's.
func TestRule118_9_EachFaceIsCastForItsOwnWarpCost(t *testing.T) {
	t.Parallel()

	const front, back = "Test Warp Front", "Test Warp Back"
	creature := func(name string, cost model.ManaCost, warp model.Mana) *model.OracleCard {
		return model.Permanent(model.CopiableValues{
			Name: name, ManaCost: cost, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
			Own: model.CastRules{Permissions: []model.CastPermission{model.Warp(model.Cost{Mana: model.ManaCost{Symbols: warp}})}},
		})
	}
	card := model.ModalDoubleFaced(
		creature(front, model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorRed: 1}}, model.Mana{model.ColorRed: 1}),
		creature(back, model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorGreen: 1}}, model.Mana{model.ColorGreen: 3}),
	)
	g := mustNewModalDoubleFacedGame(t, card)
	engine.PutInHand(g, 0, front)

	wantOffers(t, g, front,
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(2, model.ColorRed)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormBackFace}, Cost: manaCost(3, model.ColorGreen)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, AlternativeCost: model.AlternativeCostKindWarp}, Via: front, Cost: manaCost(0, model.ColorRed)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, AlternativeCost: model.AlternativeCostKindWarp, Form: model.FormBackFace}, Via: front, Cost: manaCost(0, model.ColorGreen, model.ColorGreen, model.ColorGreen)},
	)
}
