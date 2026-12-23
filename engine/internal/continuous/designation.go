package continuous

import (
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// designationKind is which designation a [designation] is.
type designationKind int

const (
	// designationGoaded is "goaded" (701.15b).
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

// rulesEffect returns the rules of the game the designation has apply to the permanent that has it (613.11).
func (d *designation) rulesEffect() rules.Effect {
	holder := model.TheseObjects{d.holder}
	e := rules.Effect{Ref: rules.Ref{Origin: rules.OriginDesignation, Source: d.holder}, You: d.by}
	switch d.kind { //nolint:gocritic // a switch of one case, for the exhaustive linter to flag the next kind
	case designationGoaded: // two requirements to attack (701.15b), one pair for each player who goaded it (701.15c)
		e.Mods = []model.ScopedRulesMod{
			{Scope: holder, Mod: model.AttacksIfAble{}},
			{Scope: holder, Mod: model.AttacksOtherPlayerIfAble{Than: d.by}},
		}
	}
	return e
}

// fingerprint writes the designation.
func (d *designation) fingerprint(w writer) {
	w.Num(int(d.kind))
	w.Num(int(d.holder))
	w.Num(int(d.by))
	d.until.fingerprint(w)
}
