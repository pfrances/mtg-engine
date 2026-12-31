// Package turnbased performs the turn-based actions, those the game does by itself as a step begins or ends (703.4). It gives no player priority.
// It keeps nothing. It reads the game from the state the mechanics share and asks for what is another's through [Asks].
package turnbased

import (
	"slices"
	"sync"

	"mtg-engine/engine/internal/continuous"
	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// beforeCombat are the turn-based actions of the untap, draw and precombat main steps.
type beforeCombat interface {
	PhaseInUnder(p model.PlayerID)    // 502.1
	Untap(p model.PlayerID)           // 502.3
	Draw(p model.PlayerID)            // 504.1
	AddLoreCounters(p model.PlayerID) // 505.4
}

// combat are the turn-based actions of the combat phase.
type combat interface {
	BeginAttackDeclaration() // 508.1
	BeginBlockDeclaration()  // 509.1
	BeginDamageStep()        // 510.4
	DealCombatDamage()       // 510.1, 510.2
}

// cleanup is what the turn-based actions of the cleanup step ask.
type cleanup interface {
	DiscardToHandSize(p model.PlayerID) // 514.1
	EndThisTurnAbilities()              // 514.2
	EndEffectsAt(m continuous.Moment)   // 514.2
}

// Asks is what the turn-based actions ask of the other mechanics, of the game and of the driver.
type Asks interface {
	eventbatch.Closing
	beforeCombat
	combat
	cleanup
}

// Perform performs the turn-based actions of step s as it begins (703.4).
func Perform(w *world.State, g Asks, s model.Step) {
	active := w.Turn.Active()
	switch s {
	case model.StepUntap:
		g.PhaseInUnder(active) // 502.1
		g.Untap(active)        // 502.3
	case model.StepDraw:
		g.Draw(active) // 504.1
	case model.StepPrecombatMain:
		g.AddLoreCounters(active) // 505.4
	case model.StepDeclareAttackers:
		g.BeginAttackDeclaration() // 508.1
	case model.StepDeclareBlockers:
		g.BeginBlockDeclaration() // 509.1, 802.4
	case model.StepCombatDamage:
		g.BeginDamageStep()  // 510.4
		g.DealCombatDamage() // 510.1, 510.2
	case model.StepCleanup:
		g.DiscardToHandSize(active) // 514.1
		// 514.2: damage is removed and until-end-of-turn effects end at the same time, so no state-based action sees one without the other.
		w.Batch.Begin()
		w.Objects.RemoveDamage()
		g.EndEffectsAt(continuous.CleanupOf(active, w.Turn.Number()))
		g.EndThisTurnAbilities()
		w.End(g)
	case model.StepUpkeep, model.StepBeginningOfCombat, model.StepEndOfCombat, model.StepPostcombatMain, model.StepEnd:
		// none the engine performs
	}
}

// EmptyPools empties each player's mana pool, as a step or phase ends (500.5, 703.4q);
// as the cleanup step ends, the mana kept until end of turn empties too (514.2). A player keeps the mana a rule in force says they don't lose (613.11),
// and what one says they would lose becomes colorless instead (614.1a).
func EmptyPools(w *world.State) {
	// Each read once, and only if a pool holds mana to lose.
	keeping := sync.OnceValue(func() []rules.Rule[model.KeepUnspentMana] { return rules.InForce[model.KeepUnspentMana](w) })
	colorless := sync.OnceValue(func() []rules.Rule[model.UnspentManaBecomesColorless] {
		return rules.InForce[model.UnspentManaBecomesColorless](w)
	})
	w.Players.EmptyPools(w.Turn.Step() == model.StepCleanup, func(p model.PlayerID, c model.Color) model.Color {
		switch {
		case slices.ContainsFunc(keeping(), func(r rules.Rule[model.KeepUnspentMana]) bool { return r.Mod.Color == c && r.Mod.About(r.View, p) }):
			return c
		case slices.ContainsFunc(colorless(), func(r rules.Rule[model.UnspentManaBecomesColorless]) bool { return r.Mod.About(r.View, p) }):
			return model.ColorColorless
		}
		return 0
	})
	w.Layers.ChangedIfRead(layers.ManaPools)
}
