package engine

import "mtg-engine/model"

// Concede has player p concede the game: they leave it immediately and lose (104.3a), with what they own and control (800.4a).
// They can do so at any time the game waits on a player, for priority or for a declaration, and it needn't be on them.
// It returns [ErrUnknownPlayer], [ErrGameOver] or [ErrLeftGame] for a player who can't, and [ErrActUnderWay] while an act is under way, an [Observer] being called included.
// TODO(#445): a player can concede while a choice is made too, which stops the act midway.
func (g *Game) Concede(p model.PlayerID) error {
	return g.act(conceding{player: p})
}
