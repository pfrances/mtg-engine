package engine

import (
	"fmt"
	"reflect"
	"strings"

	"mtg-engine/model"
)

// verify does the acts of the journal again, with the answers given, and has the function the game was configured with told if they come to another game, or to another choice waited for.
func (g *Game) verify() {
	j := &g.journal
	if g.check == nil || j.kept == nil {
		return
	}
	again := &Game{}
	j.kept.game.copyTo(again)
	again.check, again.chooser = nil, unanswering{}
	again.journal = journal{kept: j.kept, acts: j.acts, answers: j.answers}
	if err := again.redo(); err != nil {
		g.check(err)
		return
	}
	was, is := strings.Split(g.fingerprint(), "\n"), strings.Split(again.fingerprint(), "\n")
	for i := range min(len(was), len(is)) {
		if was[i] != is[i] {
			g.check(fmt.Errorf("%w: %s\nwas %s", ErrNotDeterministic, is[i], was[i]))
			return
		}
	}
}

// checkTriggering tells, if the game verifies, why the effect of the triggered ability of the source isn't one that fits it, which no catalog could check.
func (g *Game) checkTriggering(source ObjectID, t *model.Triggering) {
	if g.check == nil {
		return
	}
	if err := t.Check(); err != nil {
		g.check(fmt.Errorf("a triggered ability of %s: %w", g.Name(source), err))
	}
}

// checkDelayed tells, if the game verifies, why the delayed triggered ability the source creates as it resolves isn't one, which no catalog could check, and reports whether it is (603.7).
func (g *Game) checkDelayed(source ObjectID, a model.TriggeredAbility) bool {
	if g.check == nil {
		return true
	}
	if err := a.Check(); err != nil {
		g.check(fmt.Errorf("a delayed triggered ability of %s: %w", g.Name(source), err))
		return false
	}
	return true
}

// checkCasting tells, if the game verifies, why the rules about casting that the source creates as it resolves can't be applied, which no catalog could check,
// and reports whether they can (601.3).
func (g *Game) checkCasting(source ObjectID, mods []model.ScopedRulesMod) bool {
	if g.check == nil {
		return true
	}
	var in inForce
	g.addRules(&in, ruleRef{}, nil, mods, everywhere)
	rules := in.castRules()
	if err := rules.Check(); err != nil {
		g.check(fmt.Errorf("a rule about casting %s creates: %w", g.Name(source), err))
		return false
	}
	return true
}

// checkGrants tells, if the game verifies, why the modifications the source creates as it resolves can't be applied, which no catalog could check,
// and reports whether they can: they can't grant a static ability that modifies characteristics, whose effect the layers don't generate for a resolution's grant yet.
// TODO(#121): PR 5's summary of each generation, which tells the fast path of [Game.characteristicsIn] that a resolution granted one.
func (g *Game) checkGrants(source ObjectID, p *parts) bool {
	if !p.grantsStatics {
		return true
	}
	if g.check != nil {
		g.check(fmt.Errorf("a modification %s creates: a grant of a static ability that modifies characteristics, which the engine doesn't generate yet", g.Name(source)))
	}
	return false
}

// unanswering has the game wait for every choice.
type unanswering struct{}

func (unanswering) Choose(*Game, Choice) (chosen []int, now bool) { return nil, false }

// fingerprint says all the game is, a line for each part of it, but what it is made of that isn't what it has come to: its catalog, its chooser, its journal and how it is being played.
func (g *Game) fingerprint() string {
	var s strings.Builder
	for f, field := range reflect.ValueOf(g).Elem().Fields() {
		switch name := f.Name; name {
		case "catalog", "chooser", "rng", "check", "verifiedAtEnd", "unreplayable", "actsKept", "journal", "acting", "stopping", "diverged", "generation", "layerCache", "layerSourcesAt", "hasLayerSources", "conditionalAt", "hasConditional":
		case "players", "objects":
			for n := range field.Len() {
				fmt.Fprintf(&s, "%s[%d] ", name, n)
				write(&s, field.Index(n))
				s.WriteByte('\n')
			}
		default:
			s.WriteString(name + " ")
			write(&s, field)
			s.WriteByte('\n')
		}
	}
	return s.String()
}

// write writes what the value holds, through pointers, but not what is code, nor the definitions of cards, which nothing changes.
// A face is written in full where it is data, as the copied face of a permanent, which a copy effect builds as the game goes;
// the face an [abilityKey] names is written as its name, because the abilities of that face refer to it.
func write(s *strings.Builder, v reflect.Value) {
	switch v.Kind() { //nolint:exhaustive // every other kind is written as it is
	case reflect.Func:
	case reflect.Pointer, reflect.Interface:
		switch {
		case v.IsNil():
			s.WriteString("nil")
		case v.Type() == reflect.TypeFor[*entry]():
			s.WriteString(v.Elem().FieldByName("Name").String())
		case v.Type() == reflect.TypeFor[onStack]() || v.Type() == reflect.TypeFor[abilityDef]():
			s.WriteString("an ability")
		case v.Kind() == reflect.Interface:
			s.WriteString(v.Elem().Type().String())
			write(s, v.Elem())
		default:
			write(s, v.Elem())
		}
	case reflect.Struct:
		s.WriteByte('{')
		for f, field := range v.Fields() {
			if v.Type() == reflect.TypeFor[abilityKey]() && f.Name == "face" {
				if field.IsNil() {
					s.WriteString("nil")
				} else {
					s.WriteString(field.Elem().FieldByName("Name").String())
				}
			} else {
				write(s, field)
			}
			s.WriteByte(' ')
		}
		s.WriteByte('}')
	case reflect.Slice, reflect.Array:
		s.WriteByte('[')
		if v.Type().Elem() == reflect.TypeFor[held]() {
			s.WriteString("abilities")
		} else {
			for i := range v.Len() {
				write(s, v.Index(i))
				s.WriteByte(' ')
			}
		}
		s.WriteByte(']')
	default:
		fmt.Fprint(s, v)
	}
}
