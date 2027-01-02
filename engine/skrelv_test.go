package engine_test

// Skrelv, Defector Mite: "{W/P}, {T}: Choose a color. Another target creature you control gains toxic 1 and hexproof from that color until end of turn.
// It can't be blocked by creatures of that color this turn."

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// choosing returns a chooser that has every choice of a color be that color, and the others be the default.
func choosing(color model.Color) engine.Chooser {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		for i, o := range c.Options {
			if o.Kind == choices.OptionKindColor && o.Color == color {
				return []int{i}
			}
		}
		return nil
	}}
}

// mustResolveSkrelv puts Skrelv, Defector Mite and a creature, which player 0 controls, onto the battlefield, and has Skrelv's ability resolve with the color chosen, targeting the creature.
// It returns the creature.
func mustResolveSkrelv(t *testing.T, color model.Color, creature string) (*engine.Game, model.ObjectID) {
	t.Helper()

	g := mustNewGameInMainPhaseWith(t, choosing(color))
	id := engine.PutOntoBattlefield(g, 0, skrelv)
	target := engine.PutOntoBattlefield(g, 0, creature)
	engine.AddMana(g, 0, W)
	if err := g.ActivateAbility(0, id, skrelvsAbility, engine.CastChoices{Targets: oneEach(model.TargetObject(target))}); err != nil {
		t.Fatalf("ActivateAbility(0, %s) returned unexpected error: %v", skrelv, err)
	}
	passAll(t, g) // the ability resolves
	return g, target
}

// canTarget reports whether player p, casting the card, can choose the permanent for a target of it.
func canTarget(g *engine.Game, p model.PlayerID, card string, target model.ObjectID) bool {
	id := engine.PutInHand(g, p, card)[0]
	for _, m := range g.CastOptions(p, id, engine.CastChoices{}).Modes {
		for _, t := range m.Targets {
			if slices.Contains(t.Candidates, model.TargetObject(target)) {
				return true
			}
		}
	}
	return false
}

// TestRule702_164c_SkrelvGivesToxic1ToTheCreatureItTargets checks 702.164b, 702.164c, 120.3g: the creature gains toxic 1, so combat damage it deals gives the player a poison counter;
// a creature that has toxic 1 already, Venerated Rotpriest, has a total toxic value of 2: two poison counters.
func TestRule702_164c_SkrelvGivesToxic1ToTheCreatureItTargets(t *testing.T) {
	t.Parallel()

	tests := []struct {
		creature string
		want     int
	}{
		{creature: "Grizzly Bears", want: 1},
		{creature: "Venerated Rotpriest", want: 2},
	}
	for _, tc := range tests {
		t.Run(tc.creature, func(t *testing.T) {
			t.Parallel()

			g, target := mustResolveSkrelv(t, W, tc.creature)
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: target, Defender: 1})
			mustPassUntil(t, g, 1, model.StepCombatDamage)

			if got := g.PoisonCounters(1); got != tc.want {
				t.Errorf("PoisonCounters(1) after %s with Skrelv's toxic 1 dealt combat damage = %d, want %d", tc.creature, got, tc.want)
			}
		})
	}
}

// TestRule702_164b_EachOfSkrelvsGrantsIsAToxicAbilityOfItsOwn checks 702.164b, 113.2c: Skrelv's ability resolves on Venerated Rotpriest (toxic 1), a second Skrelv enters
// and is kept by the legend rule (704.5j), and its ability resolves on the Rotpriest too: the Rotpriest has three toxic 1 abilities, for a total toxic value of 3.
func TestRule702_164b_EachOfSkrelvsGrantsIsAToxicAbilityOfItsOwn(t *testing.T) {
	t.Parallel()

	var second model.ObjectID
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionKeepLegendary {
			return indexes(c, second)
		}
		chosen, _ := choosing(W).Choose(v, c)
		return chosen
	}})
	rotpriest := engine.PutOntoBattlefield(g, 0, "Venerated Rotpriest")
	for range 2 {
		second = engine.PutOntoBattlefield(g, 0, skrelv)
		engine.PerformStateBasedActions(g) // the legend rule keeps the Skrelv that just entered
		engine.AddMana(g, 0, W)
		if err := g.ActivateAbility(0, second, skrelvsAbility, engine.CastChoices{Targets: oneEach(model.TargetObject(rotpriest))}); err != nil {
			t.Fatalf("ActivateAbility(0, %s) returned unexpected error: %v", skrelv, err)
		}
		passAll(t, g) // the ability resolves
	}
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: rotpriest, Defender: 1})
	mustPassUntil(t, g, 1, model.StepCombatDamage)

	if got := g.PoisonCounters(1); got != 3 {
		t.Errorf("PoisonCounters(1) after Venerated Rotpriest with two of Skrelv's toxic 1 dealt combat damage = %d, want 3", got)
	}
}

// TestRule113_10b_AnEffectRemovingToxicRemovesEveryInstanceFromItsCreatureAlone checks 113.10b, 702.164b: an effect has a creature lose toxic.
// Venerated Rotpriest that Skrelv gave toxic 1 loses its printed toxic 1 and the one granted, and gives no poison counter; one with no grant loses its printed one,
// and another Venerated Rotpriest, a card with the same face, keeps its own and gives one.
// No card of the catalog removes toxic: the test creates the effect, as one would.
func TestRule113_10b_AnEffectRemovingToxicRemovesEveryInstanceFromItsCreatureAlone(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		granted bool
	}{
		{name: "printed_and_granted", granted: true},
		{name: "printed_only", granted: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var g *engine.Game
			var losing model.ObjectID
			if tc.granted {
				g, losing = mustResolveSkrelv(t, W, "Venerated Rotpriest")
			} else {
				g = mustNewGameInMainPhase(t)
				losing = engine.PutOntoBattlefield(g, 0, "Venerated Rotpriest")
			}
			keeping := engine.PutOntoBattlefield(g, 0, "Venerated Rotpriest")
			engine.Create(g, losing, 0, model.UntilEndOfTurn, model.Continuous{
				Objects: model.TheseObjects{losing}, Mods: []model.Mod{model.LoseKeywords{Keywords: model.NewKeywordSet(model.KeywordToxic)}},
			})
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: losing, Defender: 1}, model.Attack{Attacker: keeping, Defender: 1})
			mustPassUntil(t, g, 1, model.StepCombatDamage)

			if got := g.PoisonCounters(1); got != 1 {
				t.Errorf("PoisonCounters(1) after two Venerated Rotpriests, one without toxic, dealt combat damage = %d, want 1", got)
			}
		})
	}
}

// TestRule702_11d_HexproofFromAColorStopsSpellsOfThatColorOfOpponents checks 702.11d, 115.1, 601.2c: with white chosen, the creature can't be the target of a white spell an opponent controls,
// Swords to Plowshares, but can be of a black one, Heartless Act, and its controller can target it with a white one.
func TestRule702_11d_HexproofFromAColorStopsSpellsOfThatColorOfOpponents(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		p     model.PlayerID
		card  string
		color model.Color
		want  bool
	}{
		{name: "opponents_spell_of_the_color", p: 1, card: "Swords to Plowshares", color: W, want: false},
		{name: "opponents_spell_of_another_color", p: 1, card: "Heartless Act", color: W, want: true},
		{name: "controllers_spell_of_the_color", p: 0, card: "Swords to Plowshares", color: W, want: true},
		{name: "the_color_chosen_is_the_one_stopped", p: 1, card: "Heartless Act", color: B, want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g, target := mustResolveSkrelv(t, tc.color, "Grizzly Bears")

			if got := canTarget(g, tc.p, tc.card, target); got != tc.want {
				t.Errorf("player %d can target the creature with %s after %v is chosen = %t, want %t", tc.p, tc.card, tc.color, got, tc.want)
			}
		})
	}
}

// TestRule702_11e_AnEffectRemovingHexproofRemovesHexproofFrom checks 702.11e, 113.10b, 613.7: with white chosen for Skrelv's ability, an effect that has the creature lose hexproof
// takes its hexproof from white too, so an opponent can target it with Swords to Plowshares. A second Skrelv, kept by the legend rule (704.5j), then gives it hexproof from black,
// a later effect the loss doesn't apply to: an opponent can still target it with Swords to Plowshares, a white spell, and can't with Heartless Act, a black one.
// No card of the catalog removes hexproof: the test creates the effect, as one would.
func TestRule702_11e_AnEffectRemovingHexproofRemovesHexproofFrom(t *testing.T) {
	t.Parallel()

	color := W
	var skrelvID model.ObjectID
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionKeepLegendary {
			return indexes(c, skrelvID)
		}
		chosen, _ := choosing(color).Choose(v, c)
		return chosen
	}})
	target := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	resolveSkrelv := func() {
		skrelvID = engine.PutOntoBattlefield(g, 0, skrelv)
		engine.PerformStateBasedActions(g) // the legend rule keeps the Skrelv that just entered
		engine.AddMana(g, 0, W)
		if err := g.ActivateAbility(0, skrelvID, skrelvsAbility, engine.CastChoices{Targets: oneEach(model.TargetObject(target))}); err != nil {
			t.Fatalf("ActivateAbility(0, %s) returned unexpected error: %v", skrelv, err)
		}
		passAll(t, g) // the ability resolves
	}
	resolveSkrelv()
	engine.Create(g, target, 0, model.UntilEndOfTurn, model.Continuous{
		Objects: model.TheseObjects{target}, Mods: []model.Mod{model.LoseKeywords{Keywords: model.NewKeywordSet(model.KeywordHexproof)}},
	})

	if !canTarget(g, 1, "Swords to Plowshares", target) {
		t.Errorf("player 1 can't target the creature with Swords to Plowshares once it lost hexproof, want hexproof from white lost with it")
	}

	color = B
	resolveSkrelv()

	if !canTarget(g, 1, "Swords to Plowshares", target) {
		t.Errorf("player 1 can't target the creature with Swords to Plowshares after it gained hexproof from black, want its hexproof from white still lost")
	}
	if canTarget(g, 1, "Heartless Act", target) {
		t.Errorf("player 1 can target the creature with Heartless Act after it gained hexproof from black, want the later hexproof from black kept")
	}
}

// TestRule509_1b_SkrelvMakesTheCreatureUnblockableByCreaturesOfTheColor checks 509.1b: with green chosen, a green creature, Grizzly Bears, can't be declared as a blocker of it,
// and a red one, Boggart Brute, can; with white chosen, Grizzly Bears can.
func TestRule509_1b_SkrelvMakesTheCreatureUnblockableByCreaturesOfTheColor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		color   model.Color
		blocker string
		wantErr error
	}{
		{name: "blocker_of_the_color", color: G, blocker: "Grizzly Bears", wantErr: engine.ErrCantBlock},
		{name: "blocker_of_another_color", color: G, blocker: "Boggart Brute"},
		{name: "another_color_chosen", color: W, blocker: "Grizzly Bears"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g, target := mustResolveSkrelv(t, tc.color, "Grizzly Bears")
			blocker := engine.PutOntoBattlefield(g, 1, tc.blocker)
			other := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: target, Defender: 1}, model.Attack{Attacker: other, Defender: 1}) // so player 1 has a declaration to make
			passAll(t, g)

			err := g.DeclareBlockers(1, []model.Block{{Blocker: blocker, Attacker: target}})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareBlockers(1, %s blocking the creature) with %v chosen error = %v, want %v", tc.blocker, tc.color, err, tc.wantErr)
			}
		})
	}
}

// TestRule509_1b_TwoEffectsThatMakeACreatureUnblockableByColorsStopBothColors checks 509.1b, 611.2c: Skrelv's ability resolves with green chosen, then a second effect has the same
// creature can't be blocked by red creatures: Grizzly Bears, a green creature, and Boggart Brute, a red one, can't be declared as blockers of it, and Serra Angel, a white one, can.
func TestRule509_1b_TwoEffectsThatMakeACreatureUnblockableByColorsStopBothColors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		blocker string
		wantErr error
	}{
		{blocker: "Grizzly Bears", wantErr: engine.ErrCantBlock},
		{blocker: "Boggart Brute", wantErr: engine.ErrCantBlock},
		{blocker: "Serra Angel"},
	}
	for _, tc := range tests {
		t.Run(tc.blocker, func(t *testing.T) {
			t.Parallel()

			g, target := mustResolveSkrelv(t, G, "Grizzly Bears")
			engine.Create(g, target, 0, model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects{target}, Mod: model.CantBeBlocked{By: model.ObjectFilter{Colors: model.NewColors(model.ColorRed)}}}}})
			blocker := engine.PutOntoBattlefield(g, 1, tc.blocker)
			other := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: target, Defender: 1}, model.Attack{Attacker: other, Defender: 1})
			passAll(t, g)

			err := g.DeclareBlockers(1, []model.Block{{Blocker: blocker, Attacker: target}})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareBlockers(1, %s blocking the creature) with green chosen and red from another effect error = %v, want %v", tc.blocker, err, tc.wantErr)
			}
		})
	}
}

// TestRule514_2_SkrelvsGrantsEndInCleanup checks 514.2: next turn the creature the ability targeted has no toxic, no hexproof from the color and can be blocked by a creature of it.
func TestRule514_2_SkrelvsGrantsEndInCleanup(t *testing.T) {
	t.Parallel()

	for _, blocked := range []bool{false, true} {
		t.Run(map[bool]string{false: "unblocked", true: "blocked"}[blocked], func(t *testing.T) {
			t.Parallel()

			g, target := mustResolveSkrelv(t, G, "Grizzly Bears")
			blocker := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			mustPassUntil(t, g, g.PlayerCount()+1, model.StepDeclareAttackers) // player 0 again
			mustDeclareAttackers(t, g, model.Attack{Attacker: target, Defender: 1})
			passAll(t, g)

			if blocked {
				mustDeclareBlockers(t, g, 1, model.Block{Blocker: blocker, Attacker: target})
			} else {
				mustDeclareBlockers(t, g, 1)
				passAll(t, g) // combat damage
				if got := g.PoisonCounters(1); got != 0 {
					t.Errorf("PoisonCounters(1) = %d, want 0: toxic 1 ended", got)
				}
			}
			if !canTarget(g, 1, "Heartless Act", target) {
				t.Errorf("player 1 can't target the creature with Heartless Act, want hexproof from green ended")
			}
		})
	}
}

// TestRule613_1f_AnEffectRemovingAllAbilitiesTakesToxicAndHexproofButNotTheBlockingRestriction checks 613.1f, 611.2c, 509.1b: Humility, which enters after Skrelv's ability resolved with black chosen,
// takes the toxic 1 and the hexproof from black from the creature, and not the restriction that creatures of that color can't block it, which isn't an ability it has.
func TestRule613_1f_AnEffectRemovingAllAbilitiesTakesToxicAndHexproofButNotTheBlockingRestriction(t *testing.T) {
	t.Parallel()

	setup := func(t *testing.T) (*engine.Game, model.ObjectID) {
		t.Helper()

		g, target := mustResolveSkrelv(t, B, "Grizzly Bears")
		engine.PutOntoBattlefield(g, 1, "Humility")
		return g, target
	}

	t.Run("no_toxic", func(t *testing.T) {
		t.Parallel()

		g, target := setup(t)
		mustReachDeclareAttackers(t, g)
		mustDeclareAttackers(t, g, model.Attack{Attacker: target, Defender: 1})
		mustPassUntil(t, g, 1, model.StepCombatDamage)

		if got := g.PoisonCounters(1); got != 0 {
			t.Errorf("PoisonCounters(1) after the creature dealt combat damage under Humility = %d, want 0: toxic 1 was lost", got)
		}
	})
	t.Run("no_hexproof", func(t *testing.T) {
		t.Parallel()

		g, target := setup(t)

		if !canTarget(g, 1, "Heartless Act", target) {
			t.Errorf("player 1 can't target the creature with Heartless Act under Humility, want hexproof from black lost")
		}
	})
	t.Run("still_unblockable_by_the_color", func(t *testing.T) {
		t.Parallel()

		g, target := setup(t)
		blocker := engine.PutOntoBattlefield(g, 1, "Necrogen Rotpriest")
		other := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		mustReachDeclareAttackers(t, g)
		mustDeclareAttackers(t, g, model.Attack{Attacker: target, Defender: 1}, model.Attack{Attacker: other, Defender: 1})
		passAll(t, g)

		err := g.DeclareBlockers(1, []model.Block{{Blocker: blocker, Attacker: target}})
		if !errors.Is(err, engine.ErrCantBlock) {
			t.Errorf("DeclareBlockers(1, a black creature blocking the creature) under Humility error = %v, want %v", err, engine.ErrCantBlock)
		}
	})
}

// TestRule702_11d_HexproofFromAColorStopsAbilitiesOfSourcesOfThatColor checks 702.11d, 115.1, 602.2b: an ability of Kellogg, Dangerous Mind, a black and red permanent player 1 controls,
// can't target the creature if black or red was chosen, and can if white was; the check is made on activation, so the Treasures are not sacrificed.
func TestRule702_11d_HexproofFromAColorStopsAbilitiesOfSourcesOfThatColor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		color   model.Color
		wantErr error
	}{
		{name: "source_of_the_color", color: B, wantErr: engine.ErrIllegalTarget},
		{name: "multicolor_source_with_the_color", color: R, wantErr: engine.ErrIllegalTarget},
		{name: "another_color_chosen", color: W},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg, decks := testConfig(t)
			cfg.Chooser = choosing(tc.color)
			g := mustNewGameFrom(t, cfg, decks)
			mustPassUntil(t, g, 2, model.StepPrecombatMain) // player 1's turn: Kellogg's ability is for sorcery speed
			id := engine.PutOntoBattlefield(g, 0, skrelv)
			target := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			kellogg := engine.PutOntoBattlefield(g, 1, "Kellogg, Dangerous Mind")
			var treasures []model.ObjectID
			for range 5 {
				treasures = append(treasures, engine.PutTokenOntoBattlefield(g, 1, model.TreasureToken()))
			}
			mustPass(t, g, 1) // player 1 passes, and player 0 receives priority
			engine.AddMana(g, 0, W)
			if err := g.ActivateAbility(0, id, skrelvsAbility, engine.CastChoices{Targets: oneEach(model.TargetObject(target))}); err != nil {
				t.Fatalf("ActivateAbility(0, %s) returned unexpected error: %v", skrelv, err)
			}
			passAll(t, g) // the ability resolves

			err := g.ActivateAbility(1, kellogg, kelloggGainsControl, engine.CastChoices{Targets: oneEach(model.TargetObject(target)), Paid: treasures})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("ActivateAbility(1, Kellogg, 0) targeting the creature with %v chosen error = %v, want %v", tc.color, err, tc.wantErr)
			}
		})
	}
}

// TestRule509_1b_SkrelvsRestrictionStopsMulticolorBlockersOfTheColorOnly checks 509.1b, 105.2: with green chosen, Necrogen Rotpriest, a black and green creature, can't be declared as a blocker,
// and Darksteel Myr, a colorless artifact creature, can.
func TestRule509_1b_SkrelvsRestrictionStopsMulticolorBlockersOfTheColorOnly(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		blocker string
		wantErr error
	}{
		{name: "multicolor_blocker_with_the_color", blocker: "Necrogen Rotpriest", wantErr: engine.ErrCantBlock},
		{name: "colorless_blocker", blocker: "Darksteel Myr"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g, target := mustResolveSkrelv(t, G, "Grizzly Bears")
			blocker := engine.PutOntoBattlefield(g, 1, tc.blocker)
			other := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: target, Defender: 1}, model.Attack{Attacker: other, Defender: 1})
			passAll(t, g)

			err := g.DeclareBlockers(1, []model.Block{{Blocker: blocker, Attacker: target}})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareBlockers(1, %s blocking the creature) with green chosen error = %v, want %v", tc.blocker, err, tc.wantErr)
			}
		})
	}
}
