package rules

import "mtg-engine/model"

// permanentReading is what asking a rule about one permanent asks of the game.
type permanentReading interface {
	inForceReading
	objects
}

// CanBeSacrificed reports whether no rule in force keeps the permanent from being sacrificed (701.21a, 101.2).
// It lists no effects, being asked of each permanent a cost may sacrifice: it stops at the first rule that covers it.
func CanBeSacrificed(g permanentReading, id model.ObjectID) bool {
	obj := Lazy(g, id)
	can := true
	walk(g, holds[model.CantBeSacrificed], func(e Effect) bool {
		for _, r := range e.Mods {
			if _, ok := r.Mod.(model.CantBeSacrificed); ok && obj.CoveredBy(g.View(e.Ref.Source, e.You), r.Scope) {
				can = false
			}
		}
		return can
	})
	return can
}
