package engine_test

// Which physical card an event and an object are about (#245, docs/adr/0003-events-told-per-act.md).

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

const bonecrusher = "Bonecrusher Giant"

// TestRule121_1_ADrawNamesTheCardDrawn checks 121.1, 400.7: the draw of the draw step names the card in the hand.
func TestRule121_1_ADrawNamesTheCardDrawn(t *testing.T) {
	t.Parallel()

	o := &observed{}
	s := startAt(model.StepUpkeep)
	s.Players[0].Library = engine.NewLibrary("Forest")
	g := mustStartAt(t, engine.Config{Observer: o}, s)

	passAll(t, g)

	hand := g.Hand(0)
	if len(hand) != 1 {
		t.Fatalf("Hand(0) = %v, want the card drawn", hand)
	}
	if want := model.Event(model.Drawn{Player: 0, Nth: 1, Card: hand[0]}); !slices.Contains(o.events(), want) {
		t.Errorf("observer was told %v, want %v among it", o.events(), want)
	}
}

// TestRule402_3_AViewDoesntNameTheCardDrawnInTheCausesOfATrigger checks 402.3, 603.2: what triggered Niv-Mizzet tells the cards drawn to the player who drew them alone,
// as the triggers wait to be put on the stack and once they are there.
func TestRule402_3_AViewDoesntNameTheCardDrawnInTheCausesOfATrigger(t *testing.T) {
	t.Parallel()

	s := discardStart("Careful Study", nil, []string{"Forest", "Forest"}, nil, nil)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Niv-Mizzet, the Firemind"})
	g := mustStartAt(t, engine.Config{Chooser: engine.Declining{}}, s)
	drawn := func(causes []model.Event) model.ObjectID {
		if len(causes) == 1 {
			if d, ok := causes[0].(model.Drawn); ok {
				return d.Card
			}
		}
		t.Fatalf("Causes = %v, want one draw", causes)
		return 0
	}

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell() returned unexpected error: %v", err)
	}
	mustChoose(t, g, 0) // the land that pays for it
	passAll(t, g)       // Careful Study draws two cards, which it has them discard, and the game asks how to order the two triggers

	read := func(triggered []engine.TriggeredAbility) (cards []model.ObjectID) {
		for _, a := range triggered {
			cards = append(cards, drawn(a.Causes))
		}
		return cards
	}
	cards := read(g.Triggered())
	if len(cards) != 2 || slices.Contains(cards, 0) {
		t.Fatalf("the game reads the cards drawn as %v, want two", cards)
	}
	for p, want := range [][]model.ObjectID{cards, {0, 0}} {
		if got := read(g.ViewOf(model.PlayerID(p)).Triggered()); !slices.Equal(got, want) {
			t.Errorf("player %d reads the cards drawn as %v as the triggers wait, want %v", p, got, want)
		}
	}

	mustChoose(t, g, 0, 1) // order the two triggers
	mustChoose(t, g, 0)    // the target of the first one put on the stack

	for p, want := range []model.ObjectID{cards[0], 0} {
		o, _ := g.ViewOf(model.PlayerID(p)).Object(g.Stack()[0])
		if got := drawn(o.Causes); got != want {
			t.Errorf("player %d reads the card drawn as %d on the stack, want %d", p, got, want)
		}
	}
	if o := mustObject(t, g, g.Stack()[0]); drawn(o.Causes) != cards[0] {
		t.Errorf("the game reads the card drawn as %d, want %d: a view writes a copy", drawn(o.Causes), cards[0])
	}
}

// namedCards returns the names [engine.Game.CardName] gives, over more IDs than the game has, sorted.
func namedCards(g *engine.Game) []string {
	var names []string
	for c := model.CardID(-1); c < 100; c++ {
		if name := g.CardName(c); name != "" {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

// TestRule716_3b_AnAdventureIsItsCardUnderAnotherName checks 716.3b, 400.7: on the stack, Stomp has its own name and is still the card Bonecrusher Giant,
// which each object the card has been names.
func TestRule716_3b_AnAdventureIsItsCardUnderAnotherName(t *testing.T) {
	t.Parallel()

	s := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Mountain"}, engine.Permanent{Card: "Mountain"})
	s.Players[0].Hand = []string{bonecrusher, bonecrusher}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, bonecrusherGiant())}, s)
	held, other := g.Hand(0)[0], g.Hand(0)[1]
	card := mustObject(t, g, held).Card

	mustCastID(t, g, 0, held, engine.CastChoices{Way: spellcast.Way{Form: model.FormAdventure}, Targets: oneEach(model.TargetPlayer(1))})
	stomp := mustObject(t, g, lastIn(g.Stack()))
	resolveStack(t, g)

	if stomp.Name != "Stomp" || stomp.Card != card || g.CardName(stomp.Card) != bonecrusher {
		t.Errorf("the spell is %q, card %d named %q, want Stomp, card %d named %s", stomp.Name, stomp.Card, g.CardName(stomp.Card), card, bonecrusher)
	}
	for _, id := range []model.ObjectID{held, g.Exile()[0]} {
		if got := mustObject(t, g, id).Card; got != card || got == 0 {
			t.Errorf("Object(%d).Card = %d, want %d", id, got, card)
		}
	}
	if got := mustObject(t, g, other).Card; got == card {
		t.Errorf("both Bonecrusher Giants are card %d, want two cards", got)
	}
}

// TestRule108_3_ACardCastByAnotherPlayerIsStillItsOwners checks 108.3, 108.4: player 0 casts the Grizzly Bears that Hostage Taker exiled from player 1.
func TestRule108_3_ACardCastByAnotherPlayerIsStillItsOwners(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, permanentOfPlayer(1, "Grizzly Bears")))
	bears := mustObject(t, g, g.Permanents(1)[0]).Card
	mustCastWith(t, g, 0, "Hostage Taker", engine.CastChoices{}, model.ColorBlue, model.ColorBlack, model.ColorBlack, model.ColorBlack)
	resolveStack(t, g)

	mustCastID(t, g, 0, g.Exile()[0], engine.CastChoices{}, model.ColorBlue, model.ColorBlue)

	spell := mustObject(t, g, lastIn(g.Stack()))
	if spell.Card != bears || spell.Owner != 1 || spell.Controller != 0 {
		t.Errorf("the spell is card %d of player %d cast by player %d, want card %d of player 1 cast by player 0", spell.Card, spell.Owner, spell.Controller, bears)
	}
}

// TestRule108_2_AnAbilityATokenAndAnEmblemAreNoCard checks 108.2, 108.2b, 111.6, 114.5: of Whirler Rogue's ability and Thopters, and of Liliana's emblem, none is a card.
func TestRule108_2_AnAbilityATokenAndAnEmblemAreNoCard(t *testing.T) {
	t.Parallel()

	const rogue, liliana = "Whirler Rogue", "Liliana, the Last Hope"
	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: liliana, Counters: model.CountersOf(model.CounterKindLoyalty, 7)}))
	before := namedCards(g)

	mustCastWith(t, g, 0, rogue, engine.CastChoices{}, model.ColorBlue, model.ColorBlue, model.ColorBlue, model.ColorBlue)
	passAll(t, g) // the Rogue resolves
	ability := mustObject(t, g, lastIn(g.Stack()))
	resolveStack(t, g)
	mustActivateAbility(t, g, g.Permanents(0)[0], 2)
	resolveStack(t, g)

	tokens := slices.DeleteFunc(g.Permanents(0), func(id model.ObjectID) bool { return !mustObject(t, g, id).Token })
	if len(tokens) != 2 || len(g.CommandZone(0)) != 1 {
		t.Fatalf("player 0 has %d tokens and %d emblems, want 2 and 1", len(tokens), len(g.CommandZone(0)))
	}
	for _, o := range []engine.Object{ability, mustObject(t, g, tokens[0]), mustObject(t, g, g.CommandZone(0)[0])} {
		if o.Card != 0 {
			t.Errorf("Object(%d).Card = %d, named %q, want 0", o.ID, o.Card, o.Name)
		}
	}
	want := slices.Sorted(slices.Values(append(before, rogue)))
	if got := namedCards(g); !slices.Equal(got, want) {
		t.Errorf("the cards named are %q, want %q", got, want)
	}
}

// TestRule707_12_ACopyOfACardIsNoCard checks 707.12, 707.10, 608.3f: neither the copy of Grizzly Bears that Shiko has player 0 cast nor the token it becomes is a card,
// and the card copied stays one.
func TestRule707_12_ACopyOfACardIsNoCard(t *testing.T) {
	t.Parallel()

	o := &observed{}
	s := startAt(model.StepPrecombatMain)
	s.Players[0].Graveyard = []string{"Grizzly Bears"}
	g := mustStartAt(t, engine.Config{Observer: o}, s)
	bears := mustObject(t, g, g.Graveyard(0)[0]).Card
	mustCastWith(t, g, 0, shiko, engine.CastChoices{}, model.ColorBlue, model.ColorRed, model.ColorWhite, model.ColorColorless, model.ColorColorless)
	passAll(t, g) // Shiko resolves
	passAll(t, g) // her trigger resolves

	copied := mustObject(t, g, lastIn(g.Stack()))
	passAll(t, g)

	token := mustObject(t, g, lastIn(g.Permanents(0)))
	if !token.Token || copied.Card != 0 || token.Card != 0 {
		t.Errorf("the copy is card %d and the permanent card %d (token %t), want 0 for both, a token", copied.Card, token.Card, token.Token)
	}
	if got := mustObject(t, g, g.Exile()[0]).Card; got != bears {
		t.Errorf("the card exiled is card %d, want %d", got, bears)
	}
	if !slices.Contains(o.events(), model.Event(model.SpellCast{Spell: copied.ID})) {
		t.Errorf("observer was told %v, want the copy cast", o.events())
	}
}

// TestRule708_5_AViewDoesntNameTheCardUnderAFaceDownObject checks 708.5, 406.3: the card of a manifested permanent is told to its controller alone, and that of a card
// exiled face down to nobody who may not look at it.
func TestRule708_5_AViewDoesntNameTheCardUnderAFaceDownObject(t *testing.T) {
	t.Parallel()

	var hidden []model.ObjectID
	hide := instant("Test Hide", model.On(anyPermanent(), func(ctx model.Ctx, ids []model.ObjectID) { hidden = model.Became(ctx.ExileFaceDown(ids...)) }))
	g := newPlayerGame(t, 0, nil, manifestSpell(), hide)
	manifested := manifest(t, g, "Hill Giant")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustCastWith(t, g, 0, "Test Hide", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))})
	passAll(t, g)

	for _, tc := range []struct {
		viewer model.PlayerID
		id     model.ObjectID
		want   bool
	}{{0, manifested, true}, {1, manifested, false}, {0, hidden[0], false}, {1, hidden[0], false}} {
		o, ok := g.ViewOf(tc.viewer).Object(tc.id)
		if !ok || (o.Card != 0) != tc.want {
			t.Errorf("ViewOf(%d).Object(%d) = card %d, %t, want a card = %t", tc.viewer, tc.id, o.Card, ok, tc.want)
		}
	}
}
