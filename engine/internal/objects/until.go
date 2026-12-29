package objects

import (
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Until is what has an object in exile return (610.3), to the zone From, which the object left: the Source leaving the battlefield, or an opponent of
// Opponents becoming the monarch after Since. It returns after nothing for the zero value.
type Until struct {
	From   model.Zone
	Source model.ObjectID // 0 unless it returns as this leaves the battlefield

	Since     cardtext.Timestamp // 0 unless it returns as an opponent of Opponents becomes the monarch
	Opponents model.PlayerID     // the player whose opponents those are
}

// ReturnAfter has the object in exile return once what u says occurs (610.3), and after nothing for the zero value; see [Object.Until].
func (t *Table) ReturnAfter(id model.ObjectID, u Until) { t.byID[id].until = u }
