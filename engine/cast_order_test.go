package engine_test

// Casting a spell follows 601.2 in its order: the player may begin to cast it (601.3), announces its modes and X (601.2b), then its targets (601.2c);
// only then does the game check that it can legally be cast (601.2e) and determine its total cost (601.2f), which both see the modes and targets chosen.
// What Game.Actions offers is what the player may begin to cast (601.3): its cost is the total cost before any target is chosen.

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// kopala returns Kopala, Warden of Waves, but for its second ability, about activated abilities, which no test here needs:
//
//	Kopala, Warden of Waves {1}{U}, Legendary Creature — Merfolk Wizard 2/2
//	Spells your opponents cast that target a Merfolk you control cost {2} more to cast.
//	Abilities your opponents activate that target a Merfolk you control cost {2} more to activate.
func kopala() *model.OracleCard {
	merfolkYouControl := model.ObjectFilter{Subtypes: model.ListOf("Merfolk"), Controller: model.You()}
	return model.Permanent(model.CopiableValues{
		Name: "Kopala, Warden of Waves", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 1},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Merfolk", "Wizard"), Power: 2, Toughness: 2,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.SpellCostEffect{
				Spells: func(v model.View, c model.AnnouncedCasting) bool {
					return model.AnOpponent().Matches(v, c.Player) && targetsAny(v, c.Casting, merfolkYouControl)
				},
				Generic: 2,
			}}}}},
		},
	})
}

// elderwoodScion returns a creature with Elderwood Scion's cost abilities. Its Oracle text, from memory: the test needs only their shape.
//
//	Elderwood Scion {3}{G}{W}, Creature — Elemental 4/4
//	Trample, lifelink
//	Spells you cast that target Elderwood Scion cost {2} less to cast.
//	Spells your opponents cast that target Elderwood Scion cost {2} more to cast.
func elderwoodScion() *model.OracleCard {
	this := model.ObjectFilter{This: true}
	return model.Permanent(model.CopiableValues{
		Name: "Elderwood Scion", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1, model.ColorWhite: 1}, Generic: 3},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Elemental"), Power: 4, Toughness: 4,
		Keywords: model.NewKeywordSet(model.KeywordTrample, model.KeywordLifelink),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.SpellCostEffect{Spells: func(v model.View, c model.AnnouncedCasting) bool {
				return c.Player == v.You() && targetsAny(v, c.Casting, this)
			}, Generic: -2}}}}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.SpellCostEffect{Spells: func(v model.View, c model.AnnouncedCasting) bool {
				return model.AnOpponent().Matches(v, c.Player) && targetsAny(v, c.Casting, this)
			}, Generic: 2}}}}},
		},
	})
}

// shieldOfTheFlock is a test card: no card of the catalog prohibits casting spells for what they target.
//
//	Shield of the Flock, Enchantment
//	Your opponents can't cast spells that target a creature you control.
const shieldOfTheFlockText = "Your opponents can't cast spells that target a creature you control."

func shieldOfTheFlock() *model.OracleCard {
	creatureYouControl := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}
	return model.Permanent(model.CopiableValues{
		Name: "Shield of the Flock", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells: func(v model.View, c model.Casting) bool {
					return model.AnOpponent().Matches(v, c.Player) && targetsAny(v, c, creatureYouControl)
				},
				Text: shieldOfTheFlockText,
			}}}}},
		},
	})
}

// targetsAny reports whether the spell being cast targets an object the filter matches, as the rule's source sees it (115.9b).
func targetsAny(v model.View, c model.Casting, f model.ObjectFilter) bool {
	for _, t := range c.Targets {
		if t.Object != 0 && f.Matches(v, v.Object(t.Object)) {
			return true
		}
	}
	return false
}

// wantPool checks that player 0 has n mana of the color in their pool.
func wantPool(t *testing.T, g *engine.Game, c model.Color, n int) {
	t.Helper()
	if got := g.ManaInPool(0, c); got != n {
		t.Errorf("ManaInPool(0, %v) = %d, want %d", c, got, n)
	}
}

// wantStage checks that err is a refusal at that stage of casting, for that reason.
func wantStage(t *testing.T, err error, stage spellcast.Stage, reason error) {
	t.Helper()
	ce, ok := errors.AsType[*spellcast.Error](err)
	if !ok || ce.Stage != stage || !errors.Is(err, reason) {
		t.Errorf("CastSpell() = %v, want a refusal at stage %v: %v", err, stage, reason)
	}
}

// TestRule601_2f_CostIncreaseForTheTargetChosen checks 601.2c, 601.2f: Kopala's {2} more applies to the spells of its opponents that target
// a Merfolk its controller controls, which the total cost, determined after the targets, sees; Actions, before any target, offers the cost without it (601.3).
func TestRule601_2f_CostIncreaseForTheTargetChosen(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, kopala())
	merfolk := engine.PutOntoBattlefield(g, 1, "Kopala, Warden of Waves")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	swords := engine.PutInHand(g, 0, "Swords to Plowshares", "Swords to Plowshares")

	// No target is chosen yet: {W}.
	wantOffers(t, g, "Swords to Plowshares",
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, W)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, W)},
	)

	// Kopala targeted: {W} + {2} = {2}{W}, three mana; {W}{W} is one short.
	engine.AddMana(g, 0, W)
	engine.AddMana(g, 0, W)
	err := g.CastSpell(0, swords[0], engine.CastChoices{Targets: oneEach(model.TargetObject(merfolk))})
	wantStage(t, err, spellcast.StagePayment, engine.ErrNotEnoughMana)
	engine.AddMana(g, 0, W)
	mustCastID(t, g, 0, swords[0], engine.CastChoices{Targets: oneEach(model.TargetObject(merfolk))})
	wantPool(t, g, W, 0)

	// Grizzly Bears, not a Merfolk, targeted: {W}.
	mustCastID(t, g, 0, swords[1], engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, W)
	wantPool(t, g, W, 0)
}

// TestRule601_2f_CostReductionForTheTargetChosen checks 601.2c, 601.2f, 118.7a: Elderwood Scion's reduction for the spells of its controller
// that target it makes Heartless Act payable with {B} alone, {1}{B} - {2} being {B}; its increase makes an opponent's {3}{B}.
func TestRule601_2f_CostReductionForTheTargetChosen(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, elderwoodScion())
	mine := engine.PutOntoBattlefield(g, 0, "Elderwood Scion")
	theirs := engine.PutOntoBattlefield(g, 1, "Elderwood Scion")
	acts := engine.PutInHand(g, 0, "Heartless Act", "Heartless Act")

	// Mine targeted: {1}{B} - {2} = {B}, the generic part floored at {0} (601.2f).
	mustCastID(t, g, 0, acts[0], engine.CastChoices{Modes: []int{0}, Targets: oneEach(model.TargetObject(mine))}, B)
	wantPool(t, g, B, 0)

	// Theirs targeted: {1}{B} + {2} = {3}{B}, four mana; {B}{B}{B} is one short.
	for range 3 {
		engine.AddMana(g, 0, B)
	}
	choices := engine.CastChoices{Modes: []int{1}, Targets: oneEach(model.TargetObject(theirs))}
	err := g.CastSpell(0, acts[1], choices)
	wantStage(t, err, spellcast.StagePayment, engine.ErrNotEnoughMana)
	mustCastID(t, g, 0, acts[1], choices, B)
	wantPool(t, g, B, 0)
}

// TestRule700_2c_CostOfTheTargetsOfTheModesChosen checks 601.2b-c, 601.2f, 700.2c: Brokers Confluence targets a creature only if its second mode
// is chosen, so Kopala's {2} more applies only then.
func TestRule700_2c_CostOfTheTargetsOfTheModesChosen(t *testing.T) {
	t.Parallel()

	fiveMana := []model.Color{G, W, U, U, U}
	tests := []struct {
		name    string
		choices func(kopala model.ObjectID) engine.CastChoices
		cost    int // the mana value of the total cost
	}{
		{
			name:    "proliferate three times: {2}{G}{W}{U}",
			choices: func(model.ObjectID) engine.CastChoices { return engine.CastChoices{Modes: []int{0, 0, 0}} },
			cost:    5,
		},
		{
			name: "Kopala phases out: {2}{G}{W}{U} + {2}",
			choices: func(kopala model.ObjectID) engine.CastChoices {
				return engine.CastChoices{Modes: []int{0, 0, 1}, Targets: oneEach(model.TargetObject(kopala))}
			},
			cost: 7,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewTestGameInMainPhase(t, kopala())
			merfolk := engine.PutOntoBattlefield(g, 1, "Kopala, Warden of Waves")
			confluence := engine.PutInHand(g, 0, "Brokers Confluence")[0]
			for _, c := range fiveMana {
				engine.AddMana(g, 0, c)
			}
			for range tt.cost - len(fiveMana) - 1 {
				engine.AddMana(g, 0, U)
			}
			if tt.cost > len(fiveMana) {
				err := g.CastSpell(0, confluence, tt.choices(merfolk))
				wantStage(t, err, spellcast.StagePayment, engine.ErrNotEnoughMana)
				engine.AddMana(g, 0, U)
			}
			mustCastID(t, g, 0, confluence, tt.choices(merfolk))
			wantPool(t, g, U, 0)
		})
	}
}

// TestRule601_3a_ProhibitionOnTheTargetsChosen checks 601.3a, 601.2c, 601.2e: a prohibition on what spells target doesn't keep the player from
// beginning to cast a spell, as a choice of targets can get around it; the spell is illegal only once the targets it reads are chosen.
func TestRule601_3a_ProhibitionOnTheTargetsChosen(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, shieldOfTheFlock())
	engine.PutOntoBattlefield(g, 1, "Shield of the Flock")
	theirs := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mine := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	swords := engine.PutInHand(g, 0, "Swords to Plowshares")[0]

	wantOffers(t, g, "Swords to Plowshares", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, W)})
	engine.AddMana(g, 0, W)
	err := g.CastSpell(0, swords, engine.CastChoices{Targets: oneEach(model.TargetObject(theirs))})
	wantStage(t, err, spellcast.StageProhibition, spellcast.ErrProhibited)
	wantProhibitedBy(t, g, err, "Shield of the Flock", shieldOfTheFlockText)
	mustCastID(t, g, 0, swords, engine.CastChoices{Targets: oneEach(model.TargetObject(mine))})
	wantPool(t, g, W, 0)
}

// TestRule601_2c_TargetsBeforeTheLegalityCheckAndTheCost checks 601.3, 601.2c, 601.2e, 601.2h: a choice of targets that isn't legal is refused
// as such, whatever the mana in the pool or a prohibition that the value of X can get around (601.3a) say later; one the player can't begin
// to cast is refused before any target.
func TestRule601_2c_TargetsBeforeTheLegalityCheckAndTheCost(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Void Winnower")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	swords := engine.PutInHand(g, 0, "Swords to Plowshares")[0]
	stroke := engine.PutInHand(g, 0, "Stroke of Genius")[0]
	engine.PutInGraveyard(g, 0, "Swords to Plowshares")
	buried := lastIn(g.Graveyard(0))

	// No mana, and a player for "target creature": the target is refused (601.2c), not the payment (601.2h).
	err := g.CastSpell(0, swords, engine.CastChoices{Targets: oneEach(model.TargetPlayer(1))})
	if !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastSpell(Swords to Plowshares, player 1) without mana = %v, want %v", err, engine.ErrIllegalTarget)
	}
	// X = 1: mana value 3 + 1 = 4, which Void Winnower forbids at 601.2e; X = 0 gets around it, so the player may begin (601.3a),
	// and Grizzly Bears for "target player" is refused first (601.2c).
	for range 4 {
		engine.AddMana(g, 0, U)
	}
	err = g.CastSpell(0, stroke, engine.CastChoices{X: 1, Targets: oneEach(model.TargetObject(bears))})
	if !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastSpell(Stroke of Genius, X = 1, Grizzly Bears) = %v, want %v", err, engine.ErrIllegalTarget)
	}
	// No permission from the graveyard: the player can't begin to cast it (601.3), whatever its targets.
	err = g.CastSpell(0, buried, engine.CastChoices{Targets: oneEach(model.TargetPlayer(1))})
	wantStage(t, err, spellcast.StagePermission, engine.ErrNoPermission)
}

// sanctuaryWard is a test card: no card of the catalog prohibits casting spells for the player they target.
//
//	Sanctuary Ward, Enchantment
//	Your opponents can't cast spells that target you.
const sanctuaryWardText = "Your opponents can't cast spells that target you."

func sanctuaryWard() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Sanctuary Ward", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells: func(v model.View, c model.Casting) bool {
					return model.AnOpponent().Matches(v, c.Player) && slices.ContainsFunc(c.Targets, func(t model.Target) bool { return t.Object == 0 && t.Player == v.You() })
				},
				Text: sanctuaryWardText,
			}}}}},
		},
	})
}

// TestRule601_3a_ProhibitionOnThePlayerTargeted checks 601.3a, 601.2c, 601.2e: a prohibition on spells that target a player is read once the player
// is chosen as the target: Actions still offers the spell, which is refused for the one who has the ward and cast for the other.
func TestRule601_3a_ProhibitionOnThePlayerTargeted(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, sanctuaryWard())
	engine.PutOntoBattlefield(g, 1, "Sanctuary Ward")
	stroke := engine.PutInHand(g, 0, "Stroke of Genius", "Stroke of Genius")
	for range 6 {
		engine.AddMana(g, 0, U)
	}

	wantOffers(t, g, "Stroke of Genius",
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: withX(manaCost(2, U)), Payable: true},
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: withX(manaCost(2, U)), Payable: true},
	)
	err := g.CastSpell(0, stroke[0], engine.CastChoices{X: 1, Targets: oneEach(model.TargetPlayer(1))})
	wantStage(t, err, spellcast.StageProhibition, spellcast.ErrProhibited)
	wantProhibitedBy(t, g, err, "Sanctuary Ward", sanctuaryWardText)
	wantPool(t, g, U, 6)
	mustCastID(t, g, 0, stroke[1], engine.CastChoices{X: 1, Targets: oneEach(model.TargetPlayer(0))})
	wantPool(t, g, U, 2)
}

// TestRule601_3_ActionsCostIgnoresTheTargets checks 601.3, 601.2f: the cost Actions lists for a spell is its total cost before any target,
// whatever the targets that make it cost more or less once chosen.
func TestRule601_3_ActionsCostIgnoresTheTargets(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, elderwoodScion())
	engine.PutOntoBattlefield(g, 0, "Elderwood Scion")
	engine.PutInHand(g, 0, "Heartless Act")

	wantOffers(t, g, "Heartless Act", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(1, B)})
}

// TestRule601_2f_CastCostIsTheTotalCostForTheChoices checks 601.2b-c, 601.2f: before casting, a client asks the total cost of Swords to Plowshares
// for the target it would choose: Kopala's {2} more is in it for a Merfolk Kopala's controller controls, not for Grizzly Bears, while the action
// listed, priced before any target, costs {W}. Asking puts nothing on the stack and doesn't need the mana; an illegal target is refused as casting it would be.
func TestRule601_2f_CastCostIsTheTotalCostForTheChoices(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, kopala())
	merfolk := engine.PutOntoBattlefield(g, 1, "Kopala, Warden of Waves")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	swords := engine.PutInHand(g, 0, "Swords to Plowshares")[0]

	wantOffers(t, g, "Swords to Plowshares", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, W)})
	for _, tc := range []struct {
		name   string
		target model.ObjectID
		want   model.Cost
	}{
		{name: "Kopala", target: merfolk, want: manaCost(2, W)},
		{name: "Grizzly Bears", target: bears, want: manaCost(0, W)},
	} {
		total, err := g.CastCost(0, swords, engine.CastChoices{Targets: oneEach(model.TargetObject(tc.target))})
		if err != nil {
			t.Fatalf("CastCost(0, Swords to Plowshares at %s) returned unexpected error: %v", tc.name, err)
		}
		if got := total.Cost; !reflect.DeepEqual(got, tc.want) {
			t.Errorf("CastCost(0, Swords to Plowshares at %s) = %s, want %s", tc.name, formatCost(got), formatCost(tc.want))
		}
	}
	if _, err := g.CastCost(0, swords, engine.CastChoices{Targets: oneEach(model.TargetPlayer(1))}); !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastCost(0, Swords to Plowshares at player 1) error = %v, want %v", err, engine.ErrIllegalTarget)
	}
	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() after CastCost = %v, want empty", got)
	}
	if got := g.Hand(0); !slices.Contains(got, swords) {
		t.Errorf("Hand(0) after CastCost = %v, want it to hold Swords to Plowshares", got)
	}
}

// TestRule601_2h_CastCostSaysWhetherThePlayerCanPayTheTotalCost checks 601.2f, 601.2h (#222): with three lands, Diplomatic Relations is listed payable at {2}{G},
// the cost before any target; targeting Charix, the Raging Isle makes it {4}{G}, which CastCost says the lands don't pay, as CastSpell then refuses it,
// while targeting another creature of the opponent leaves it {2}{G}, which they pay.
func TestRule601_2h_CastCostSaysWhetherThePlayerCanPayTheTotalCost(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mine := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	charix := engine.PutOntoBattlefield(g, 1, "Charix, the Raging Isle")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	for _, land := range []string{"Forest", "Mountain", "Mountain"} {
		engine.PutOntoBattlefield(g, 0, land)
	}
	engine.PutInHand(g, 0, "Diplomatic Relations")
	relations := inHand(t, g, 0, "Diplomatic Relations")

	wantOffers(t, g, "Diplomatic Relations", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(2, G), Payable: true})
	for _, tc := range []struct {
		name string
		at   model.ObjectID
		want engine.TotalCost
	}{
		{name: "Charix", at: charix, want: engine.TotalCost{Cost: manaCost(4, G)}},
		{name: "Grizzly Bears", at: bears, want: engine.TotalCost{Cost: manaCost(2, G), Payable: true}},
	} {
		choices := engine.CastChoices{Targets: oneEach(model.TargetObject(mine), model.TargetObject(tc.at))}
		got, err := g.CastCost(0, relations, choices)
		if err != nil {
			t.Fatalf("CastCost(0, Diplomatic Relations at %s) returned unexpected error: %v", tc.name, err)
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("CastCost(0, Diplomatic Relations at %s) = %s payable %t, want %s payable %t", tc.name, formatCost(got.Cost), got.Payable, formatCost(tc.want.Cost), tc.want.Payable)
		}
	}
	err := g.CastSpell(0, relations, engine.CastChoices{Targets: oneEach(model.TargetObject(mine), model.TargetObject(charix))})
	wantStage(t, err, spellcast.StagePayment, engine.ErrNotEnoughMana)
	mustCastID(t, g, 0, relations, engine.CastChoices{Targets: oneEach(model.TargetObject(mine), model.TargetObject(bears))})
}

// TestRule601_2h_CastCostSaysWhetherThePlayerCanPayTheValueOfX checks 107.3a, 601.2f, 601.2h: with three Islands, Stroke of Genius, {X}{2}{U}, is payable at X = 0 and not at X = 1,
// as CastCost says of each value announced.
func TestRule601_2h_CastCostSaysWhetherThePlayerCanPayTheValueOfX(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	for range 3 {
		engine.PutOntoBattlefield(g, 0, "Island")
	}
	stroke := engine.PutInHand(g, 0, "Stroke of Genius")[0]

	for _, tc := range []struct {
		x    int
		want bool
	}{
		{x: 0, want: true},
		{x: 1, want: false},
	} {
		total, err := g.CastCost(0, stroke, engine.CastChoices{X: tc.x, Targets: oneEach(model.TargetPlayer(0))})
		if err != nil {
			t.Fatalf("CastCost(0, Stroke of Genius, X=%d) returned unexpected error: %v", tc.x, err)
		}
		if total.Payable != tc.want {
			t.Errorf("CastCost(0, Stroke of Genius, X=%d).Payable = %t with three Islands, want %t", tc.x, total.Payable, tc.want)
		}
	}
}

// TestRule107_3_CastCostRefusesXForATotalCostWithoutX checks 107.3, 601.2f: a value of X for a spell whose total cost has no X is refused
// by CastCost at the stage CastSpell refuses it, rather than priced.
func TestRule107_3_CastCostRefusesXForATotalCostWithoutX(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutInHand(g, 0, "Grizzly Bears")[0]

	total, err := g.CastCost(0, bears, engine.CastChoices{X: 2})
	if ce, ok := errors.AsType[*spellcast.Error](err); !ok || ce.Stage != spellcast.StageCost || !errors.Is(err, engine.ErrIllegalX) {
		t.Errorf("CastCost(0, Grizzly Bears, X=2) = %s, %v; want a refusal at stage %v: %v", formatCost(total.Cost), err, spellcast.StageCost, engine.ErrIllegalX)
	}
}
