package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSkrelvsHiveMakesAMiteAtYourUpkeepForALife checks "At the beginning of your upkeep, you lose 1 life and create a 1/1 colorless Phyrexian Mite artifact creature token
// with toxic 1 and "This token can't block."": not at an opponent's upkeep.
func TestSkrelvsHiveMakesAMiteAtYourUpkeepForALife(t *testing.T) {
	t.Parallel()

	library := []string{"Plains", "Plains", "Plains"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(library...)}, {Life: 20, Library: engine.NewLibrary(library...)}},
		Battlefield: append(permanentsNamed("Skrelv's Hive"), opponents("Grizzly Bears")...),
	})

	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if got := countNamed(g, 0, "Phyrexian Mite Token"); got != 0 {
		t.Errorf("after an opponent's upkeep, player 0 has %d Mites, want 0", got)
	}

	mustPassTo(t, g, 5, model.StepPrecombatMain)

	mite := mustPermanentNamed(t, g, 0, "Phyrexian Mite Token")
	artifactCreature := model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature)
	if mite.Power != 1 || mite.Toughness != 1 || mite.Colors != 0 || mite.Types != artifactCreature || !mite.Keywords.Has(model.KeywordToxic) {
		t.Errorf("the token is %d/%d of colors %v, types %v and keywords %v, want a 1/1 colorless artifact creature with toxic",
			mite.Power, mite.Toughness, mite.Colors, mite.Types, mite.Keywords)
	}
	if got := mustPlayer(t, g, 0).Life; got != 19 {
		t.Errorf("Player(0).Life = %d, want 19", got)
	}
}

// TestSkrelvsHivesMiteCantBlock checks "This token can't block." of the token.
func TestSkrelvsHivesMiteCantBlock(t *testing.T) {
	t.Parallel()

	library := []string{"Plains", "Plains", "Plains"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(library...)}, {Life: 20, Library: engine.NewLibrary(library...)}},
		Battlefield: append(permanentsNamed("Skrelv's Hive"), opponents("Grizzly Bears")...),
	})
	mustPassTo(t, g, 6, model.StepDeclareAttackers)
	mite := mustPermanentNamed(t, g, 0, "Phyrexian Mite Token")
	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: g.Permanents(1)[0], Defender: 0})
	mustPassTo(t, g, 6, model.StepDeclareBlockers)

	if err := g.DeclareBlockers(0, []model.Block{{Blocker: mite.ID, Attacker: g.Permanents(1)[0]}}); err == nil {
		t.Errorf("DeclareBlockers(0, the Mite) returned no error, want it refused")
	}
}

// TestSkrelvsHiveGivesLifelinkToToxicCreaturesWhileCorrupted checks "Corrupted — As long as an opponent has three or more poison counters, creatures you control with toxic
// have lifelink.": yours with toxic alone, and not your own poison counters.
func TestSkrelvsHiveGivesLifelinkToToxicCreaturesWhileCorrupted(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name         string
		mine, theirs int
		lifelink     bool
	}{
		{name: "two_poison_counters", theirs: 2},
		{name: "three_poison_counters", theirs: 3, lifelink: true},
		{name: "your_own_poison_counters", mine: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{
					{Life: 20, Counters: model.CountersOf(model.CounterKindPoison, tc.mine)},
					{Life: 20, Counters: model.CountersOf(model.CounterKindPoison, tc.theirs)},
				},
				Battlefield: append(permanentsNamed("Skrelv's Hive", "Pestilent Syphoner", "Grizzly Bears"), opponents("Pestilent Syphoner")...),
			})

			syphoner, bears := mustPermanentNamed(t, g, 0, "Pestilent Syphoner"), mustPermanentNamed(t, g, 0, "Grizzly Bears")
			theirs := mustPermanentNamed(t, g, 1, "Pestilent Syphoner")
			if got := syphoner.Keywords.Has(model.KeywordLifelink); got != tc.lifelink {
				t.Errorf("your creature with toxic has lifelink = %t, want %t", got, tc.lifelink)
			}
			if bears.Keywords.Has(model.KeywordLifelink) || theirs.Keywords.Has(model.KeywordLifelink) {
				t.Errorf("a creature without toxic, or an opponent's, has lifelink")
			}
		})
	}
}
