package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

const lockjaw = "Lockjaw, Slobbering Teleporter"

// TestLockjawTeleportsAfterANoncreatureSpell checks "Vigilance" and "At the beginning of combat on your turn, if you've cast a noncreature spell this turn, put a
// +1/+1 counter on Lockjaw. When you do, Lockjaw and up to one other target creature you control can't be blocked this turn.".
func TestLockjawTeleportsAfterANoncreatureSpell(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		opt       bool
		blockable bool
	}{{true, false}, {false, true}} {
		g := mustPassToCombatAfterOpt(t, allTargets{}, c.opt, with(theirs("Serra Angel", "Serra Angel"), lockjaw, "Grizzly Bears", "Hill Giant")...)

		if !mustPermanentNamed(t, g, 0, lockjaw).Keywords.Has(model.KeywordVigilance) {
			t.Error("Lockjaw has no vigilance")
		}
		counters := 0
		if c.opt {
			counters = 1
		}
		wantCounters(t, g, lockjaw, counters)

		mustPassToBlocks(t, g, lockjaw, "Grizzly Bears")
		angel := mustPermanentNamed(t, g, 1, "Serra Angel").ID
		for _, attacker := range []string{lockjaw, "Grizzly Bears"} {
			block := []model.Block{{Blocker: angel, Attacker: mustPermanentNamed(t, g, 0, attacker).ID}}
			if err := g.DeclareBlockers(1, block); (err == nil) != c.blockable {
				t.Errorf("with Opt cast %t, blocking %s returned %v", c.opt, attacker, err)
			}
			if c.blockable {
				break // blockers are declared once
			}
		}
	}
}

// TestLockjawTeleportsAloneWithNoOtherCreature checks "up to one other target creature you control": Lockjaw itself is no "other".
func TestLockjawTeleportsAloneWithNoOtherCreature(t *testing.T) {
	t.Parallel()

	var offered []string
	g := mustPassToCombatAfterOpt(t, offeredTargets{names: &offered}, true, with(theirs("Serra Angel"), lockjaw)...)

	wantCounters(t, g, lockjaw, 1)
	if len(offered) != 0 {
		t.Errorf("targets offered = %v, want none", offered)
	}
	mustPassToBlocks(t, g, lockjaw)
	block := model.Block{Blocker: mustPermanentNamed(t, g, 1, "Serra Angel").ID, Attacker: mustPermanentNamed(t, g, 0, lockjaw).ID}
	if err := g.DeclareBlockers(1, []model.Block{block}); err == nil {
		t.Error("Lockjaw was blocked, want it refused")
	}
}

// TestLockjawOffersOnlyYourOtherCreatures checks "target creature you control".
func TestLockjawOffersOnlyYourOtherCreatures(t *testing.T) {
	t.Parallel()

	var offered []string
	mustPassToCombatAfterOpt(t, offeredTargets{names: &offered}, true, with(theirs("Serra Angel", "Serra Angel"), lockjaw, "Grizzly Bears", "Hill Giant")...)

	if want := []string{"Grizzly Bears", "Hill Giant"}; !slices.Equal(offered, want) {
		t.Errorf("targets offered = %q, want %q", offered, want)
	}
}
