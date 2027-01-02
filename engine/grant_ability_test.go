package engine_test

// Abilities granted by a static ability (613.1f): the object that has one is its source (113.7), and an effect that removes abilities with a later timestamp
// removes it (613.7).

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// mustEnchantWithFireWhip puts Grizzly Bears and Fire Whip onto the battlefield under player 0's control, Fire Whip attached to the Bears, and returns both.
func mustEnchantWithFireWhip(t *testing.T, g *engine.Game) (bears, whip model.ObjectID) {
	t.Helper()

	bears = engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	whip = engine.PutOntoBattlefield(g, 0, "Fire Whip")
	if !engine.Attach(g, whip, bears) {
		t.Fatalf("Attach(Fire Whip, Grizzly Bears) = false, want it attached")
	}
	return bears, whip
}

// activations returns the indexes of the abilities of the permanent that its controller may activate, as [engine.Game.Actions] lists them.
func activations(g *engine.Game, id model.ObjectID) []int {
	p, _ := g.Controller(id)
	var abilities []int
	for _, a := range g.Actions(p) {
		if a.Kind == engine.ActionKindActivate && a.Object == id {
			abilities = append(abilities, engine.AbilityIndex(g, id, a.Ability))
		}
	}
	return abilities
}

// TestRule613_1f_FireWhipGivesItsCreatureATapAbility checks 613.1f, 113.7, 602.2: Fire Whip gives the creature it enchants
// "{T}: This creature deals 1 damage to any target", which the creature's controller activates: the creature taps, and is the ability's source.
func TestRule613_1f_FireWhipGivesItsCreatureATapAbility(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears, whip := mustEnchantWithFireWhip(t, g)
	if got, want := activations(g, bears), []int{0}; !slices.Equal(got, want) {
		t.Fatalf("abilities of Grizzly Bears to activate = %v, want %v", got, want)
	}
	if err := g.ActivateAbility(0, bears, 0, engine.CastChoices{Targets: oneEach(model.TargetPlayer(1))}); err != nil {
		t.Fatalf("ActivateAbility(0, Grizzly Bears, 0) returned unexpected error: %v", err)
	}
	stack := g.Stack()
	if got := g.Source(stack[len(stack)-1]); got != bears {
		t.Errorf("Source of the ability = %d, want Grizzly Bears (%d): \"this creature\"", got, bears)
	}
	if tapped, _ := g.IsTapped(bears); !tapped {
		t.Error("IsTapped(Grizzly Bears) = false, want its {T} paid")
	}
	if tapped, _ := g.IsTapped(whip); tapped {
		t.Error("IsTapped(Fire Whip) = true, want it untapped")
	}
	passAll(t, g)
	if got := g.Life(1); got != 39 {
		t.Errorf("Life(1) = %d, want 39", got)
	}
}

// TestRule613_7_DressDownRemovesTheAbilityFireWhipGives checks 613.7, 613.1f: Dress Down, with a later timestamp than Fire Whip, has the enchanted creature
// lose the ability Fire Whip gives it, while Fire Whip, which isn't a creature, keeps its own.
func TestRule613_7_DressDownRemovesTheAbilityFireWhipGives(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears, whip := mustEnchantWithFireWhip(t, g)
	engine.PutOntoBattlefield(g, 1, "Dress Down")
	if got := activations(g, bears); len(got) != 0 {
		t.Errorf("abilities of Grizzly Bears to activate = %v, want none", got)
	}
	if err := g.ActivateAbility(0, bears, 0, engine.CastChoices{Targets: oneEach(model.TargetPlayer(1))}); !errors.Is(err, engine.ErrNoActivatedAbility) {
		t.Errorf("ActivateAbility(0, Grizzly Bears, 0) error = %v, want %v", err, engine.ErrNoActivatedAbility)
	}
	if got, want := activations(g, whip), []int{1}; !slices.Equal(got, want) {
		t.Errorf("abilities of Fire Whip to activate = %v, want %v: its own sacrifice ability", got, want)
	}
}

// TestRule607_5_TwoChromaticLanternsGiveALandTwoManaAbilitiesOfTheirOwn checks 113.2c, 607.5: each Chromatic Lantern grants "{T}: Add one mana of any color" to a Forest,
// which has its own mana ability too, so the Forest has three mana abilities, each a distinct instance.
func TestRule607_5_TwoChromaticLanternsGiveALandTwoManaAbilitiesOfTheirOwn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Chromatic Lantern")
	engine.PutOntoBattlefield(g, 0, "Chromatic Lantern")
	forest := engine.PutOntoBattlefield(g, 0, "Forest")

	if total, distinct := engine.ManaAbilityKeys(g, forest); total != 3 || distinct != 3 {
		t.Errorf("the Forest has %d mana abilities of %d distinct instances, want 3 of 3", total, distinct)
	}
}

// TestRule113_2c_EachStaticAbilityAnEffectGrantsApplies checks 113.2c, 604.2, 613.1f: one effect grants Grizzly Bears "This creature gets +1/+0" and "This creature gets +0/+1",
// each an ability of its own, so both apply: they are 3/3. No printed card has one effect grant two static abilities that modify characteristics, so the enchantment is of the test's own.
func TestRule113_2c_EachStaticAbilityAnEffectGrantsApplies(t *testing.T) {
	t.Parallel()

	gets := func(pt model.PT) model.Mod {
		return model.GrantAbility{Ability: model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{This: true}}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(pt)}}}}}
	}
	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCardOntoBattlefield(g, 0, model.Permanent(model.CopiableValues{
		Name: "Test Standard", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}},
			Mods:    []model.Mod{gets(model.PT{Power: 1}), gets(model.PT{Toughness: 1})},
		}}},
	}))

	wantPT(t, g, bears, 3, 3)
}

// mustAttach attaches the Aura or Equipment to the permanent, as a spell or ability would, which gives it a new timestamp (613.7e).
func mustAttach(t *testing.T, g *engine.Game, id, to model.ObjectID) {
	t.Helper()

	if !engine.Attach(g, id, to) {
		t.Fatalf("Attach(%s, %s) = false, want it attached", g.Name(id), g.Name(to))
	}
}

// TestRule613_7a_RuneOfFlightGivesTheHammerAnAbilityWithItsOwnTimestamp checks 613.7a, 613.1f, 113.10b, the example of 613.7a: Rune of Flight, attached to Colossus Hammer,
// grants it "Equipped creature has flying", whose effect has Rune of Flight's timestamp, the later. Archangel Avacyn, equipped with the Hammer, then Gravity Sphere,
// "All creatures lose flying", then the Rune: in layer 6 she loses her flying to the Hammer and to the Sphere, then gains it from the granted ability, and she is 14/14.
func TestRule613_7a_RuneOfFlightGivesTheHammerAnAbilityWithItsOwnTimestamp(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	avacyn := engine.PutOntoBattlefield(g, 0, "Archangel Avacyn")
	hammer := engine.PutOntoBattlefield(g, 0, "Colossus Hammer")
	mustAttach(t, g, hammer, avacyn)
	engine.PutOntoBattlefield(g, 1, "Gravity Sphere")
	wantKeyword(t, g, avacyn, model.KeywordFlying, false, "Archangel Avacyn with the Hammer, under Gravity Sphere")
	aura := engine.PutOntoBattlefield(g, 0, "Rune of Flight")
	mustAttach(t, g, aura, hammer)

	wantKeyword(t, g, avacyn, model.KeywordFlying, true, "Archangel Avacyn with the Hammer enchanted by Rune of Flight, under Gravity Sphere")
	wantPT(t, g, avacyn, 14, 14)
}

// TestRule613_7a_AnAbilityGrantedInLayer6AppliesInItsPlaceAmongTheOthers checks 613.7, 613.7a, 613.1f: the effect of the ability Rune of Flight grants Colossus Hammer
// is generated in layer 6, once the Rune's part has applied, and applies there before Gravity Sphere's, which is later: Archangel Avacyn doesn't fly.
func TestRule613_7a_AnAbilityGrantedInLayer6AppliesInItsPlaceAmongTheOthers(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	avacyn := engine.PutOntoBattlefield(g, 0, "Archangel Avacyn")
	hammer := engine.PutOntoBattlefield(g, 0, "Colossus Hammer")
	mustAttach(t, g, hammer, avacyn)
	aura := engine.PutOntoBattlefield(g, 0, "Rune of Flight")
	mustAttach(t, g, aura, hammer)
	wantKeyword(t, g, avacyn, model.KeywordFlying, true, "Archangel Avacyn with the Hammer enchanted by Rune of Flight")
	engine.PutOntoBattlefield(g, 1, "Gravity Sphere")

	wantKeyword(t, g, avacyn, model.KeywordFlying, false, "Archangel Avacyn once Gravity Sphere, the latest, is there")
}

// TestRule613_7a_TheHammerAttachedAgainKeepsItsOwnAbilityBeforeTheGrantedOne checks 613.7a, second sentence, 613.7e: Colossus Hammer, enchanted by Rune of Flight,
// is attached to Grizzly Bears and receives a new timestamp, later than the Rune's: both its abilities have it, in the same relative order, so the Bears lose flying,
// then gain it, and fly. Archangel Avacyn, unequipped, is 4/4 and loses her flying to Gravity Sphere, which is later than her.
func TestRule613_7a_TheHammerAttachedAgainKeepsItsOwnAbilityBeforeTheGrantedOne(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	avacyn := engine.PutOntoBattlefield(g, 0, "Archangel Avacyn")
	hammer := engine.PutOntoBattlefield(g, 0, "Colossus Hammer")
	mustAttach(t, g, hammer, avacyn)
	engine.PutOntoBattlefield(g, 1, "Gravity Sphere")
	aura := engine.PutOntoBattlefield(g, 0, "Rune of Flight")
	mustAttach(t, g, aura, hammer)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustAttach(t, g, hammer, bears)

	wantKeyword(t, g, bears, model.KeywordFlying, true, "Grizzly Bears with the Hammer, attached after the Rune")
	wantPT(t, g, bears, 12, 12)
	wantKeyword(t, g, avacyn, model.KeywordFlying, false, "Archangel Avacyn under Gravity Sphere")
	wantPT(t, g, avacyn, 4, 4)
}

// TestRule603_2_InfinityFormulaGivesItsCreatureAnAttackTrigger checks 603.2, 113.7, 604.2, 613.1f: Infinity Formula, cast with Grizzly Bears on player 0's battlefield,
// is attached to them as it enters, and gives them +1/+2 and "Whenever this creature attacks, you gain 2 life". The Bears attack: the ability triggers,
// its source is the Bears, and player 0 gains 2 life.
func TestRule603_2_InfinityFormulaGivesItsCreatureAnAttackTrigger(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := mustEquipBearsWithInfinityFormula(t, g)
	life := g.Life(0)

	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})

	stack := g.Stack()
	if len(stack) != 1 {
		t.Fatalf("len(Stack()) = %d, want 1: the ability the Bears have triggers", len(stack))
	}
	if got := g.Source(stack[0]); got != bears {
		t.Errorf("Source(Stack()[0]) = %d, want Grizzly Bears (%d): \"this creature\"", got, bears)
	}
	mustResolveStack(t, g)
	if got := g.Life(0); got != life+2 {
		t.Errorf("Life(0) = %d, want %d", got, life+2)
	}
}

// TestRule613_7_DressDownRemovesTheAttackTriggerInfinityFormulaGives checks 613.1f, 613.7: Grizzly Bears equipped with Infinity Formula, with an opponent's
// Dress Down on the battlefield after the Formula, lose the ability it gives them, and attack without it triggering.
func TestRule613_7_DressDownRemovesTheAttackTriggerInfinityFormulaGives(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := mustEquipBearsWithInfinityFormula(t, g)
	engine.PutOntoBattlefield(g, 1, "Dress Down")

	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})

	if stack := g.Stack(); len(stack) != 0 {
		t.Errorf("Stack() = %q, want nothing: Grizzly Bears have lost the ability", names(g, stack))
	}
}

// mustEquipBearsWithInfinityFormula puts Grizzly Bears onto player 0's battlefield and casts Infinity Formula, which is attached to them as it enters,
// and returns the Bears.
func mustEquipBearsWithInfinityFormula(t *testing.T, g *engine.Game) model.ObjectID {
	t.Helper()

	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustCastWithManaInPool(t, g, 0, "Infinity Formula", model.ColorWhite, model.ColorColorless, model.ColorColorless)
	mustResolveStack(t, g)
	formula := lastIn(g.Permanents(0))
	if got := g.AttachedTo(formula); got != bears {
		t.Fatalf("AttachedTo(Infinity Formula) = %d, want Grizzly Bears (%d): its enters trigger attaches it", got, bears)
	}
	wantPT(t, g, bears, 3, 4)
	return bears
}

// TestRule603_10a_ACreatureThatDiesWithSupernaturalStaminasAbilityReturns checks 603.10a, 613.1f, 113.7: Grizzly Bears, which gained "When this creature dies,
// return it to the battlefield tapped under its owner's control" from Supernatural Stamina, are sacrificed to cast Embrace Oblivion. The ability looks back at them
// as they last were on the battlefield, so it triggers, and the Bears return tapped.
func TestRule603_10a_ACreatureThatDiesWithSupernaturalStaminasAbilityReturns(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	theirs := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastWith(t, g, 0, "Supernatural Stamina", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorBlack)
	mustResolveStack(t, g)

	mustCastWith(t, g, 0, "Embrace Oblivion", engine.CastChoices{Targets: oneEach(model.TargetObject(theirs)), Paid: []model.ObjectID{bears}}, model.ColorBlack)
	mustResolveStack(t, g)

	returned, ok := hasCardNamed(g, g.Permanents(0), "Grizzly Bears")
	if !ok {
		t.Fatalf("Permanents(0) = %q, Graveyard(0) = %q, want Grizzly Bears returned", permanentNames(g, 0), names(g, g.Graveyard(0)))
	}
	if !isTapped(g, returned) {
		t.Error("IsTapped(Grizzly Bears) = false, want it returned tapped")
	}
}

// TestRule110_2a_SupernaturalStaminaReturnsTheCreatureUnderItsOwnersControl checks 110.2a: Grizzly Bears that player 1 owns and player 0 controls, having gained
// "return it to the battlefield tapped under its owner's control", are sacrificed, and return under player 1's control although the ability is player 0's.
func TestRule110_2a_SupernaturalStaminaReturnsTheCreatureUnderItsOwnersControl(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefieldOwnedBy(g, 1, 0, "Grizzly Bears")
	theirs := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustCastWith(t, g, 0, "Supernatural Stamina", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorBlack)
	mustResolveStack(t, g)

	mustCastWith(t, g, 0, "Embrace Oblivion", engine.CastChoices{Targets: oneEach(model.TargetObject(theirs)), Paid: []model.ObjectID{bears}}, model.ColorBlack)
	mustResolveStack(t, g)

	if _, ok := hasCardNamed(g, g.Permanents(1), "Grizzly Bears"); !ok {
		t.Errorf("Permanents(1) = %q, Permanents(0) = %q, want Grizzly Bears returned to player 1", permanentNames(g, 1), permanentNames(g, 0))
	}
}

// TestRule613_1f_EarthbindGainsAnAbilityThatTakesFlyingFromWhatItEnchants checks 613.1f, 604.2, 603.4, 613.7: Earthbind enters enchanting player 1's Archangel Avacyn, who flies,
// so its ability deals her 2 damage and Earthbind gains "Enchanted creature loses flying", a static ability whose effect applies at once.
// Rune of Flight, attached to her afterwards, is later: she flies again.
func TestRule613_1f_EarthbindGainsAnAbilityThatTakesFlyingFromWhatItEnchants(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	avacyn := engine.PutOntoBattlefield(g, 1, "Archangel Avacyn")
	mustCastWith(t, g, 0, "Earthbind", engine.CastChoices{Targets: oneEach(model.TargetObject(avacyn))}, model.ColorRed)

	mustResolveStack(t, g)

	if got := g.Damage(avacyn); got != 2 {
		t.Errorf("Damage(Archangel Avacyn) = %d, want 2", got)
	}
	wantKeyword(t, g, avacyn, model.KeywordFlying, false, "Archangel Avacyn enchanted by Earthbind")
	runeOfFlight := engine.PutOntoBattlefield(g, 1, "Rune of Flight")
	mustAttach(t, g, runeOfFlight, avacyn)
	wantKeyword(t, g, avacyn, model.KeywordFlying, true, "Archangel Avacyn enchanted by Earthbind, then by Rune of Flight")
}

// TestRule611_2a_EarthbindsGrantedAbilityLastsAsLongAsEarthbindIsOnTheBattlefield checks 611.2a, 613.1f: what Earthbind gains is gained for as long as it is on the battlefield, not until end of turn,
// so Archangel Avacyn it enchants still has no flying on a later turn.
func TestRule611_2a_EarthbindsGrantedAbilityLastsAsLongAsEarthbindIsOnTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	avacyn := engine.PutOntoBattlefield(g, 1, "Archangel Avacyn")
	mustCastWith(t, g, 0, "Earthbind", engine.CastChoices{Targets: oneEach(model.TargetObject(avacyn))}, model.ColorRed)
	mustResolveStack(t, g)

	mustPassUntil(t, g, 3, model.StepPrecombatMain)

	wantKeyword(t, g, avacyn, model.KeywordFlying, false, "Archangel Avacyn enchanted by Earthbind, two turns later")
}

// TestRule603_4_EarthbindDealsNoDamageToACreatureWithoutFlying checks 603.4: Earthbind's "if enchanted creature has flying" is checked as it enters and as its ability would resolve,
// so enchanting Grizzly Bears, which don't fly, deals no damage and the Bears survive.
func TestRule603_4_EarthbindDealsNoDamageToACreatureWithoutFlying(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastWith(t, g, 0, "Earthbind", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorRed)

	mustResolveStack(t, g)

	if got := g.Damage(bears); got != 0 {
		t.Errorf("Damage(Grizzly Bears) = %d, want 0", got)
	}
	if _, ok := hasCardNamed(g, g.Permanents(1), "Grizzly Bears"); !ok {
		t.Errorf("Permanents(1) = %q, want Grizzly Bears to survive", permanentNames(g, 1))
	}
}
