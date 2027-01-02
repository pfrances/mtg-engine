package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// forests returns n Forests of player 0's to add to a battlefield.
func forests(n int) []engine.Permanent {
	return slices.Repeat([]engine.Permanent{{Card: "Forest"}}, n)
}

// tappedPermanents counts the permanents among the objects that are tapped.
func tappedPermanents(g *engine.Game, ids ...model.ObjectID) int {
	n := 0
	for _, id := range ids {
		if tapped, _ := g.IsTapped(id); tapped {
			n++
		}
	}
	return n
}

// TestRule508_1h_EachAttackerIsPaidFor checks 508.1h-j: against the tax of Propaganda, of Ghostly Prison and of Windborn Muse, two Grizzly Bears attack player 1 once their controller has paid {4}.
func TestRule508_1h_EachAttackerIsPaidFor(t *testing.T) {
	t.Parallel()

	for name, tax := range map[string]string{"propaganda": "Propaganda", "ghostly_prison": "Ghostly Prison", "windborn_muse": "Windborn Muse"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			battlefield := append([]engine.Permanent{{Card: "Grizzly Bears"}, {Card: "Grizzly Bears"}, permanentOfPlayer(1, tax)}, forests(5)...)
			g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, battlefield...))
			mustReachDeclareAttackers(t, g)

			mustDeclareAttackers(t, g, model.Attack{Attacker: 1, Defender: 1}, model.Attack{Attacker: 2, Defender: 1})

			if got := tappedPermanents(g, 4, 5, 6, 7, 8); got != 4 {
				t.Errorf("tapped Forests = %d, want 4", got)
			}
			if got := tappedPermanents(g, 1, 2); got != 2 {
				t.Errorf("tapped Grizzly Bears = %d, want 2 (508.1f)", got)
			}
			mustPassUntil(t, g, 3, model.StepPostcombatMain)
			if got := g.Life(1); got != 16 {
				t.Errorf("Life(1) = %d, want 16", got)
			}
		})
	}
}

// TestRule508_1_ADeclarationWhoseCostCantBePaidIsReversed checks 508.1, 508.1i-j, 734.1: with one Forest for Propaganda's {2} the declaration is refused,
// the Grizzly Bears and the Forest are untapped again, the pool is empty and attackers can still be declared.
func TestRule508_1_ADeclarationWhoseCostCantBePaidIsReversed(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Propaganda"), engine.Permanent{Card: "Forest"}))
	mustReachDeclareAttackers(t, g)

	err := g.DeclareAttackers(0, []model.Attack{{Attacker: 1, Defender: 1}})

	if !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Fatalf("DeclareAttackers(0, Grizzly Bears on player 1) error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	if got := tappedPermanents(g, 1, 3); got != 0 {
		t.Errorf("tapped permanents after the refused declaration = %d, want none", got)
	}
	if got := g.ManaInPool(0, model.ColorGreen); got != 0 {
		t.Errorf("ManaInPool(0, green) = %d, want 0", got)
	}
	mustDeclareAttackers(t, g)
}

// TestRule734_ADeclarationWhoseManaIsDeclinedIsReversed checks 508.1i, 734.1: the player stops activating mana abilities once one of their two Forests is tapped,
// which gives its mana back.
func TestRule734_ADeclarationWhoseManaIsDeclinedIsReversed(t *testing.T) {
	t.Parallel()

	activations := 0
	cfg := engine.Config{Chooser: picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionActivateMana {
			return nil
		}
		activations++
		if activations > 1 {
			return []int{}
		}
		return []int{0}
	}}}
	battlefield := append([]engine.Permanent{{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Propaganda")}, forests(2)...)
	g := mustStartAt(t, cfg, startAt(model.StepPrecombatMain, battlefield...))
	mustReachDeclareAttackers(t, g)

	err := g.DeclareAttackers(0, []model.Attack{{Attacker: 1, Defender: 1}})

	if !errors.Is(err, engine.ErrNotEnoughMana) || activations != 2 {
		t.Fatalf("DeclareAttackers error = %v after %d choices of a mana ability, want %v after 2", err, activations, engine.ErrNotEnoughMana)
	}
	if got := tappedPermanents(g, 1, 3, 4); got != 0 {
		t.Errorf("tapped permanents after the refused declaration = %d, want none", got)
	}
	if got := g.ManaInPool(0, model.ColorGreen); got != 0 {
		t.Errorf("ManaInPool(0, green) = %d, want 0", got)
	}
	if errors.Is(err, engine.ErrNotReversed) {
		t.Errorf("DeclareAttackers error = %v, want every mana ability reversed", err)
	}
}

// TestRule508_1h_EachTaxIsPaid checks 508.1h: Propaganda and Ghostly Prison each ask {2} for the one Grizzly Bears, so three Forests don't pay for it and four do.
func TestRule508_1h_EachTaxIsPaid(t *testing.T) {
	t.Parallel()

	for name, tt := range map[string]struct {
		forests int
		want    error
	}{
		"three_forests": {forests: 3, want: engine.ErrNotEnoughMana},
		"four_forests":  {forests: 4},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			battlefield := append([]engine.Permanent{{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Propaganda"), permanentOfPlayer(1, "Ghostly Prison")}, forests(tt.forests)...)
			g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, battlefield...))
			mustReachDeclareAttackers(t, g)

			if err := g.DeclareAttackers(0, []model.Attack{{Attacker: 1, Defender: 1}}); !errors.Is(err, tt.want) {
				t.Errorf("DeclareAttackers(0, Grizzly Bears on player 1) error = %v, want %v", err, tt.want)
			}
		})
	}
}

// TestRule508_1h_OnlyAttacksOnThePlayerAreAskedFor checks 508.1b, 508.1h: the Propaganda of player 1 asks nothing for attacking their planeswalker, nor player 2.
func TestRule508_1h_OnlyAttacksOnThePlayerAreAskedFor(t *testing.T) {
	t.Parallel()

	liliana := permanentOfPlayer(1, "Liliana, the Last Hope")
	liliana.Counters = model.Counters{}.With(model.CounterKindLoyalty, 3)
	g := mustStartAt(t, engine.Config{}, goadStart(3, engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Propaganda"), liliana))
	mustReachDeclareAttackers(t, g)

	mustDeclareAttackers(t, g, model.Attack{Attacker: 1, Defender: 1, Planeswalker: 4}, model.Attack{Attacker: 2, Defender: 2})
}

// TestRule508_1h_ACostIsItsControllersToAsk checks 109.5, 508.1h: once Act of Treason has given player 0 the Windborn Muse of player 1, attacking player 1 costs nothing.
func TestRule508_1h_ACostIsItsControllersToAsk(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Windborn Muse")))
	castActOfTreason(t, g, 0, 2)
	passAll(t, g)
	mustReachDeclareAttackers(t, g)

	mustDeclareAttackers(t, g, model.Attack{Attacker: 1, Defender: 1}, model.Attack{Attacker: 2, Defender: 1})
}

// TestRule508_1f_TheTappedAttackerPaysWithNoManaAbilityOfItsOwn checks 508.1f, 508.1i: Birds of Paradise attacking is tapped before the mana abilities are activated,
// so it and one Forest don't pay for it.
func TestRule508_1f_TheTappedAttackerPaysWithNoManaAbilityOfItsOwn(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Birds of Paradise"}, permanentOfPlayer(1, "Propaganda"), engine.Permanent{Card: "Forest"}))
	mustReachDeclareAttackers(t, g)

	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: 1, Defender: 1}}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("DeclareAttackers(0, Birds of Paradise on player 1) error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
}

// TestRule508_1d_ARequirementAsksForNoPayment checks 508.1d: Bloodrock Cyclops, which attacks each combat if able, may stay back rather than have Propaganda paid for, and may attack and be paid for.
func TestRule508_1d_ARequirementAsksForNoPayment(t *testing.T) {
	t.Parallel()

	for name, attacks := range map[string][]model.Attack{"stays_back": nil, "pays": {{Attacker: 1, Defender: 1}}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			battlefield := append([]engine.Permanent{{Card: "Bloodrock Cyclops"}, permanentOfPlayer(1, "Propaganda")}, forests(2)...)
			g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, battlefield...))
			mustReachDeclareAttackers(t, g)

			if g.MustAttack(1) {
				t.Error("MustAttack(Bloodrock Cyclops) = true, want false: it can't attack without a payment")
			}
			if got, want := g.AttackOptions(0), []model.Attack{{Attacker: 1, Defender: 1}}; !slices.Equal(got, want) {
				t.Errorf("AttackOptions(0) = %+v, want %+v", got, want)
			}
			mustDeclareAttackers(t, g, attacks...)
		})
	}
}

// TestRule508_1d_APaidAttackObeysWhatAFreeOneDoes checks 508.1d, 701.15b: goaded by player 2, a Grizzly Bears has to attack player 2 rather than stay back, which costs nothing,
// and may attack the Propaganda of player 1 instead, paid for, which obeys one requirement more.
func TestRule508_1d_APaidAttackObeysWhatAFreeOneDoes(t *testing.T) {
	t.Parallel()

	bears := model.ObjectID(1)
	free, paid := model.Attack{Attacker: bears, Defender: 2}, model.Attack{Attacker: bears, Defender: 1}
	start := func(t *testing.T) *engine.Game {
		t.Helper()
		s := goadStart(3, append([]engine.Permanent{{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Propaganda")}, forests(2)...)...)
		s.Active = 2
		g := mustStartAt(t, engine.Config{}, s)
		mustGoad(t, g)
		mustReachTheNextDeclareAttackers(t, g, 4)
		return g
	}

	g := start(t)
	if !g.MustAttack(bears) {
		t.Error("MustAttack(goaded Grizzly Bears) = false, want true")
	}
	if got, want := g.AttackOptions(0), []model.Attack{paid, free}; !slices.Equal(got, want) {
		t.Errorf("AttackOptions(0) = %+v, want %+v", got, want)
	}
	if err := g.DeclareAttackers(0, nil); !errors.Is(err, engine.ErrUnobeyedRequirement) {
		t.Errorf("DeclareAttackers(0, nil) error = %v, want %v", err, engine.ErrUnobeyedRequirement)
	}
	mustDeclareAttackers(t, g, free)
	mustDeclareAttackers(t, start(t), paid)
}

// TestRule508_1i_TheDeclarationWaitsForTheManaAbilities checks 508.1i-k: with a chooser that defers every choice, the game waits on player 0 for each mana ability they activate to pay,
// and the Grizzly Bears is attacking once the two Forests have paid.
func TestRule508_1i_TheDeclarationWaitsForTheManaAbilities(t *testing.T) {
	t.Parallel()

	battlefield := append([]engine.Permanent{{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Propaganda")}, forests(2)...)
	g := mustStartAt(t, engine.Config{Chooser: engine.Deferring{}}, startAt(model.StepPrecombatMain, battlefield...))
	mustReachDeclareAttackers(t, g)

	mustDeclareAttackers(t, g, model.Attack{Attacker: 1, Defender: 1})

	activations := 0
	for c, ok := engine.Waiting(g); ok; c, ok = engine.Waiting(g) {
		if c.Player != 0 || c.Purpose.Action != model.ActionActivateMana || activations == 2 {
			t.Fatalf("Waiting() = %+v, want player 0's choice of a mana ability", c)
		}
		activations++
		mustChoose(t, g, 0)
	}
	if got := tappedPermanents(g, 1, 3, 4); activations != 2 || got != 3 {
		t.Errorf("after %d choices of a mana ability, tapped permanents = %d, want the Bears and both Forests after 2", activations, got)
	}
	mustPassUntil(t, g, 3, model.StepPostcombatMain)
	if got := g.Life(1); got != 18 {
		t.Errorf("Life(1) = %d, want 18", got)
	}
}

// TestRule508_1h_TheCostIsToldBeforeTheDeclaration checks 508.1h: two Grizzly Bears attacking the Propaganda of player 1 cost {4}, and neither a creature of player 1's, which the active player can't declare, nor a Forest, which Propaganda doesn't cover, costs anything.
func TestRule508_1h_TheCostIsToldBeforeTheDeclaration(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Propaganda"), permanentOfPlayer(1, "Grizzly Bears"), engine.Permanent{Card: "Forest"}))
	mustReachDeclareAttackers(t, g)

	got := g.AttackCost([]model.Attack{{Attacker: 1, Defender: 1}, {Attacker: 2, Defender: 1}, {Attacker: 4, Defender: 1}, {Attacker: 5, Defender: 1}})
	if want := (model.ManaCost{Generic: 4}); got != want {
		t.Errorf("AttackCost() = %v, want %v", got, want)
	}
}

// basalThrull is Basal Thrull, a creature that sacrifices itself for mana, which no attack or block it is chosen for survives.
func basalThrull() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Basal Thrull", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 2}}, Types: model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf("Thrull"), Power: 1, Toughness: 2,
		Abilities: []model.Ability{model.ManaAbility{Cost: model.Cost{Tap: true, SacrificeSelf: true}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorBlack: 2}}},
	})
}

// TestRule508_1k_ACreatureSacrificedToPayDoesNotAttack checks 508.1i, 508.1k: Basal Thrull, untapped as Always Watching gives it vigilance, sacrifices itself for the mana Propaganda asks,
// so it becomes no attacking creature and Hellrider doesn't trigger, while the declaration stands, with no creature attacking, so that no blockers are declared (508.8).
func TestRule508_1k_ACreatureSacrificedToPayDoesNotAttack(t *testing.T) {
	t.Parallel()

	thrull := basalThrull()
	yours := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}
	nontoken := yours
	nontoken.Nontoken = true
	watching := model.Permanent(model.CopiableValues{
		Name: "Always Watching", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 2}, Generic: 1}, Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: nontoken}, Mods: []model.Mod{
			model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}, model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordVigilance)},
		}}}},
	})
	hellrider := model.Permanent(model.CopiableValues{
		Name: "Hellrider", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 2}, Generic: 2}, Types: model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf("Devil"), Power: 3, Toughness: 3, Keywords: model.NewKeywordSet(model.KeywordHaste),
		Abilities: []model.Ability{model.WheneverThat(model.Attacks(model.A(yours)), model.DoThat(func(ctx model.Ctx, attacks model.List[model.AttackerDeclared]) {
			attack, _ := attacks.First()
			ctx.Damage(ctx.Source(), 1, attack.Attacked)
		}))},
	})
	cfg := engine.Config{Catalog: mustCatalog(t, thrull, watching, hellrider)}
	g := mustStartAt(t, cfg, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Basal Thrull"}, engine.Permanent{Card: "Always Watching"}, engine.Permanent{Card: "Hellrider"}, permanentOfPlayer(1, "Propaganda")))
	mustReachDeclareAttackers(t, g)

	mustDeclareAttackers(t, g, model.Attack{Attacker: 1, Defender: 1})

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Basal Thrull"}) {
		t.Errorf("Graveyard(0) = %v, want Basal Thrull", got)
	}
	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %v, want no ability of Hellrider", got)
	}
	for g.Step() == model.StepDeclareAttackers {
		mustPass(t, g, g.WaitsOn().Player)
	}
	if got := g.Step(); got != model.StepEndOfCombat {
		t.Errorf("Step() after the declare attackers step = %v, want %v", got, model.StepEndOfCombat)
	}
}

// TestRule508_1i_AManaAbilityThatCantBeUndoneHelpsPay checks 508.1i, 605.3a: Ancient Tomb, which deals damage,
// is one of the mana abilities offered to pay for Propaganda.
func TestRule508_1i_AManaAbilityThatCantBeUndoneHelpsPay(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Propaganda"), engine.Permanent{Card: "Ancient Tomb"}))
	mustReachDeclareAttackers(t, g)

	mustDeclareAttackers(t, g, model.Attack{Attacker: 1, Defender: 1})

	if got := g.Life(0); got != 18 {
		t.Errorf("Life(0) = %d, want 18", got)
	}
}

// TestRule508_1_AManaAbilityThatCantBeUndoneStaysThoughTheDeclarationIsReversed checks 118.3c, 508.1, 734.1: once Ancient Tomb has dealt its damage, player 0 may still stop paying
// for Propaganda and Ghostly Prison. The declaration is reversed, the second Ancient Tomb untouched, but the first stays tapped and its mana in the pool,
// which pays for a later declaration with the second.
func TestRule508_1_AManaAbilityThatCantBeUndoneStaysThoughTheDeclarationIsReversed(t *testing.T) {
	t.Parallel()

	for name, waits := range map[string]bool{"chosen_at_once": false, "made_later": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// What player 0 chooses at each choice of a mana ability: the first offered, then none, then the first offered again.
			picks := [][]int{{0}, {}, {0}}
			asked := 0
			var cfg engine.Config
			if waits {
				cfg.Chooser = engine.Deferring{}
			} else {
				cfg.Chooser = picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
					if c.Purpose.Action != model.ActionActivateMana {
						return nil
					}
					asked++
					return picks[asked-1]
				}}
			}
			declare := func(t *testing.T, g *engine.Game) error {
				t.Helper()
				err := g.DeclareAttackers(0, []model.Attack{{Attacker: 1, Defender: 1}})
				for _, ok := engine.Waiting(g); ok && err == nil; _, ok = engine.Waiting(g) {
					err = g.Choose(g.WaitsOn().Player, picks[asked])
					asked++
				}
				return err
			}
			battlefield := []engine.Permanent{{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Propaganda"), permanentOfPlayer(1, "Ghostly Prison"), {Card: "Ancient Tomb"}, {Card: "Ancient Tomb"}}
			g := mustStartAt(t, cfg, startAt(model.StepPrecombatMain, battlefield...))
			mustReachDeclareAttackers(t, g)

			err := declare(t, g)

			if !errors.Is(err, engine.ErrNotEnoughMana) || !errors.Is(err, engine.ErrNotReversed) {
				t.Fatalf("DeclareAttackers error = %v, want %v and %v", err, engine.ErrNotEnoughMana, engine.ErrNotReversed)
			}
			if bears, second := tappedPermanents(g, 1), tappedPermanents(g, 5); bears != 0 || second != 0 || asked != 2 {
				t.Errorf("after %d choices of a mana ability, tapped Grizzly Bears = %d and second Ancient Tombs = %d, want neither after 2", asked, bears, second)
			}
			if tapped, life, mana := tappedPermanents(g, 4), g.Life(0), g.ManaInPool(0, model.ColorColorless); tapped != 1 || life != 18 || mana != 2 {
				t.Errorf("tapped first Ancient Tombs = %d, Life(0) = %d, colorless mana = %d, want 1, 18 and 2", tapped, life, mana)
			}

			if err := declare(t, g); err != nil {
				t.Fatalf("DeclareAttackers again returned unexpected error: %v", err)
			}
			if tapped, life := tappedPermanents(g, 1, 4, 5), g.Life(0); tapped != 3 || life != 16 {
				t.Errorf("tapped permanents = %d, Life(0) = %d, want the Bears and both Ancient Tombs, and 16", tapped, life)
			}
		})
	}
}

// TestRule508_1h_ACostCanCoverPlaneswalkersToo checks 508.1b, 508.1h: Archangel of Tithes of player 1 asks {1} for the Grizzly Bears that attacks them and for the one that attacks their planeswalker.
func TestRule508_1h_ACostCanCoverPlaneswalkersToo(t *testing.T) {
	t.Parallel()

	liliana := permanentOfPlayer(1, "Liliana, the Last Hope")
	liliana.Counters = model.Counters{}.With(model.CounterKindLoyalty, 3)
	battlefield := append([]engine.Permanent{{Card: "Grizzly Bears"}, {Card: "Grizzly Bears"}, permanentOfPlayer(1, "Archangel of Tithes"), liliana}, forests(3)...)
	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, battlefield...))
	mustReachDeclareAttackers(t, g)

	mustDeclareAttackers(t, g, model.Attack{Attacker: 1, Defender: 1}, model.Attack{Attacker: 2, Defender: 1, Planeswalker: 4})

	if got := tappedPermanents(g, 5, 6, 7); got != 2 {
		t.Errorf("tapped Forests = %d, want 2", got)
	}
}

// TestRule611_3a_ACostLastsAsLongAsItsConditionHolds checks 508.1h, 611.3a: a tapped Archangel of Tithes asks nothing for attacking its controller.
func TestRule611_3a_ACostLastsAsLongAsItsConditionHolds(t *testing.T) {
	t.Parallel()

	archangel := permanentOfPlayer(1, "Archangel of Tithes")
	archangel.Tapped = true
	g := mustStartAt(t, engine.Config{}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Grizzly Bears"}, archangel))
	mustReachDeclareAttackers(t, g)

	mustDeclareAttackers(t, g, model.Attack{Attacker: 1, Defender: 1})
}

// TestRule508_1h_ACostIsReadOnceTheAttackersAreTapped checks 508.1f, 508.1h, 611.3a: a cost asked only while a creature of an opponent's is tapped, or only while none is, is read
// once the attackers are tapped, so that the attack itself begins it or ends it.
func TestRule508_1h_ACostIsReadOnceTheAttackersAreTapped(t *testing.T) {
	t.Parallel()

	creatures := model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}
	tappedOfAnOpponent := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.AnOpponent(), Where: func(_ model.View, o model.Object) bool { return o.Tapped }}
	for name, whileTapped := range map[string]bool{"the cost begins": true, "the cost ends": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			toll := model.Permanent(model.CopiableValues{Name: "Test Toll", Types: model.NewTypeSet(model.CardTypeEnchantment), Abilities: []model.Ability{model.Static{
				Condition: func(v model.View) bool { return (len(v.Permanents(tappedOfAnOpponent)) > 0) == whileTapped },
				Effect:    model.Continuous{Rules: []model.ScopedRulesMod{{Scope: creatures, Mod: model.CantAttackYouUnlessPaid{Mana: model.ManaCost{Generic: 1}}}}},
			}}})
			g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, toll)}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Test Toll")))
			mustReachDeclareAttackers(t, g)

			err := g.DeclareAttackers(0, []model.Attack{{Attacker: 1, Defender: 1}})

			if got := errors.Is(err, engine.ErrNotEnoughMana); got != whileTapped {
				t.Errorf("DeclareAttackers() = %v, want refused for its cost %t", err, whileTapped)
			}
		})
	}
}
