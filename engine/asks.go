package engine

import (
	"mtg-engine/engine/internal/activating"
	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/casting"
	"mtg-engine/engine/internal/combat"
	"mtg-engine/engine/internal/continuous"
	"mtg-engine/engine/internal/counters"
	"mtg-engine/engine/internal/damage"
	"mtg-engine/engine/internal/discarding"
	"mtg-engine/engine/internal/ending"
	"mtg-engine/engine/internal/leaving"
	"mtg-engine/engine/internal/libraries"
	"mtg-engine/engine/internal/lifechange"
	"mtg-engine/engine/internal/opening"
	"mtg-engine/engine/internal/paying"
	"mtg-engine/engine/internal/permanents"
	"mtg-engine/engine/internal/phasing"
	"mtg-engine/engine/internal/priority"
	"mtg-engine/engine/internal/resolving"
	"mtg-engine/engine/internal/sagas"
	"mtg-engine/engine/internal/special"
	"mtg-engine/engine/internal/statebased"
	"mtg-engine/engine/internal/targeting"
	"mtg-engine/engine/internal/triggering"
	"mtg-engine/engine/internal/turnbased"
	"mtg-engine/engine/internal/zonechange"
)

// asks is the game as the mechanics that take the state they share (world.State) ask it for what is another's: each method is a call between mechanics,
// or one of the driver, in the file named for the one called (asks_zonechange.go holds the calls into zonechange).
type asks Game

var (
	_ activating.Asks = (*asks)(nil)
	_ attaching.Asks  = (*asks)(nil)
	_ casting.Asks    = (*asks)(nil)
	_ combat.Asks     = (*asks)(nil)
	_ continuous.Asks = (*asks)(nil)
	_ counters.Asks   = (*asks)(nil)
	_ damage.Asks     = (*asks)(nil)
	_ discarding.Asks = (*asks)(nil)
	_ ending.Asks     = (*asks)(nil)
	_ leaving.Asks    = (*asks)(nil)
	_ libraries.Asks  = (*asks)(nil)
	_ lifechange.Asks = (*asks)(nil)
	_ opening.Asks    = (*asks)(nil)
	_ paying.Asks     = (*asks)(nil)
	_ permanents.Asks = (*asks)(nil)
	_ phasing.Asks    = (*asks)(nil)
	_ priority.Asks   = (*asks)(nil)
	_ resolving.Asks  = (*asks)(nil)
	_ sagas.Asks      = (*asks)(nil)
	_ special.Asks    = (*asks)(nil)
	_ statebased.Asks = (*asks)(nil)
	_ targeting.Asks  = (*asks)(nil)
	_ triggering.Asks = (*asks)(nil)
	_ turnbased.Asks  = (*asks)(nil)
	_ zonechange.Asks = (*asks)(nil)
)
