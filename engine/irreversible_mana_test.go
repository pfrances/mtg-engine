package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

const porcelainLegionnaire = "Porcelain Legionnaire"

// activating returns a Chooser that, each time it is offered mana abilities to activate (601.2g), takes one of the source of the name next in the list,
// and none once the list is done; it makes every other choice as engine.DefaultChooser does.
func activating(names ...string) engine.Chooser {
	return picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionActivateMana {
			return nil
		}
		if len(names) == 0 {
			return []int{}
		}
		i := slices.IndexFunc(c.Options, func(o choices.Option) bool { return v.Name(o.Object) == names[0] })
		names = names[1:]
		if i < 0 {
			return []int{}
		}
		return []int{i}
	}}
}

// TestRule601_2g_ASpellPayableOnlyWithAManaAbilityThatDealsDamageIsPayable checks 601.2g, 605.3a, 118.3: Ancient Tomb's mana ability is one the player may activate
// as they pay, so Arcane Signet's {2} is payable with it alone, and casting it has the Tomb deal its damage.
func TestRule601_2g_ASpellPayableOnlyWithAManaAbilityThatDealsDamageIsPayable(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, nil, nil, []string{"Arcane Signet"}, []string{"Ancient Tomb"}, nil)
	signet := inHand(t, g, 0, "Arcane Signet")
	wantOffers(t, g, "Arcane Signet", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(2), Payable: true})

	if err := g.CastSpell(0, signet, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Arcane Signet) returned unexpected error: %v", err)
	}

	if got, want := g.Life(0), 18; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}

// TestRule601_2g_ATreasureIsSacrificedToPayForASpell checks 601.2g, 111.10a: a Treasure's mana ability is one the player may activate as they pay, so it pays the {1}
// of Grizzly Bears that a Forest, paying the {G}, leaves.
func TestRule601_2g_ATreasureIsSacrificedToPayForASpell(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t, model.TreasureToken()), nil, []string{"Grizzly Bears"}, []string{"Forest"}, nil)
	treasure := engine.PutTokenOntoBattlefield(g, 0, treasureName)

	if err := g.CastSpell(0, inHand(t, g, 0, "Grizzly Bears"), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Grizzly Bears) returned unexpected error: %v", err)
	}

	if controls(g, 0, treasure) {
		t.Errorf("Permanents(0) = %q, want the Treasure sacrificed", permanentNames(g, 0))
	}
}

// TestRule601_2g_TheAbilitiesThatCanBeTakenBackAreOfferedFirst checks 601.2g: Growth Spiral's {G}{U} is payable with Birds of Paradise, an Island and a Treasure.
// Birds of Paradise tapped for {U} would leave the {G} to the Treasure alone, so engine.DefaultChooser, which takes the first offered, is offered its {G} first and keeps the Treasure.
func TestRule601_2g_TheAbilitiesThatCanBeTakenBackAreOfferedFirst(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t, model.TreasureToken()), nil, []string{"Growth Spiral"}, []string{"Birds of Paradise", "Island"}, nil)
	treasure := engine.PutTokenOntoBattlefield(g, 0, treasureName)

	if err := g.CastSpell(0, inHand(t, g, 0, "Growth Spiral"), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Growth Spiral) returned unexpected error: %v", err)
	}

	if !controls(g, 0, treasure) {
		t.Errorf("Permanents(0) = %q, want the Treasure not sacrificed: Birds of Paradise and the Island pay", permanentNames(g, 0))
	}
}

// TestRule601_2g_APlayerMayActivateAManaAbilityThatDealsDamageThatTheyNeedNot checks 601.2g: two Forests pay the {1}{G} of Grizzly Bears,
// and the player may still pay with Ancient Tomb.
func TestRule601_2g_APlayerMayActivateAManaAbilityThatDealsDamageThatTheyNeedNot(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, nil, activating("Ancient Tomb", "Forest"), []string{"Grizzly Bears"}, []string{"Forest", "Forest", "Ancient Tomb"}, nil)

	if err := g.CastSpell(0, inHand(t, g, 0, "Grizzly Bears"), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Grizzly Bears) returned unexpected error: %v", err)
	}

	if tapped, _ := g.IsTapped(permanentNamed(g, 0, "Ancient Tomb")); !tapped {
		t.Error("IsTapped(Ancient Tomb) = false, want true: the player chose it")
	}
	if got, want := g.Life(0), 18; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}

// TestRule118_3c_APlayerWhoDeclinesAManaAbilityThatDealsDamageIsDealtNone checks 118.3c: activating a mana ability to pay a cost is never mandatory,
// so a player who activates none is dealt no damage and the cast is refused (601.2h).
func TestRule118_3c_APlayerWhoDeclinesAManaAbilityThatDealsDamageIsDealtNone(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, nil, activating(), []string{"Arcane Signet"}, []string{"Ancient Tomb"}, nil)

	err := g.CastSpell(0, inHand(t, g, 0, "Arcane Signet"), engine.CastChoices{})

	if !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell(0, Arcane Signet) activating nothing error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	if tapped, _ := g.IsTapped(permanentNamed(g, 0, "Ancient Tomb")); tapped {
		t.Error("IsTapped(Ancient Tomb) = true, want false")
	}
	if got, want := g.Life(0), 20; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}

// TestAManaAbilityThatDealtDamageStaysActivatedWhenTheCastIsRefused checks the engine's limit (#625): it reverses no mana ability once one is irreversible,
// so a player who activates Ancient Tomb for Grizzly Bears and stops short of the {G} has the cast reversed, and the Tomb stays tapped with its mana in the pool.
func TestAManaAbilityThatDealtDamageStaysActivatedWhenTheCastIsRefused(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, nil, activating("Ancient Tomb"), []string{"Grizzly Bears"}, []string{"Ancient Tomb", "Forest"}, nil)
	bears := inHand(t, g, 0, "Grizzly Bears")

	err := g.CastSpell(0, bears, engine.CastChoices{})

	if !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell(0, Grizzly Bears) stopping after Ancient Tomb error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	if tapped, _ := g.IsTapped(permanentNamed(g, 0, "Ancient Tomb")); !tapped {
		t.Error("IsTapped(Ancient Tomb) = false, want true: its damage can't be taken back")
	}
	if got, want := g.Life(0), 18; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
	if got := g.ManaInPool(0, model.ColorColorless); got != 2 {
		t.Errorf("ManaInPool(0, colorless) = %d, want 2", got)
	}
	if got := g.Hand(0); !slices.Contains(got, bears) {
		t.Errorf("Hand(0) = %q, want Grizzly Bears back in it", names(g, got))
	}
}

// karplusanForest is Karplusan Forest, "{T}: Add {C}. {T}: Add {R} or {G}. This land deals 1 damage to you.".
func karplusanForest() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Karplusan Forest", Types: model.NewTypeSet(model.CardTypeLand),
		Abilities: []model.Ability{
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorColorless: 1}},
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorRed: 1}, Damage: 1},
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorGreen: 1}, Damage: 1},
		},
	})
}

// TestRule601_2g_APainLandsColorlessManaIsOfferedBeforeATreasure checks 601.2g: the {2} of Arcane Signet is paid with an Island and Karplusan Forest's {C}, which deals no damage,
// so engine.DefaultChooser, which takes the first offered, keeps the Treasure, though it entered first.
func TestRule601_2g_APainLandsColorlessManaIsOfferedBeforeATreasure(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t, karplusanForest(), model.TreasureToken()), nil, []string{"Arcane Signet"}, nil, nil)
	treasure := engine.PutTokenOntoBattlefield(g, 0, treasureName)
	engine.PutOntoBattlefield(g, 0, "Karplusan Forest")
	engine.PutOntoBattlefield(g, 0, "Island")

	if err := g.CastSpell(0, inHand(t, g, 0, "Arcane Signet"), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Arcane Signet) returned unexpected error: %v", err)
	}

	if !controls(g, 0, treasure) {
		t.Errorf("Permanents(0) = %q, want the Treasure not sacrificed", permanentNames(g, 0))
	}
	if got, want := g.Life(0), 20; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}

// TestRule601_2g_OneTreasureIsSacrificedWhereOneIsEnough checks 601.2g: an Island pays the {1} of Grizzly Bears and one of two Treasures its {G},
// so engine.DefaultChooser, which takes the first offered, sacrifices one, though both entered before the Island and neither pays with it alone.
func TestRule601_2g_OneTreasureIsSacrificedWhereOneIsEnough(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t, model.TreasureToken()), nil, []string{"Grizzly Bears"}, nil, nil)
	engine.PutTokenOntoBattlefield(g, 0, treasureName)
	engine.PutTokenOntoBattlefield(g, 0, treasureName)
	island := engine.PutOntoBattlefield(g, 0, "Island")

	if err := g.CastSpell(0, inHand(t, g, 0, "Grizzly Bears"), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Grizzly Bears) returned unexpected error: %v", err)
	}

	if tapped, _ := g.IsTapped(island); !tapped || len(g.Permanents(0)) != 2 {
		t.Errorf("Permanents(0) = %q, want the Island tapped and one Treasure kept", permanentNames(g, 0))
	}
}

// TestRule602_5b_AConditionalManaAbilityIsOfferedBeforeTheSacrificeThatWouldStopIt checks 602.5b, 601.2g: Spire of Industry adds colored mana only while its controller
// controls an artifact, here a Treasure, so of the two the Treasure is offered last: engine.DefaultChooser taps the Spire while the Treasure is there.
func TestRule602_5b_AConditionalManaAbilityIsOfferedBeforeTheSacrificeThatWouldStopIt(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t, model.TreasureToken()), nil, []string{"Growth Spiral"}, nil, nil)
	engine.PutTokenOntoBattlefield(g, 0, treasureName)
	engine.PutOntoBattlefield(g, 0, "Spire of Industry")

	if err := g.CastSpell(0, inHand(t, g, 0, "Growth Spiral"), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Growth Spiral) returned unexpected error: %v", err)
	}
}

// TestRule119_4_TheDamageOfAManaAbilityLeavesLessLifeToPay checks 119.4, 601.2h: Porcelain Legionnaire's {W/P} takes 2 life after Ancient Tomb
// paid its {2} and dealt 2 damage, so the Legionnaire is payable at 4 life and not at 3.
func TestRule119_4_TheDamageOfAManaAbilityLeavesLessLifeToPay(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		life    int
		payable bool
		left    int
	}{
		{name: "not enough", life: 3, left: 3},
		{name: "enough", life: 4, payable: true, left: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustPerformStart(t, nil, nil, []string{porcelainLegionnaire}, []string{"Ancient Tomb"}, nil)
			engine.SetLife(g, 0, tc.life)
			legionnaire := inHand(t, g, 0, porcelainLegionnaire)
			cost := model.Cost{Mana: model.ManaCost{Generic: 2, Phyrexian: model.Mana{model.ColorWhite: 1}}}
			wantOffers(t, g, porcelainLegionnaire, castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: cost, Payable: tc.payable})

			err := g.CastSpell(0, legionnaire, engine.CastChoices{})

			if tc.payable && err != nil || !tc.payable && !errors.Is(err, engine.ErrNotEnoughLife) {
				t.Errorf("CastSpell(0, %s) at %d life error = %v, payable %t", porcelainLegionnaire, tc.life, err, tc.payable)
			}
			if got := g.Life(0); got != tc.left {
				t.Errorf("Life(0) = %d, want %d", got, tc.left)
			}
		})
	}
}

// TestRule119_4_AManaAbilityWhoseDamageWouldLeaveTooLittleLifeIsNotOffered checks 119.4, 601.2h: at 3 life with the 2 life of {W/P} announced,
// Ancient Tomb's damage would keep them from being paid, so the player, who would take it first, pays {2} with Forests.
func TestRule119_4_AManaAbilityWhoseDamageWouldLeaveTooLittleLifeIsNotOffered(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, nil, taking("Ancient Tomb"), []string{porcelainLegionnaire}, []string{"Ancient Tomb", "Forest", "Forest"}, nil)
	engine.SetLife(g, 0, 3)

	if err := g.CastSpell(0, inHand(t, g, 0, porcelainLegionnaire), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", porcelainLegionnaire, err)
	}

	if tapped, _ := g.IsTapped(permanentNamed(g, 0, "Ancient Tomb")); tapped {
		t.Error("IsTapped(Ancient Tomb) = true, want false")
	}
	if got, want := g.Life(0), 1; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}

// TestRule119_4_APlayerMayTakeDamageTheyHaveNoLifeFor checks 119.4: damage pays nothing, so at 1 life Ancient Tomb still pays Arcane Signet's {2}.
func TestRule119_4_APlayerMayTakeDamageTheyHaveNoLifeFor(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, nil, nil, []string{"Arcane Signet"}, []string{"Ancient Tomb"}, nil)
	engine.SetLife(g, 0, 1)

	if err := g.CastSpell(0, inHand(t, g, 0, "Arcane Signet"), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Arcane Signet) returned unexpected error: %v", err)
	}
}

// taking returns a Chooser that takes the mana ability of the source of the name whenever it is offered, and makes every other choice as engine.DefaultChooser does.
func taking(name string) engine.Chooser {
	return picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		i := slices.IndexFunc(c.Options, func(o choices.Option) bool { return v.Name(o.Object) == name })
		if c.Purpose.Action != model.ActionActivateMana || i < 0 {
			return nil
		}
		return []int{i}
	}}
}

// TestRule119_4_DamageLeavesNoLifeForALaterAbilityToPay checks 119.4, 601.2h: at 3 life Ancient Tomb's 2 damage would leave the life of one of two Spires of Industry only,
// and both are needed for {G}{G}, so engine.DefaultChooser, which takes the first offered, taps them first, though the Tomb entered first.
func TestRule119_4_DamageLeavesNoLifeForALaterAbilityToPay(t *testing.T) {
	t.Parallel()

	spell := costing("Test Four", model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorGreen: 2}})
	g := mustPerformStart(t, mustCatalog(t, spell), nil, []string{"Test Four"}, []string{"Ancient Tomb", "Spire of Industry", "Spire of Industry", porcelainLegionnaire}, nil)
	engine.SetLife(g, 0, 3)

	mustPerform(t, g, mustListed(t, g, engine.ActionKindCast, inHand(t, g, 0, "Test Four")))
}

// TestRule119_4_AManaAbilityThatWouldKillItsPlayerIsOfferedLast checks 119.4, 704.5a: at 1 life Karplusan Forest's {G} would deal its player their last damage,
// so engine.DefaultChooser, which takes the first offered, sacrifices a Treasure instead.
func TestRule119_4_AManaAbilityThatWouldKillItsPlayerIsOfferedLast(t *testing.T) {
	t.Parallel()

	spell := costing("Test One", model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}})
	g := mustPerformStart(t, mustCatalog(t, spell, karplusanForest(), model.TreasureToken()), nil, []string{"Test One"}, []string{"Karplusan Forest"}, nil)
	engine.PutTokenOntoBattlefield(g, 0, treasureName)
	engine.SetLife(g, 0, 1)

	mustPerform(t, g, mustListed(t, g, engine.ActionKindCast, inHand(t, g, 0, "Test One")))

	if got := g.Life(0); got != 1 {
		t.Errorf("Life(0) = %d, want 1: the Treasure pays {G}", got)
	}
}

// TestRule601_2g_TwentyTreasuresAndEightLandsPayTwenty checks 601.2g: a cost of {20} is paid with eight lands and as many of twenty Treasures as it takes.
func TestRule601_2g_TwentyTreasuresAndEightLandsPayTwenty(t *testing.T) {
	t.Parallel()

	spell := costing("Test Twenty", model.ManaCost{Generic: 20})
	lands := []string{"Forest", "Island", "Plains", "Forest", "Island", "Ancient Tomb", "Karplusan Forest", "Spire of Industry"}
	g := mustPerformStart(t, mustCatalog(t, spell, karplusanForest(), model.TreasureToken()), nil, []string{"Test Twenty"}, lands, nil)
	for range 20 {
		engine.PutTokenOntoBattlefield(g, 0, treasureName)
	}

	mustPerform(t, g, mustListed(t, g, engine.ActionKindCast, inHand(t, g, 0, "Test Twenty")))
}

// costing returns an artifact of the name and mana cost, with no ability.
func costing(name string, cost model.ManaCost) *model.OracleCard {
	return model.Permanent(model.CopiableValues{Name: name, ManaCost: cost, Types: model.NewTypeSet(model.CardTypeArtifact)})
}

// TestRule601_2b_TheHybridHalfTheAbilitiesThatCanBeTakenBackPayIsOfferedFirst checks 601.2b, 107.4e: the {R/W} of Boros Recruit is payable with a Treasure either way and with a Plains as {W},
// so engine.DefaultChooser, which takes the first offered, announces {W} though {R} is printed first, and keeps the Treasure.
func TestRule601_2b_TheHybridHalfTheAbilitiesThatCanBeTakenBackPayIsOfferedFirst(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t, borosRecruit(), model.TreasureToken()), nil, []string{"Boros Recruit"}, []string{"Plains"}, nil)
	treasure := engine.PutTokenOntoBattlefield(g, 0, treasureName)

	if err := g.CastSpell(0, inHand(t, g, 0, "Boros Recruit"), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Boros Recruit) returned unexpected error: %v", err)
	}

	if !controls(g, 0, treasure) {
		t.Errorf("Permanents(0) = %q, want the Treasure not sacrificed: the Plains pays {W}", permanentNames(g, 0))
	}
}

// TestRule601_2b_AHybridHalfOnlyADamagingAbilityPaysIsOfferedFirstWhereNothingElseDoes checks 601.2b, 107.4e: the {R/W} of Boros Recruit is payable with Karplusan Forest's {R} alone,
// which deals damage, so {R} is offered first all the same, and engine.DefaultChooser casts it.
func TestRule601_2b_AHybridHalfOnlyADamagingAbilityPaysIsOfferedFirstWhereNothingElseDoes(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t, borosRecruit(), karplusanForest()), nil, []string{"Boros Recruit"}, []string{"Karplusan Forest"}, nil)

	if err := g.CastSpell(0, inHand(t, g, 0, "Boros Recruit"), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Boros Recruit) returned unexpected error: %v", err)
	}
}

// TestRule601_2b_TheHybridHalfFloatingManaPaysIsOfferedFirst checks 601.2b, 107.4e: the Swamp was tapped before the cast, so its {B} is in the pool and pays
// the {W/B} of Thopter Foundry, leaving one of two Treasures for the {U}: engine.DefaultChooser announces {B} though {W} is printed first.
func TestRule601_2b_TheHybridHalfFloatingManaPaysIsOfferedFirst(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t, thopterFoundry(), model.TreasureToken()), nil, []string{"Thopter Foundry"}, []string{"Swamp"}, nil)
	engine.PutTokenOntoBattlefield(g, 0, treasureName)
	engine.PutTokenOntoBattlefield(g, 0, treasureName)
	mustPerform(t, g, mustListed(t, g, engine.ActionKindMana, permanentNamed(g, 0, "Swamp")))

	if err := g.CastSpell(0, inHand(t, g, 0, "Thopter Foundry"), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Thopter Foundry) returned unexpected error: %v", err)
	}

	if got := len(g.Permanents(0)); got != 2 {
		t.Errorf("Permanents(0) = %q, want one Treasure kept", permanentNames(g, 0))
	}
}

// thopterFoundry is Thopter Foundry, {W/B}{U}, but for its ability.
func thopterFoundry() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Thopter Foundry", ManaCost: model.ManaCost{Hybrid: model.HybridMana{model.HybridSymbolWB: 1}, Symbols: model.Mana{model.ColorBlue: 1}},
		Types: model.NewTypeSet(model.CardTypeArtifact),
	})
}

// TestRule601_2b_TheHybridHalfThatSacrificesFewerTreasuresIsOfferedFirst checks 601.2b, 107.4e: the {U} of Thopter Foundry takes one of two Treasures, and its {W/B}
// the Swamp as {B} or the other Treasure as {W}, so engine.DefaultChooser, which takes the first offered, announces {B} though {W} is printed first.
func TestRule601_2b_TheHybridHalfThatSacrificesFewerTreasuresIsOfferedFirst(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t, thopterFoundry(), model.TreasureToken()), nil, []string{"Thopter Foundry"}, []string{"Swamp"}, nil)
	engine.PutTokenOntoBattlefield(g, 0, treasureName)
	engine.PutTokenOntoBattlefield(g, 0, treasureName)

	if err := g.CastSpell(0, inHand(t, g, 0, "Thopter Foundry"), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Thopter Foundry) returned unexpected error: %v", err)
	}

	if got := len(g.Permanents(0)); got != 2 {
		t.Errorf("Permanents(0) = %q, want one Treasure kept", permanentNames(g, 0))
	}
}

// TestRule601_2b_ATreasureNeededForTheManaIsNamedLastToBeSacrificed checks 601.2b, 118.3: the {B} of Embrace Oblivion is payable with a Treasure alone, which its "sacrifice an artifact or creature"
// could name too, leaving none of its mana. engine.DefaultChooser, which names the first, is given Grizzly Bears first, though the Treasure entered first.
func TestRule601_2b_ATreasureNeededForTheManaIsNamedLastToBeSacrificed(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t, model.TreasureToken()), nil, []string{"Embrace Oblivion"}, nil, []string{"Hill Giant"})
	engine.PutTokenOntoBattlefield(g, 0, treasureName)
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	mustPerform(t, g, mustListed(t, g, engine.ActionKindCast, inHand(t, g, 0, "Embrace Oblivion")))

	if got := g.Permanents(0); len(got) != 0 {
		t.Errorf("Permanents(0) = %q, want Grizzly Bears sacrificed to the spell and the Treasure for its mana", names(g, got))
	}
}

// TestRule601_2b_ATreasureNeededForTheManaIsNamedLastToBeReturned checks 601.2b, 118.3: the {1} of an ability that returns an artifact is payable with a Treasure alone, which could be the one returned.
// engine.DefaultChooser is given the artifact itself first, though the Treasure entered first. The artifact is the test's own, as Master Transmuter does more.
func TestRule601_2b_ATreasureNeededForTheManaIsNamedLastToBeReturned(t *testing.T) {
	t.Parallel()

	relic := artifactWithCost(model.Cost{Mana: model.ManaCost{Generic: 1}, Return: model.NamedCost{N: 1, Filter: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact)}}})
	g := mustPerformStart(t, mustCatalog(t, relic, model.TreasureToken()), nil, nil, nil, nil)
	engine.PutTokenOntoBattlefield(g, 0, treasureName)
	source := engine.PutOntoBattlefield(g, 0, "Test Relic")

	mustPerform(t, g, mustListed(t, g, engine.ActionKindActivate, source))

	if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Test Relic"}) {
		t.Errorf("Hand(0) = %q, want Test Relic returned and the Treasure sacrificed for its mana", got)
	}
}
