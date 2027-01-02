package engine

import (
	"reflect"
	"slices"
	"testing"

	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// TestRule701_3a_ACanBeAttachedAskedWhileTheLayersApplyReadsTheirTable checks 701.3a, 109.5: while the layers apply, a view answers from the table of the objects as the layers have made them so far,
// not from the game, which would compute the layers again inside the layer pass. Player 1's Fire Whip, "Enchant creature you control", is asked about player 0's Hill Giant and player 1's Grizzly Bears
// in a table where player 0 already controls it: the answer follows the table's controller. No catalog card asks it inside a static ability, so only the table can tell the two apart (#121).
func TestRule701_3a_ACanBeAttachedAskedWhileTheLayersApplyReadsTheirTable(t *testing.T) {
	t.Parallel()

	g := mustFingerprintedGame(t)
	giant := g.world.Objects.Battlefield()[1]
	bears := PutOntoBattlefield(g, 1, "Grizzly Bears")
	fireWhip := PutOntoBattlefield(g, 1, "Fire Whip")
	table := slices.Clone(g.world.Layers.BattlefieldLayers(&g.world))
	i := slices.IndexFunc(table, func(r layers.Row) bool { return r.ID == fireWhip })
	table[i].State.Controller = 0 // as a control effect of an earlier layer made it
	v := g.view(fireWhip, 1)
	v.table = table

	if !v.CanBeAttached(fireWhip, giant) || v.CanBeAttached(fireWhip, bears) {
		t.Errorf("CanBeAttached(Fire Whip, ...) in a table where player 0 controls it = %t for their Hill Giant, %t for player 1's Grizzly Bears, want true, false", v.CanBeAttached(fireWhip, giant), v.CanBeAttached(fireWhip, bears))
	}
	w, a := &g.world, (*asks)(g)
	if attaching.CanBeAttached(w, a, fireWhip, giant) || !attaching.CanBeAttached(w, a, fireWhip, bears) {
		t.Errorf("attaching.CanBeAttached(Fire Whip, ...) as the game has it = %t for Hill Giant, %t for Grizzly Bears, want false, true: player 1 controls it", attaching.CanBeAttached(w, a, fireWhip, giant), attaching.CanBeAttached(w, a, fireWhip, bears))
	}
}

// viewMethods says, for each method of model.View, how the layers learn that what a static ability reads through it has changed (611.3a): "always", the writer of what
// it reads tells them at each change (layers.Layers.Changed); the name of a layers.Fact, told only once read, which the method notes ([view.depends]); "constant",
// what it reads doesn't change while the effect lasts; "unreadable", the view answers none as the layers apply.
var viewMethods = map[string]string{ //nolint:gochecknoglobals // a read-only table
	"ActivePlayer":              "always",
	"Attacked":                  "always",
	"AttackedThisTurn":          "always",
	"Attacking":                 "always",
	"AttackersThisCombat":       "unreadable",
	"CanBeAttached":             "always",
	"Commanders":                "Commanders",
	"CombatDamagedBy":           "unreadable",
	"DeclareAttackersStepBegan": "Steps",
	"Became":                    "unreadable",
	"CardsDiscarded":            "Discards",
	"DamageDealtTo":             "DamageToPlayers",
	"DefendingPlayer":           "always",
	"AttackedDuringLastTurn":    "unreadable",
	"DealtDamageThisTurn":       "unreadable",
	"DiedThisTurn":              "always",
	"PlayerAttackedBy":          "always",
	"EnteredThisTurn":           "always",
	"Goaded":                    "unreadable",
	"Graveyard":                 "always",
	"Hand":                      "Hands",
	"InGame":                    "always",
	"Life":                      "LifeTotals",
	"LifeGained":                "LifeTotals",
	"LifeLost":                  "LifeTotals",
	"Linked":                    "LinkedCards",
	"Monarch":                   "always",
	"Object":                    "always",
	"Opponents":                 "always",
	"OpponentsIncludingLeft":    "constant",
	"Paid":                      "constant",
	"Permanents":                "always",
	"Players":                   "always",
	"PermanentsEntered":         "PermanentsEntered",
	"PermanentsLeft":            "PermanentsLeft",
	"PlayersAttackedThisCombat": "always",
	"PlayersAttackedThisTurn":   "always",
	"PoisonCounters":            "always",
	"Source":                    "constant",
	"SourceBecame":              "constant",
	"SpellsCast":                "SpellsCast",
	"StartingLife":              "constant",
	"Step":                      "Steps",
	"TurnsTaken":                "Steps",
	"UnspentMana":               "ManaPools",
	"X":                         "constant",
	"You":                       "constant",
}

// TestRule611_3a_EveryFactAViewReadsIsToldToTheLayers checks that a method added to model.View says how the layers learn of its change, without which a static ability
// reading it would keep its old answer.
func TestRule611_3a_EveryFactAViewReadsIsToldToTheLayers(t *testing.T) {
	t.Parallel()

	view := reflect.TypeFor[model.View]()
	for method := range view.Methods() {
		if name := method.Name; viewMethods[name] == "" {
			t.Errorf("model.View.%s: decide how the layers learn of a change of what it reads, then list it in viewMethods: tell them at each change (\"always\"), "+
				"note a layers.Fact and tell it once read, or answer nothing as the layers apply", name)
		}
	}
	if got := view.NumMethod(); got != len(viewMethods) {
		t.Errorf("viewMethods lists %d methods, model.View has %d", len(viewMethods), got)
	}
}
