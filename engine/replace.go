package engine

import "mtg-engine/model"

// replacementOf is a replacement effect in force (614.1), with whom its functions read the game as: its source, and its controller, its "you" (109.5).
// It holds no view, which would point to the game it was made in rather than to a clone of it.
type replacementOf struct {
	r      model.Replacement
	source ObjectID
	you    PlayerID
}

// permissionReplacements returns the replacement effects that come with the permission a spell is cast through, which apply to the spell for as long as it is that object:
// Kess's "If a spell cast this way would be put into a graveyard, exile it instead" (614.1a), however it leaves the stack, countered too (701.6a).
func (g *Game) permissionReplacements(perm rule[model.CastPermission]) []replacementOf {
	if !perm.r.ExileInstead {
		return nil
	}
	exile := model.ExileInsteadOfGraveyard()
	exile.Text = "If a spell cast this way would be put into a graveyard, exile it instead."
	return []replacementOf{{r: exile, source: perm.view.source, you: perm.view.you}}
}

// replacements returns the replacement effects that may apply to the move, in the order [DefaultChooser] would apply them, if it chooses (616.1e):
// the object's own, which its own abilities generate (113.6b, 113.6h), while it has them (613.1f); those that came with it, as a spell from its permission;
// then those of the static abilities of the permanents on the battlefield that have them (604.2), in the order the permanents entered.
//
// TODO(614.12): to determine those that apply to a permanent entering, and how, read the permanent as it would exist on the battlefield, in layers,
// with the replacements applied so far. Only the face it enters as is read, for its own replacements, without the continuous effects that would apply to it.
// TODO(614.15): a resolving spell's or ability's self-replacement effects would come with the move it makes, as the spell's come with it.
// TODO(614.16): creating a token is an event the replacements watch for too, once the engine creates tokens.
func (g *Game) replacements(m zoneMove) []replacementOf {
	id := m.id
	var rs []replacementOf
	def, you := g.def(id), g.controller(id)
	if m.to == zoneBattlefield {
		def, you = g.copiable(id, m.as), m.controller // 614.12
	}
	if len(def.Replacements) > 0 && !g.characteristics(id).lostAbilities {
		for _, r := range def.Replacements {
			rs = append(rs, replacementOf{r: r, source: id, you: you})
		}
	}
	rs = append(rs, g.objects[id].replacements...)
	for _, perm := range g.battlefield {
		statics := g.def(perm).Statics.Replacements
		if len(statics) == 0 || g.characteristics(perm).lostAbilities {
			continue
		}
		for _, r := range statics {
			rs = append(rs, replacementOf{r: r, source: perm, you: g.controller(perm)})
		}
	}
	return rs
}

// replace applies the replacement effects to the move that would happen (614.6), in the order of 616.1: of those that apply, a self-replacement effect first (616.1a),
// then one that changes under whose control the object enters (616.1b), one that has it enter as a copy (616.1c), one that has it enter with its back face up (616.1d),
// then any other (616.1e). The affected object's controller chooses among those of the first step that has some, or its owner if it has no controller (616.1),
// which [Game.controller] returns for a card that is neither a spell nor a permanent (108.4a).
// Once one is applied, the process repeats with those that apply to the move as it is now (616.1f, 616.2), each one applied once at most (614.5).
//
// TODO(614.12a): a replacement that requires a choice as a permanent enters, such as paying life, would have Modify make it, which it can't through a View.
func (g *Game) replace(p *model.ProposedMove, rs []replacementOf) {
	if len(rs) == 0 {
		return
	}
	applied := make([]bool, len(rs))
	for {
		var first []int // those that apply, at the first step of 616.1 that has some
		step := 0
		for i := range rs {
			if applied[i] || !rs[i].r.Applies(g.view(rs[i].source, rs[i].you), *p) {
				continue
			}
			switch s := orderStep(rs[i].r.Kind); {
			case len(first) == 0 || s < step:
				first, step = []int{i}, s
			case s == step:
				first = append(first, i)
			}
		}
		if len(first) == 0 {
			return
		}
		i := first[0]
		if len(first) > 1 {
			i = g.chooseReplacement(p.Object, rs, first)
		}
		applied[i] = true
		*p = rs[i].r.Modify(g.view(rs[i].source, rs[i].you), *p)
	}
}

// chooseReplacement has the affected object's controller choose which of the replacement effects, by index, to apply next (616.1), and returns the index chosen.
// Each option is the text of an effect, with its source.
func (g *Game) chooseReplacement(affected ObjectID, rs []replacementOf, among []int) int {
	options := make([]Option, len(among))
	for k, i := range among {
		options[k] = Option{Kind: OptionKindText, Object: rs[i].source, Number: k, Text: rs[i].r.Text}
	}
	c := Choice{Player: g.controller(affected), Object: affected, Purpose: model.Purpose{Action: model.ActionApplyReplacement}, Options: options, Least: 1, Most: 1}
	return among[g.chosen(c)[0]]
}

// orderStep returns the step of 616.1 at which a replacement of the kind may be chosen, the lower first.
func orderStep(k model.ReplacementKind) int {
	switch k {
	case model.ReplacementKindSelf:
		return 0 // 616.1a
	case model.ReplacementKindControl:
		return 1 // 616.1b
	case model.ReplacementKindCopy:
		return 2 // 616.1c
	case model.ReplacementKindBackFaceUp:
		return 3 // 616.1d
	case model.ReplacementKindOther:
		return 4 // 616.1e
	default:
		return 4
	}
}
