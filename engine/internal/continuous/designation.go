package continuous

import "mtg-engine/model"

// designationKind is which designation a [designation] is.
type designationKind int

const (
	// designationGoaded is "goaded" (701.15b).
	// TODO(#170): have a goaded creature attack, and another player, if able (701.15b, 508.1d).
	designationGoaded designationKind = iota + 1
)

// designation is a designation an object has (701.15b): it is no characteristic and isn't copiable. It lasts for its duration.
// Each is kept for what holds it, whichever the kind: a designation a player holds (the monarch, 726; the initiative, 727) is another holder, which #110 adds.
type designation struct {
	kind designationKind
	// holder is the permanent that has it.
	holder model.ObjectID
	// by is the player who gave it: who goaded the creature (701.15a, 701.15c).
	by model.PlayerID
	// until is how long it lasts: until the next turn of who goaded the creature (701.15a), if they have left the game too (800.4m, 800.4k).
	until duration
}

// fingerprint writes the designation.
func (d *designation) fingerprint(w writer) {
	w.Num(int(d.kind))
	w.Num(int(d.holder))
	w.Num(int(d.by))
	d.until.fingerprint(w)
}
