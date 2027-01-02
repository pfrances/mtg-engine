package layers

// A Fact is a fact of the game that a static ability may read, and that changes too often to have the layers compute the battlefield again at each change:
// they are told of a change only once their effects have read the fact, as what they computed is otherwise the same after it (611.3a).
type Fact uint16

// The facts.
const (
	LifeTotals        Fact = 1 << iota // the players' life totals (119.1)
	Hands                              // the cards in the players' hands (402.1)
	SpellsCast                         // the spells cast this turn (601.2i)
	Steps                              // the step, and whether a declare attackers step of the turn has begun (500.1, 508.1)
	Commanders                         // the objects of the players' commanders' cards (903.3)
	PermanentsEntered                  // the permanents that entered this turn
	PermanentsLeft                     // the permanents that left the battlefield this turn
	LinkedCards                        // the cards in exile linked to an object (607.2a)
	DamageToPlayers                    // the damage the players have been dealt this turn (120.3)
	ManaPools                          // the mana in the players' mana pools (106.4)
	Discards                           // the cards discarded this turn (701.9a)
)

// Read notes that an effect read the fact as the layers applied, so that what they computed depends on it.
func (l *Layers) Read(f Fact) { l.read |= f }

// ChangedIfRead is [Layers.Changed] for a change of the fact: only if an effect has read it since the last change.
func (l *Layers) ChangedIfRead(f Fact) {
	if l.read&f != 0 {
		l.Changed()
	}
}
