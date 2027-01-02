package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule903_6_CommanderStartsInTheCommandZone checks 903.6, 408.3: each player's commander starts the game in the command zone, not in their library or hand.
func TestRule903_6_CommanderStartsInTheCommandZone(t *testing.T) {
	t.Parallel()

	commanders := []string{"Atraxa, Praetors' Voice", "Tobias Andrion"}
	g := mustNewGameFrom(t, engine.Config{}, commanderDecks(commanders...))

	if got := g.PlayerCount(); got != 2 {
		t.Errorf("PlayerCount() = %d, want 2", got)
	}
	for i, name := range commanders {
		p := model.PlayerID(i)
		if got, want := names(g, g.CommandZone(p)), []string{name}; !slices.Equal(got, want) {
			t.Errorf("CommandZone(%d) = %q, want %q", p, got, want)
		}
		if got := names(g, g.Hand(p)); len(got) != 0 {
			t.Errorf("Hand(%d) = %q, want empty", p, got)
		}
	}
}

// TestRule903_3_CommanderIsALegendaryCreatureCard checks 903.3, 109.3: a commander must be a legendary creature card, so the game doesn't start with any other card as a commander,
// nor with a card whose characteristics the engine doesn't know.
func TestRule903_3_CommanderIsALegendaryCreatureCard(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		commanders []string
		wantErr    error
	}{
		{name: "noncreature", commanders: []string{"Atraxa, Praetors' Voice", "Sol Ring"}, wantErr: engine.ErrCantBeCommander},
		{name: "unknown_card", commanders: []string{"Atraxa, Praetors' Voice", "Black Lotus"}, wantErr: engine.ErrUnknownCard},
		{name: "one_player", commanders: []string{"Atraxa, Praetors' Voice"}, wantErr: engine.ErrTooFewPlayers},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := engine.Config{Format: model.FormatCommander, Catalog: mustCatalog(t)}
			if _, err := engine.NewGame(cfg, commanderDecks(tc.commanders...)); !errors.Is(err, tc.wantErr) {
				t.Errorf("NewGame with commanders %q error = %v, want %v", tc.commanders, err, tc.wantErr)
			}
		})
	}
}

// TestRule903_8_CommanderIsCastFromTheCommandZone checks 903.8, 601.2a: a player may cast their commander from the command zone, paying its mana cost;
// it resolves onto the battlefield under their control like any creature spell (608.3a).
func TestRule903_8_CommanderIsCastFromTheCommandZone(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	addManaToPlayer0(g, atraxaCost()...)

	if err := g.CastSpell(0, g.CommandZone(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0) returned unexpected error: %v", err)
	}

	if got, want := names(g, g.Stack()), []string{atraxa}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %q, want %q", got, want)
	}
	if got := names(g, g.CommandZone(0)); len(got) != 0 {
		t.Errorf("CommandZone(0) = %q, want empty", got)
	}
	for _, c := range allColors() {
		if got := g.ManaInPool(0, c); got != 0 {
			t.Errorf("ManaInPool(0, %v) after paying {W}{U}{B}{G} = %d, want 0", c, got)
		}
	}
	passAll(t, g)
	if got, want := permanentNames(g, 0), []string{atraxa}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) after the commander resolved = %q, want %q", got, want)
	}
}

// TestRule903_8_OnlyACommanderInTheCommandZoneIsCastFromIt checks 903.8, 601.3: the rules permit a player to cast from the command zone only a commander they own that is there,
// so not one already on the stack, nor another player's.
func TestRule903_8_OnlyACommanderInTheCommandZoneIsCastFromIt(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	addManaToPlayer0(g, atraxaCost()...)
	addManaToPlayer0(g, atraxaCost()...)
	commander := g.CommandZone(0)[0]
	if err := g.CastSpell(0, commander, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Atraxa) returned unexpected error: %v", err)
	}
	if err := g.CastSpell(0, commander, engine.CastChoices{}); !errors.Is(err, engine.ErrNoPermission) {
		t.Errorf("CastSpell(0, Atraxa) with the commander on the stack error = %v, want %v", err, engine.ErrNoPermission)
	}
	if err := g.CastSpell(0, g.CommandZone(1)[0], engine.CastChoices{}); !errors.Is(err, engine.ErrNoPermission) {
		t.Errorf("CastSpell(0, player 1's commander) error = %v, want %v", err, engine.ErrNoPermission)
	}
}

// TestRule302_1_ACreatureCommanderIsCastOnlyWhenTheStackIsEmpty checks 302.1, 903.8: the permission to cast a commander from the command zone doesn't change when it may be cast,
// so Atraxa, a creature without flash, can't be cast in response to Opt, though its owner has priority and the mana for it.
func TestRule302_1_ACreatureCommanderIsCastOnlyWhenTheStackIsEmpty(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	mustCastWith(t, g, 0, "Opt", engine.CastChoices{}, model.ColorBlue)
	addManaToPlayer0(g, atraxaCost()...)
	if err := g.CastSpell(0, g.CommandZone(0)[0], engine.CastChoices{}); !errors.Is(err, engine.ErrCantCastNow) {
		t.Errorf("CastSpell(0, Atraxa) with Opt on the stack error = %v, want %v", err, engine.ErrCantCastNow)
	}
}

// TestRule903_9a_CommanderInTheGraveyardReturnsToTheCommandZone checks 903.9a, 704.3: a commander put into its owner's graveyard may be put into the command zone
// the next time state-based actions are checked; the engine always has the owner do so.
func TestRule903_9a_CommanderInTheGraveyardReturnsToTheCommandZone(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	addManaToPlayer0(g, atraxaCost()...)
	commander := mustCastCommander(t, g)

	mustLoseInCombat(t, g, commander)

	if got, want := names(g, g.CommandZone(0)), []string{atraxa}; !slices.Equal(got, want) {
		t.Errorf("CommandZone(0) after the commander died = %q, want %q", got, want)
	}
	if got := names(g, g.Graveyard(0)); len(got) != 0 {
		t.Errorf("Graveyard(0) after the commander died = %q, want empty", got)
	}
	if got := permanentNames(g, 0); len(got) != 0 {
		t.Errorf("Permanents(0) after the commander died = %q, want empty", got)
	}
}

// TestRule903_9a_CommanderInExileReturnsToTheCommandZone checks 903.9a: a commander put into exile may be put into the command zone
// the next time state-based actions are checked; the engine always has the owner do so.
func TestRule903_9a_CommanderInExileReturnsToTheCommandZone(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	addManaToPlayer0(g, atraxaCost()...)
	commander := mustCastCommander(t, g)
	engine.ExilePermanent(g, commander)

	mustPass(t, g, 0) // state-based actions are checked as player 1 would receive priority

	if got, want := names(g, g.CommandZone(0)), []string{atraxa}; !slices.Equal(got, want) {
		t.Errorf("CommandZone(0) after the commander was exiled = %q, want %q", got, want)
	}
	if got := names(g, g.Exile()); len(got) != 0 {
		t.Errorf("Exile() after the commander was exiled = %q, want empty", got)
	}
}

// TestRule903_9b_CommanderReturnedToHandGoesToTheCommandZone checks 903.9b: a commander that would be put into its owner's hand may be put into the command zone instead;
// the engine always has the owner do so.
func TestRule903_9b_CommanderReturnedToHandGoesToTheCommandZone(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	commander := engine.PutCommanderOntoBattlefield(g, 1, 1)

	mustCastWith(t, g, 0, "Sink into Stupor", engine.CastChoices{Targets: oneEach(model.TargetObject(commander))}, model.ColorBlue, model.ColorBlue, model.ColorBlue)
	passAll(t, g)

	if got, want := names(g, g.CommandZone(1)), []string{atraxa}; !slices.Equal(got, want) {
		t.Errorf("CommandZone(1) after Sink into Stupor returned the commander = %q, want %q", got, want)
	}
	if got := names(g, g.Hand(1)); slices.Contains(got, atraxa) {
		t.Errorf("Hand(1) after Sink into Stupor returned the commander = %q, want it without %s", got, atraxa)
	}
}

// TestRule903_9b_OwnerMayLeaveTheCommanderInTheirHand checks 903.9b: putting the commander into the command zone instead is its owner's choice,
// and one who declines gets it in their hand.
func TestRule903_9b_OwnerMayLeaveTheCommanderInTheirHand(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	cfg := engine.Config{Chooser: picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionReturnToCommandZone {
			return nil
		}
		asked = append(asked, c)
		return []int{}
	}}}
	g := mustNewGameFrom(t, cfg, commanderDecks(atraxa, atraxa))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	commander := engine.PutCommanderOntoBattlefield(g, 1, 1)

	mustCastWith(t, g, 0, "Sink into Stupor", engine.CastChoices{Targets: oneEach(model.TargetObject(commander))}, model.ColorBlue, model.ColorBlue, model.ColorBlue)
	passAll(t, g)

	if len(asked) != 1 || asked[0].Player != 1 {
		t.Errorf("choices to put the commander into the command zone = %+v, want one, for player 1", asked)
	}
	if got, want := names(g, g.Hand(1)), []string{atraxa}; !slices.Equal(got, want) {
		t.Errorf("Hand(1) after player 1 declined = %q, want %q", got, want)
	}
	if got := g.CommandZone(1); len(got) != 0 {
		t.Errorf("CommandZone(1) after player 1 declined = %q, want empty", names(g, got))
	}
}

// TestRule903_9b_DrawnCommanderGoesToTheCommandZone checks 903.9b: a commander that would be put into its owner's hand from anywhere, their library too as they draw it,
// may be put into the command zone instead.
func TestRule903_9b_DrawnCommanderGoesToTheCommandZone(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	engine.PutCommanderOnTopOfLibrary(g, 0, atraxa)

	engine.Draw(g, 0)

	if got, want := names(g, g.CommandZone(0)), []string{atraxa, atraxa}; !slices.Equal(got, want) {
		t.Errorf("CommandZone(0) after player 0 drew their commander = %q, want %q", got, want)
	}
	if got := names(g, g.Hand(0)); slices.Contains(got, atraxa) {
		t.Errorf("Hand(0) after player 0 drew their commander = %q, want it without %s", got, atraxa)
	}
}

// TestRule903_9b_CommanderPutIntoItsLibraryGoesToTheCommandZone checks 903.9b: a commander that an effect would put into its owner's library may be put into
// the command zone instead.
func TestRule903_9b_CommanderPutIntoItsLibraryGoesToTheCommandZone(t *testing.T) {
	t.Parallel()

	sink := instant("Bottom Them", model.Do(func(ctx model.Ctx) {
		ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionBottom}, ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})...)
	}))
	g := mustNewGameFrom(t, engine.Config{Catalog: mustCatalog(t, sink)}, commanderDecks(atraxa, atraxa))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutCommanderOntoBattlefield(g, 1, 1)

	mustCastWith(t, g, 0, "Bottom Them", engine.CastChoices{})
	mustResolveStack(t, g)

	if got, want := names(g, g.CommandZone(1)), []string{atraxa}; !slices.Equal(got, want) {
		t.Errorf("CommandZone(1) after the commander was put on the bottom of the library = %q, want %q", got, want)
	}
}

// TestRule903_9b_ACommanderThatStaysInItsLibraryIsNotOffered checks 903.9b, 701.22a: a commander its owner puts on the bottom as they scry is not put into
// their library from anywhere, so they aren't asked to put it into the command zone instead.
func TestRule903_9b_ACommanderThatStaysInItsLibraryIsNotOffered(t *testing.T) {
	t.Parallel()

	const commander = "Tobias Andrion"
	offered := 0
	cfg := engine.Config{Catalog: mustCatalog(t), Chooser: picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionScry {
			return []int{0}
		}
		if c.Purpose.Action == model.ActionReturnToCommandZone {
			offered++
		}
		return nil
	}}}
	decks := commanderDecks(commander, commander)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island"} // for the draws, Opt's too
	}
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutCommanderOnTopOfLibrary(g, 0, commander)

	mustCastWith(t, g, 0, "Opt", engine.CastChoices{}, model.ColorBlue)
	mustResolveStack(t, g)

	if offered != 0 {
		t.Errorf("offers to put the commander into the command zone = %d, want none", offered)
	}
	if got := names(g, g.Library(0)); len(got) == 0 || got[0] != commander {
		t.Errorf("Library(0) after player 0 scried their commander to the bottom = %q, want %s first", got, commander)
	}
}

// TestReplacementsOfferTheCommandersBeforeThoseOfStaticAbilities checks the order two replacements of a commander's return to hand are offered in, which
// [engine.DefaultChooser] applies them in (616.1e lets its owner choose either): the one the rules give its owner (903.9b) comes before that of a permanent's
// static ability, here Test Hand Exiler. The commander so goes to the command zone without being exiled, which Exile Watcher would see (#277).
func TestReplacementsOfferTheCommandersBeforeThoseOfStaticAbilities(t *testing.T) {
	t.Parallel()

	handExiler := model.Permanent(model.CopiableValues{
		Name: "Test Hand Exiler", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text:    "If a card would be put into a hand from anywhere, exile it instead.",
				Applies: func(_ model.View, m model.ProposedZoneChange) bool { return m.To == model.ZoneHand },
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.To = model.ZoneExile
					return m
				},
			}}}}},
		},
	})
	watcher := testCreature("Exile Watcher", model.WheneverThat(model.Each(func(_ model.View, e model.EnteredZone) bool {
		return e.To == model.ZoneExile
	}), model.DoThat(func(ctx model.Ctx, _ model.EnteredZone) { ctx.GainLife(2, ctx.You()) })))
	g := mustNewGameFrom(t, engine.Config{Catalog: mustCatalog(t, handExiler, watcher)}, commanderDecks(atraxa, atraxa))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	commander := engine.PutCommanderOntoBattlefield(g, 1, 1)
	engine.PutOntoBattlefield(g, 0, "Test Hand Exiler")
	engine.PutOntoBattlefield(g, 0, "Exile Watcher")
	life := g.Life(0)

	mustCastWith(t, g, 0, "Sink into Stupor", engine.CastChoices{Targets: oneEach(model.TargetObject(commander))}, model.ColorBlue, model.ColorBlue, model.ColorBlue)
	mustResolveStack(t, g)

	if got, want := names(g, g.CommandZone(1)), []string{atraxa}; !slices.Equal(got, want) {
		t.Errorf("CommandZone(1) after Sink into Stupor returned the commander = %q, want %q", got, want)
	}
	if got := g.Life(0); got != life {
		t.Errorf("Life(0) = %d, want %d: the commander was never exiled", got, life)
	}
}

// TestRule903_8_CommanderTax checks 903.8, 601.2f: casting a commander from the command zone costs {2} more for each previous time its owner cast it from there this game.
func TestRule903_8_CommanderTax(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	addManaToPlayer0(g, atraxaCost()...)
	mustLoseInCombat(t, g, mustCastCommander(t, g))
	mustPassUntil(t, g, 5, model.StepPostcombatMain)
	addManaToPlayer0(g, atraxaCost()...)
	addManaToPlayer0(g, model.ColorColorless)

	if err := g.CastSpell(0, g.CommandZone(0)[0], engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell(0) the second time with {G}{W}{U}{B}{C} error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	addManaToPlayer0(g, model.ColorColorless)
	if err := g.CastSpell(0, g.CommandZone(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0) the second time with {G}{W}{U}{B}{C}{C} returned unexpected error: %v", err)
	}
	if got, want := names(g, g.Stack()), []string{atraxa}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %q, want %q", got, want)
	}
	if got := g.ManaInPool(0, model.ColorColorless); got != 0 {
		t.Errorf("ManaInPool(0, %v) after paying the commander tax = %d, want 0", model.ColorColorless, got)
	}
}

// TestRule903_10a_CombatDamageFromACommanderIsTracked checks 903.10a: the game keeps count of the combat damage each commander deals each player over the course of the game,
// besides the life it makes them lose (120.3a).
func TestRule903_10a_CombatDamageFromACommanderIsTracked(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)

	mustHitWithCommander(t, g, 1)

	if got := g.CommanderDamage(1, commanderOf(g, 0)); got != 4 {
		t.Errorf("CommanderDamage(1, player 0's commander) after Atraxa hit player 1 = %d, want 4", got)
	}
	if got := g.CommanderDamage(1, commanderOf(g, 2)); got != 0 {
		t.Errorf("CommanderDamage(1, player 2's commander) = %d, want 0", got)
	}
	if got := g.Life(1); got != 36 {
		t.Errorf("Life(1) = %d, want 36", got)
	}
}

// TestRule704_6c_TwentyOneCommanderDamageLoses checks 704.6c, 903.10a: a player who has been dealt 21 or more combat damage by the same commander loses the game
// the next time state-based actions are checked, whatever their life total.
func TestRule704_6c_TwentyOneCommanderDamageLoses(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	engine.DealCommanderDamage(g, 1, commanderOf(g, 0), 17)

	mustHitWithCommander(t, g, 1)

	if got := g.CommanderDamage(1, commanderOf(g, 0)); got != 21 {
		t.Errorf("CommanderDamage(1, player 0's commander) = %d, want 21", got)
	}
	if !g.HasLost(1) {
		t.Errorf("HasLost(1) with 21 combat damage from player 0's commander at %d life = false, want true", g.Life(1))
	}
}

// TestRule903_10a_CommanderDamageAddsUpPerCommander checks 903.10a: only the combat damage dealt by the same commander adds up toward 21,
// not the damage that different commanders dealt the player.
func TestRule903_10a_CommanderDamageAddsUpPerCommander(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	engine.DealCommanderDamage(g, 1, commanderOf(g, 2), 20)

	mustHitWithCommander(t, g, 1)

	if g.HasLost(1) {
		t.Errorf("HasLost(1) with 20 combat damage from player 2's commander and 4 from player 0's = true, want false")
	}
}

// TestRule903_4_ArcaneSignetAddsAColorOfTheCommandersIdentity checks 903.4, 605.3b: Arcane Signet's "{T}: Add one mana of any color in your commander's color identity"
// adds one mana of the color its controller chooses among the colors of the mana symbols in their commander's mana cost.
func TestRule903_4_ArcaneSignetAddsAColorOfTheCommandersIdentity(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	signet := engine.PutOntoBattlefield(g, 0, "Arcane Signet")

	if err := g.TapForMana(0, signet, engine.ManaChoice{Color: model.ColorBlack}); err != nil {
		t.Fatalf("TapForMana(0, Arcane Signet, {Color: %v}) returned unexpected error: %v", model.ColorBlack, err)
	}

	if tapped, ok := g.IsTapped(signet); !tapped || !ok {
		t.Errorf("IsTapped(Arcane Signet) = %t, %t, want true, true", tapped, ok)
	}
	if got := g.ManaInPool(0, model.ColorBlack); got != 1 {
		t.Errorf("ManaInPool(0, %v) = %d, want 1", model.ColorBlack, got)
	}
}

// TestRule903_4_ColorOutsideTheCommandersIdentityCantBeChosen checks 903.4, 105.2c: Arcane Signet can't add a color outside its controller's commander's color identity,
// nor colorless mana, which has no color; the illegal activation is undone (605.3a, 734), so it stays untapped.
// A permanent without a mana ability can't be tapped for mana at all.
func TestRule903_4_ColorOutsideTheCommandersIdentityCantBeChosen(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		card    string
		color   model.Color
		wantErr error
	}{
		{name: "color_outside_identity", card: "Arcane Signet", color: model.ColorRed, wantErr: engine.ErrColorNotInIdentity},
		{name: "colorless", card: "Arcane Signet", color: model.ColorColorless, wantErr: engine.ErrColorNotInIdentity},
		{name: "no_mana_ability", card: "Grizzly Bears", color: model.ColorGreen, wantErr: engine.ErrNoManaAbility},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewCommanderGameInMainPhase(t)
			id := engine.PutOntoBattlefield(g, 0, tc.card)

			if err := g.TapForMana(0, id, engine.ManaChoice{Color: tc.color}); !errors.Is(err, tc.wantErr) {
				t.Errorf("TapForMana(0, %s, {Color: %v}) error = %v, want %v", tc.card, tc.color, err, tc.wantErr)
			}
			if tapped, _ := g.IsTapped(id); tapped {
				t.Errorf("IsTapped(%s) after an illegal activation = true, want false", tc.card)
			}
			if got := g.ManaInPool(0, tc.color); got != 0 {
				t.Errorf("ManaInPool(0, %v) = %d, want 0", tc.color, got)
			}
		})
	}
}

// TestRule605_3b_ArcaneSignetNeedsAColorChoice checks 605.3b, 903.4: Arcane Signet's controller chooses the color of the mana as its ability resolves,
// so activating it without choosing one is illegal and is undone (605.3a, 734); it stays untapped.
func TestRule605_3b_ArcaneSignetNeedsAColorChoice(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	signet := engine.PutOntoBattlefield(g, 0, "Arcane Signet")

	if err := g.TapForMana(0, signet, engine.ManaChoice{}); !errors.Is(err, engine.ErrNoColorChosen) {
		t.Errorf("TapForMana(0, Arcane Signet, {}) error = %v, want %v", err, engine.ErrNoColorChosen)
	}
	if tapped, _ := g.IsTapped(signet); tapped {
		t.Errorf("IsTapped(Arcane Signet) after an illegal activation = true, want false")
	}
}

// TestRule903_4f_ArcaneSignetAddsNoManaWithoutACommander checks 903.4f: without a commander, the color identity Arcane Signet refers to is undefined,
// so its ability can still be activated, tapping it, but adds no mana.
func TestRule903_4f_ArcaneSignetAddsNoManaWithoutACommander(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	signet := engine.PutOntoBattlefield(g, 0, "Arcane Signet")

	if err := g.TapForMana(0, signet, engine.ManaChoice{Color: model.ColorBlue}); err != nil {
		t.Fatalf("TapForMana(0, Arcane Signet, {Color: %v}) without a commander returned unexpected error: %v", model.ColorBlue, err)
	}

	if tapped, ok := g.IsTapped(signet); !tapped || !ok {
		t.Errorf("IsTapped(Arcane Signet) = %t, %t, want true, true", tapped, ok)
	}
	for _, c := range allColors() {
		if got := g.ManaInPool(0, c); got != 0 {
			t.Errorf("ManaInPool(0, %v) = %d, want 0", c, got)
		}
	}
}

// mustCastCommander has the active player cast their commander from the command zone with the mana in their pool, then has every player pass so it resolves;
// it returns the permanent the commander becomes.
func mustCastCommander(t *testing.T, g *engine.Game) model.ObjectID {
	t.Helper()

	p := g.ActivePlayer()
	if err := g.CastSpell(p, g.CommandZone(p)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(%d) returned unexpected error: %v", p, err)
	}
	passAll(t, g)
	permanents := g.Permanents(p)
	if len(permanents) == 0 {
		t.Fatalf("Permanents(%d) after the commander resolved = %q, want the commander last", p, names(g, permanents))
	}
	return permanents[len(permanents)-1]
}

// mustLoseInCombat plays on to player 0's next turn, where the creature, which player 0 cast on turn 1, attacks player 1 and dies blocked by two Giant Spiders, whose reach lets them block a flyer;
// the game then stands in the combat damage step of turn 5.
func mustLoseInCombat(t *testing.T, g *engine.Game, creature model.ObjectID) {
	t.Helper()

	spiders := []model.ObjectID{engine.PutOntoBattlefield(g, 1, "Giant Spider"), engine.PutOntoBattlefield(g, 1, "Giant Spider")}
	mustPassUntil(t, g, 5, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: creature, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: spiders[0], Attacker: creature}, model.Block{Blocker: spiders[1], Attacker: creature})
	passAll(t, g)
	if got := g.Step(); got != model.StepCombatDamage {
		t.Fatalf("Step() after blocking = %v, want %v", got, model.StepCombatDamage)
	}
}

// mustHitWithCommander has player 0 cast Atraxa, their commander, on turn 1 with mana put in their pool for it,
// then plays on to their next turn, where Atraxa attacks the defending player unblocked; the game then stands in the combat damage step of turn 5.
func mustHitWithCommander(t *testing.T, g *engine.Game, defender model.PlayerID) {
	t.Helper()

	addManaToPlayer0(g, atraxaCost()...)
	commander := mustCastCommander(t, g)
	mustPassUntil(t, g, 5, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: commander, Defender: defender})
	mustPassUntil(t, g, 5, model.StepCombatDamage)
}

// commanderOf returns the commander of player p, who has one.
func commanderOf(g *engine.Game, p model.PlayerID) model.CardID { return g.Commanders(p)[0] }

// TestRule903_8_CommanderIsCastWithTheChoicesOfAnySpell checks 903.8, 601.2b-c, 107.3a: a player casting their commander makes the choices they make for any spell:
// they announce X, which adds to its total cost, here of a test-only commander costing {X}{G}, and choose one target for each of its instances of the word "target", here none.
func TestRule903_8_CommanderIsCastWithTheChoicesOfAnySpell(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		choices engine.CastChoices
		want    error
	}{
		{name: "x_paid", choices: engine.CastChoices{X: 2}},
		{name: "x_too_large", choices: engine.CastChoices{X: 3}, want: engine.ErrNotEnoughMana},
		{name: "x_negative", choices: engine.CastChoices{X: -1}, want: engine.ErrIllegalX},
		{name: "a_target", choices: engine.CastChoices{X: 2, Targets: oneEach(model.TargetPlayer(1))}, want: engine.ErrWrongNumberOfTargets},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			commander := engine.PutCommanderInCommandZone(g, 0, model.Permanent(model.CopiableValues{
				Name: "Test Commander", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, X: 1},
				Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
			}))
			addManaToPlayer0(g, model.ColorGreen, model.ColorGreen, model.ColorGreen)

			if err := g.CastSpell(0, commander, tc.choices); !errors.Is(err, tc.want) {
				t.Errorf("CastSpell(0, Test Commander, %+v) with 3 mana error = %v, want %v", tc.choices, err, tc.want)
			}
		})
	}
}

// addManaToPlayer0 puts the mana in player 0's mana pool.
func addManaToPlayer0(g *engine.Game, mana ...model.Color) {
	for _, c := range mana {
		engine.AddMana(g, 0, c)
	}
}

// TestRule800_4a_CommanderControlledByAPlayerWhoLeftReturnsToTheCommandZone checks 800.4a, 903.9a: a commander controlled by a player who leaves the game,
// but owned by another, is exiled, then its owner puts it into the command zone the next time state-based actions are checked.
func TestRule800_4a_CommanderControlledByAPlayerWhoLeftReturnsToTheCommandZone(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	engine.PutCommanderOntoBattlefield(g, 0, 1)
	engine.SetLife(g, 1, 0)

	mustPass(t, g, 0) // state-based actions are checked as player 1 would receive priority

	if !g.HasLost(1) {
		t.Fatalf("HasLost(1) at 0 life = false, want true")
	}
	if got, want := names(g, g.CommandZone(0)), []string{atraxa}; !slices.Equal(got, want) {
		t.Errorf("CommandZone(0) after player 1 left = %q, want %q", got, want)
	}
	if got := names(g, g.Exile()); len(got) != 0 {
		t.Errorf("Exile() after player 1 left = %q, want empty", got)
	}
	if got := permanentNames(g, 1); len(got) != 0 {
		t.Errorf("Permanents(1) after player 1 left = %q, want empty", got)
	}
}

// TestRule903_8_ACommanderIsCastByAPlayerWhoHasPriority checks 903.8, 117.1a: player 1 casts Archangel Avacyn, their commander, which has flash, once they have priority
// in player 0's turn, and not before.
func TestRule903_8_ACommanderIsCastByAPlayerWhoHasPriority(t *testing.T) {
	t.Parallel()

	decks := commanderDecks(atraxa, "Archangel Avacyn")
	for p := range decks {
		decks[p].Library = []string{"Plains", "Plains", "Plains", "Plains", "Plains"}
	}
	g := mustNewGameFrom(t, engine.Config{}, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	avacyn := g.CommandZone(1)[0]
	for range 5 {
		engine.AddMana(g, 1, model.ColorWhite)
	}

	if err := g.CastSpell(1, avacyn, engine.CastChoices{}); !errors.Is(err, engine.ErrNoPriority) {
		t.Errorf("CastSpell(1, Archangel Avacyn) without priority = %v, want %v", err, engine.ErrNoPriority)
	}
	mustPass(t, g, 0) // player 1 has priority
	if err := g.CastSpell(1, avacyn, engine.CastChoices{}); err != nil {
		t.Errorf("CastSpell(1, Archangel Avacyn) with priority in player 0's turn returned unexpected error: %v", err)
	}
}

// TestRule903_8_TheActionsListCastingTheCommanderFromTheCommandZone checks 903.8, 116.1: player 0 is offered to cast Atraxa, Praetors' Voice from their command zone.
func TestRule903_8_TheActionsListCastingTheCommanderFromTheCommandZone(t *testing.T) {
	t.Parallel()

	g := mustNewCommanderGameInMainPhase(t)
	commander := g.CommandZone(0)[0]

	if !slices.ContainsFunc(g.Actions(0), func(a engine.Action) bool { return a.Kind == engine.ActionKindCast && a.Object == commander }) {
		t.Error("Actions(0) doesn't list casting Atraxa from the command zone, want it listed")
	}
}
