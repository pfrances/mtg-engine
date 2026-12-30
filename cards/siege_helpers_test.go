package cards_test

import "mtg-engine/engine"

// siegeStart is a start of player 0's main phase with the Siege in their hand, the lands to cast it, and the permanents.
func siegeStart(siege string, permanents ...string) engine.Start {
	lands := []string{"Plains", "Plains", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain"}
	return mainPhase([]string{siege}, permanentsNamed(append(lands, permanents...)...)...)
}
