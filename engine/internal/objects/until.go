package objects

import "mtg-engine/model"

// UntilLeaves is what has an object in exile return (610.3): the Source leaving the battlefield, to the zone From, which the object left.
type UntilLeaves struct {
	Source model.ObjectID // 0 for an object that returns after nothing
	From   model.Zone
}

// ReturnAfter has the object in exile return once u.Source leaves the battlefield (610.3), and after nothing for the zero value; see [Object.Until].
func (t *Table) ReturnAfter(id model.ObjectID, u UntilLeaves) { t.byID[id].until = u }
