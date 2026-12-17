package engine

import (
	"slices"
	"testing"

	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/layers"
)

// TestRule701_3a_ACanBeAttachedAskedWhileTheLayersApplyReadsTheirTable checks 701.3a, 109.5: while the layers apply, a view answers from the table of the objects as the layers have made them so far,
// not from the game, which would compute the layers again inside the layer pass. Player 1's Fire Whip, "Enchant creature you control", is asked about player 0's Hill Giant and player 1's Grizzly Bears
// in a table where player 0 already controls it: the answer follows the table's controller. No catalog card asks it inside a static ability, so only the table can tell the two apart (#121).
func TestRule701_3a_ACanBeAttachedAskedWhileTheLayersApplyReadsTheirTable(t *testing.T) {
	t.Parallel()

	g := mustFingerprintedGame(t)
	giant := g.objects.Battlefield()[1]
	bears := PutOntoBattlefield(g, 1, "Grizzly Bears")
	fireWhip := PutOntoBattlefield(g, 1, "Fire Whip")
	table := slices.Clone(g.layers.BattlefieldLayers((*layersPort)(g)))
	i := slices.IndexFunc(table, func(r layers.Row) bool { return r.ID == fireWhip })
	table[i].State.Controller = 0 // as a control effect of an earlier layer made it
	v := g.view(fireWhip, 1)
	v.table = table

	if !v.CanBeAttached(fireWhip, giant) || v.CanBeAttached(fireWhip, bears) {
		t.Errorf("CanBeAttached(Fire Whip, ...) in a table where player 0 controls it = %t for their Hill Giant, %t for player 1's Grizzly Bears, want true, false", v.CanBeAttached(fireWhip, giant), v.CanBeAttached(fireWhip, bears))
	}
	port := (*attachingPort)(g)
	if attaching.CanBeAttached(port, fireWhip, giant) || !attaching.CanBeAttached(port, fireWhip, bears) {
		t.Errorf("attaching.CanBeAttached(Fire Whip, ...) as the game has it = %t for Hill Giant, %t for Grizzly Bears, want false, true: player 1 controls it", attaching.CanBeAttached(port, fireWhip, giant), attaching.CanBeAttached(port, fireWhip, bears))
	}
}
