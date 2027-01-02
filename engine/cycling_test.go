package engine_test

// Macetail Hystrodon: "First strike, haste / Cycling {3}". Dissenter's Deliverance: "Destroy target artifact. / Cycling {G}". Lightning Greaves: "... Equip {0}".

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const (
	hystrodon   = "Macetail Hystrodon"
	deliverance = "Dissenter's Deliverance"
)

// cyclingStart is a game in player 0's main phase, where player 0 has the cards in hand, lands to pay with and a card to draw, and player 1 nothing.
func cyclingStart(hand ...string) engine.Start {
	mountain := engine.Permanent{Card: "Mountain"}
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: hand, Library: engine.NewLibrary("Island")}, {Life: 20}},
		Battlefield: []engine.Permanent{mountain, mountain, mountain, mountain, mountain, {Card: "Forest"}},
	}
}

// TestRule602_2_OnlyTheOwnerOfACardInAHandActivatesItsAbility checks 602.2, 108.4a: a card in a hand has no controller, so its owner alone is listed its cycling and activates it.
func TestRule602_2_OnlyTheOwnerOfACardInAHandActivatesItsAbility(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, cyclingStart(hystrodon))
	card := inHand(t, g, 0, hystrodon)

	if a, ok := offered(g, 0, card)[0]; !ok || !a.Payable || a.Cost.Mana != (model.ManaCost{Generic: 3}) {
		t.Errorf("Actions(0) offers %+v, %t for the Hystrodon's cycling, want it payable for {3}", a, ok)
	}
	mustPass(t, g, 0)
	if got := offered(g, 1, card); len(got) != 0 {
		t.Errorf("Actions(1) offers %v of player 0's card, want nothing", got)
	}
	if err := g.ActivateAbility(1, card, 0, engine.CastChoices{}); !errors.Is(err, engine.ErrNoSuchPermanent) {
		t.Errorf("ActivateAbility(1, card of player 0) error = %v, want %v", err, engine.ErrNoSuchPermanent)
	}
}

// TestRule113_6j_AnAbilityWhoseCostDiscardsItsCardFunctionsInAHandOnly checks 113.6j, 702.29a: cycling can't be activated, and isn't listed, from the battlefield or a graveyard.
func TestRule113_6j_AnAbilityWhoseCostDiscardsItsCardFunctionsInAHandOnly(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		start func() (engine.Start, func(g *engine.Game) model.ObjectID)
	}{
		{name: "battlefield", start: func() (engine.Start, func(g *engine.Game) model.ObjectID) {
			s := cyclingStart()
			s.Battlefield = append(s.Battlefield, engine.Permanent{Card: hystrodon})
			return s, func(g *engine.Game) model.ObjectID { return g.Permanents(0)[len(g.Permanents(0))-1] }
		}},
		{name: "graveyard", start: func() (engine.Start, func(g *engine.Game) model.ObjectID) {
			s := cyclingStart()
			s.Players[0].Graveyard = []string{hystrodon}
			return s, func(g *engine.Game) model.ObjectID { return g.Graveyard(0)[0] }
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			start, find := tc.start()
			g := mustStartAt(t, engine.Config{}, start)
			card := find(g)

			if got := offered(g, 0, card); len(got) != 0 {
				t.Errorf("Actions(0) offers %v, want nothing", got)
			}
			if err := g.ActivateAbility(0, card, 0, engine.CastChoices{}); !errors.Is(err, engine.ErrNotFunctioning) {
				t.Errorf("ActivateAbility(cycling) error = %v, want %v", err, engine.ErrNotFunctioning)
			}
		})
	}
}

// TestRule113_6_APermanentsAbilityDoesntFunctionInAHand checks 113.6: Lightning Greaves' equip, {0} though it is, can't be activated from a hand.
func TestRule113_6_APermanentsAbilityDoesntFunctionInAHand(t *testing.T) {
	t.Parallel()

	const equip = 1 // after its static ability
	g := mustStartAt(t, engine.Config{}, cyclingStart("Lightning Greaves"))
	greaves := inHand(t, g, 0, "Lightning Greaves")

	if got := offered(g, 0, greaves); len(got) != 0 {
		t.Errorf("Actions(0) offers %v, want nothing", got)
	}
	if err := g.ActivateAbility(0, greaves, equip, engine.CastChoices{}); !errors.Is(err, engine.ErrNotFunctioning) {
		t.Errorf("ActivateAbility(equip) error = %v, want %v", err, engine.ErrNotFunctioning)
	}
}

// TestRule702_29a_CyclingDiscardsTheCardAsACostAndDrawsACard checks 702.29a, 117.1b, 701.9a: the card, an instant, is cycled in another player's turn: it is discarded as
// the ability is activated, and its owner draws as it resolves.
func TestRule702_29a_CyclingDiscardsTheCardAsACostAndDrawsACard(t *testing.T) {
	t.Parallel()

	s := cyclingStart(deliverance)
	s.Active = 1
	g := mustStartAt(t, engine.Config{}, s)
	mustPass(t, g, 1)
	card := inHand(t, g, 0, deliverance)

	const cycling = 1 // after its spell ability
	if err := g.ActivateAbility(0, card, cycling, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(cycling) returned unexpected error: %v", err)
	}
	if got := names(g, g.Graveyard(0)); len(got) != 1 || got[0] != deliverance {
		t.Errorf("graveyard with the ability on the stack = %v, want %s", got, deliverance)
	}
	if got := g.Hand(0); len(got) != 0 {
		t.Errorf("hand with the ability on the stack = %v, want empty", names(g, got))
	}
	resolveStack(t, g)

	if got := names(g, g.Hand(0)); len(got) != 1 || got[0] != "Island" {
		t.Errorf("hand = %v, want the Island drawn", got)
	}
}

// TestRule602_2_AnUnpayableCyclingLeavesTheCardInTheHand checks 602.2, 601.2g-h: with no {G}, the card isn't discarded.
func TestRule602_2_AnUnpayableCyclingLeavesTheCardInTheHand(t *testing.T) {
	t.Parallel()

	s := cyclingStart(deliverance)
	s.Battlefield = s.Battlefield[:5] // the Mountains alone
	g := mustStartAt(t, engine.Config{}, s)
	card := inHand(t, g, 0, deliverance)

	const cycling = 1
	if a, ok := offered(g, 0, card)[cycling]; !ok || a.Payable {
		t.Errorf("Actions(0) offers %+v, %t, want the cycling listed unpayable", a, ok)
	}
	if err := g.ActivateAbility(0, card, cycling, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("ActivateAbility(cycling) error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	if got := names(g, g.Hand(0)); len(got) != 1 {
		t.Errorf("hand = %v, want the card", got)
	}
}

// TestRule702_29b_APermanentWithCyclingStillHasTheAbility checks 702.29b: the Hystrodon on the battlefield has cycling, though it can't be activated there.
func TestRule702_29b_APermanentWithCyclingStillHasTheAbility(t *testing.T) {
	t.Parallel()

	s := cyclingStart()
	s.Battlefield = []engine.Permanent{{Card: hystrodon}}
	g := mustStartAt(t, engine.Config{}, s)

	if o, _ := g.Object(g.Permanents(0)[0]); !o.Keywords.Has(model.KeywordCycling) {
		t.Errorf("the Hystrodon's keywords are %v, want cycling among them", o.Keywords)
	}
}

// TestRule602_2b_CostEffectsOnAbilitiesReadTheZoneOfTheCardCycled checks 602.2b, 601.2f, 109.2: Suppression Field, which covers every activated ability,
// has cycling cost {5}; Training Grounds, which covers those of creatures you control, leaves a creature card in the hand at {3}.
func TestRule602_2b_CostEffectsOnAbilitiesReadTheZoneOfTheCardCycled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		permanent string
		want      int
	}{
		{name: "suppression_field", permanent: suppressionField, want: 5},
		{name: "training_grounds", permanent: trainingGrounds, want: 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := cyclingStart(hystrodon)
			s.Battlefield = append(s.Battlefield, engine.Permanent{Card: tc.permanent})
			g := mustStartAt(t, engine.Config{}, s)
			card := inHand(t, g, 0, hystrodon)

			if got := activationCost(t, g, 0, card).Mana; got != (model.ManaCost{Generic: tc.want}) {
				t.Errorf("cycling costs %v, want {%d}", got, tc.want)
			}
			if err := g.ActivateAbility(0, card, 0, engine.CastChoices{}); err != nil {
				t.Fatalf("ActivateAbility(cycling) returned unexpected error: %v", err)
			}
			untapped := 0
			for _, id := range g.Permanents(0) {
				if o, _ := g.Object(id); o.Types.Has(model.CardTypeLand) && !o.Tapped {
					untapped++
				}
			}
			if untapped != 6-tc.want {
				t.Errorf("%d lands left untapped, want %d", untapped, 6-tc.want)
			}
		})
	}
}

// TestRule400_7_ACycledCardIsNotTheCardItWasInTheHand checks 400.7: the card in the graveyard is a new object, and the one that was in the hand can't be cycled again.
func TestRule400_7_ACycledCardIsNotTheCardItWasInTheHand(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, cyclingStart(hystrodon))
	card := inHand(t, g, 0, hystrodon)
	if err := g.ActivateAbility(0, card, 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(cycling) returned unexpected error: %v", err)
	}

	if err := g.ActivateAbility(0, card, 0, engine.CastChoices{}); !errors.Is(err, engine.ErrNoSuchPermanent) {
		t.Errorf("ActivateAbility(cycling) again error = %v, want %v", err, engine.ErrNoSuchPermanent)
	}
	if got := g.Stack(); len(got) != 1 {
		t.Errorf("stack = %v, want one ability", names(g, got))
	}
}

// TestRule702_26b_APhasedOutPermanentsAbilityCantBeActivated checks 702.26b: phased out, Lightning Greaves is treated as though it didn't exist, so there is no permanent to equip with.
func TestRule702_26b_APhasedOutPermanentsAbilityCantBeActivated(t *testing.T) {
	t.Parallel()

	s := cyclingStart()
	s.Battlefield = []engine.Permanent{{Card: "Lightning Greaves", PhasedOut: true}}
	g := mustStartAt(t, engine.Config{}, s)

	const greaves, equip = model.ObjectID(1), 1 // the start's first permanent; after its static ability
	if !g.IsPhasedOut(greaves) {
		t.Fatalf("IsPhasedOut(%d) = false, want the Greaves", greaves)
	}
	if err := g.ActivateAbility(0, greaves, equip, engine.CastChoices{}); !errors.Is(err, engine.ErrNoSuchPermanent) {
		t.Errorf("ActivateAbility(equip) error = %v, want %v", err, engine.ErrNoSuchPermanent)
	}
}

// tectonicReformation is Tectonic Reformation: "Each land card in your hand has cycling {R}. / Cycling {2}".
func tectonicReformation() *model.OracleCard {
	lands := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand), Controller: model.You()}
	return model.Permanent(model.CopiableValues{
		Name:     "Tectonic Reformation",
		ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorRed: 1}},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:   "Each land card in your hand has cycling {R}.\nCycling {2} ({2}, Discard this card: Draw a card.)",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Zones: model.NewZoneSet(model.ZoneHand), Filter: lands},
				Mods:    []model.Mod{model.GrantAbility{Ability: model.Cycling(model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}}})}},
			}},
			model.Cycling(model.Cost{Mana: model.ManaCost{Generic: 2}}),
		},
	})
}

// TestRule613_1f_ACardInHandIsActivatedThroughAnAbilityGrantedToIt checks 613.1f, 602.2: under Tectonic Reformation, a Forest in the hand, which prints no such ability,
// is listed and cycled with cycling {R}.
func TestRule613_1f_ACardInHandIsActivatedThroughAnAbilityGrantedToIt(t *testing.T) {
	t.Parallel()

	s := cyclingStart("Forest")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Tectonic Reformation"})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, tectonicReformation())}, s)
	forest := inHand(t, g, 0, "Forest")

	const cycling = 1 // after the Forest's mana ability
	offers := offered(g, 0, forest)
	if a, ok := offers[cycling]; len(offers) != 1 || !ok || a.Cost.Mana != (model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}}) {
		t.Fatalf("Actions(0) offers %+v of the Forest, want its cycling {R} alone", offers)
	}
	if err := g.ActivateAbility(0, forest, cycling, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(cycling) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	if got := names(g, g.Hand(0)); len(got) != 1 || got[0] != "Island" {
		t.Errorf("hand = %v, want the Island drawn", got)
	}
}

// TestRule113_6_ALandInHandWithoutAGrantedAbilityHasNothingToActivate checks 113.6: with no Tectonic Reformation, a Forest in the hand has nothing to activate.
func TestRule113_6_ALandInHandWithoutAGrantedAbilityHasNothingToActivate(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, cyclingStart("Forest"))

	if got := offered(g, 0, inHand(t, g, 0, "Forest")); len(got) != 0 {
		t.Errorf("Actions(0) offers %+v of the Forest, want nothing", got)
	}
}

// TestRule702_29c_OnlyACardDiscardedToPayForCyclingIsCycled checks 702.29c: Drannith Healer's "whenever you cycle another card" triggers on the Hystrodon's
// cycling, and not on the channel ability of Twinshot Sniper, which discards its card as a cost and isn't a cycling ability.
func TestRule702_29c_OnlyACardDiscardedToPayForCyclingIsCycled(t *testing.T) {
	t.Parallel()

	healer := model.Permanent(model.CopiableValues{
		Name:     "Drannith Healer",
		ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 1}},
		Types:    model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Human", "Cleric"), Power: 2, Toughness: 2,
		Abilities: []model.Ability{
			model.Whenever(model.Cycles(model.You(), model.A(model.ObjectFilter{Another: true})), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })),
			model.Cycling(model.Cost{Mana: model.ManaCost{Generic: 1}}),
		},
	})
	twoDamage := model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), 2, targets...) })
	sniper := model.Permanent(model.CopiableValues{
		Name:     "Twinshot Sniper",
		ManaCost: model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorRed: 1}},
		Types:    model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf("Goblin", "Archer"), Power: 2, Toughness: 3,
		Keywords: model.NewKeywordSet(model.KeywordReach),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), twoDamage),
			model.ActivatedAbility{Cost: model.Cost{Mana: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorRed: 1}}, DiscardSelf: true}, Effect: twoDamage},
		},
	})
	for _, tc := range []struct {
		card    string
		ability int
		choices engine.CastChoices
		life    int
	}{
		{card: hystrodon, ability: 0, life: 21},
		{card: "Twinshot Sniper", ability: 1, choices: engine.CastChoices{Targets: oneEach(model.TargetPlayer(1))}, life: 20},
	} {
		t.Run(tc.card, func(t *testing.T) {
			t.Parallel()

			s := cyclingStart(tc.card)
			s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Drannith Healer"})
			g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, healer, sniper)}, s)

			if err := g.ActivateAbility(0, inHand(t, g, 0, tc.card), tc.ability, tc.choices); err != nil {
				t.Fatalf("ActivateAbility(0, %s) returned unexpected error: %v", tc.card, err)
			}
			resolveStack(t, g)

			if player, _ := g.Player(0); player.Life != tc.life {
				t.Errorf("Player(0).Life = %d, want %d", player.Life, tc.life)
			}
		})
	}
}
