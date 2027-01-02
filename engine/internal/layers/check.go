package layers

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// sampled counts a read in n, one of the counts of [reads], and reports whether the game's checks sample it (engine's Checks.RecomputeEvery).
// A read made as a table is computed is neither counted nor sampled: computing it again would read the objects off the battlefield as that computation has them ([underWay]),
// the one it would judge.
func (l *Layers) sampled(g checks, n *int) bool {
	every, _ := g.Sampling()
	if every < 1 || l.underWay.depth > 0 {
		return false
	}
	*n++
	return *n%every == 0
}

// recomputeTable compares the table of the battlefield read from the cache with the table computed again: a change to the game that the cache
// isn't told of ([Layers.Changed]), or a static ability's filter that reads what the cache doesn't follow, leaves them different.
func (l *Layers) recomputeTable(g game, cached []Row) {
	_, report := g.Sampling()
	fresh := l.Table(g, nil)
	if len(fresh) != len(cached) {
		report(fmt.Errorf("%w: the cached battlefield has %d rows, want %d", ErrRecomputed, len(cached), len(fresh)))
		return
	}
	listed := listedKeywords()
	for i, r := range fresh {
		if c := cached[i]; c.ID != r.ID || c.State.Controller != r.State.Controller || !SameCharacteristics(*c.Characteristics, *r.Characteristics) {
			report(fmt.Errorf("%w: the cached characteristics of object %d (%s) are %+v, want %+v", ErrRecomputed, r.ID, r.Characteristics.Name, *c.Characteristics, *r.Characteristics))
			return
		}
		if listed, want := r.Characteristics.Keywords&listed, abilitiesKeywords(r.Characteristics); listed != want {
			report(fmt.Errorf("%w: the keywords of object %d (%s) index %b of its abilities' keywords, want %b", ErrRecomputed, r.ID, r.Characteristics.Name, listed, want))
			return
		}
	}
}

// recomputeSummary compares the summary of the generation, read from its cache, with the summary deduced again: the same changes that would leave the table stale leave it stale too.
func (l *Layers) recomputeSummary(g summaryGame, cached Summary) {
	if fresh := l.summarize(g); cached != fresh {
		_, report := g.Sampling()
		report(fmt.Errorf("%w: the summary is %+v, want %+v", ErrRecomputed, cached, fresh))
	}
}

// recomputeAlone compares the characteristics of the object computed alone in the state with its row of the table computed with the whole battlefield (613.1):
// a static ability of a permanent, an emblem or a graveyard card that reaches the object's zone, which the summary doesn't count ([cardtext.Face].LayeredReach), leaves them different.
func (l *Layers) recomputeAlone(g game, id model.ObjectID, st ObjectState, alone Characteristics) {
	if r := RowOf(l.TableIn(g, id, st), id); !SameCharacteristics(alone, *r.Characteristics) {
		_, report := g.Sampling()
		report(fmt.Errorf("%w: the characteristics of object %d (%s) computed alone in zone %v are %+v, want %+v", ErrRecomputed, id, r.Characteristics.Name, st.Zone, alone, *r.Characteristics))
	}
}

// recomputeActivations compares [Layers.MayHaveActivation]'s answer that the object has nothing to activate in its zone with its characteristics:
// an ability granted that [Summary].Activations doesn't count leaves them different.
func (l *Layers) recomputeActivations(g game, id model.ObjectID, zone model.Zone) {
	c := l.Characteristics(g, id)
	for _, ab := range c.Abilities {
		if a, ok := ab.Def.(*cardtext.ActivatedDef); ok && a.Zones.Has(zone) {
			_, report := g.Sampling()
			report(fmt.Errorf("%w: object %d (%s) has an activated ability that functions in zone %v, though it was found to have none", ErrRecomputed, id, c.Name, zone))
			return
		}
	}
}

// RecomputeControl compares the controller of each permanent, while the summary says no continuous effect changes one ([Summary].Control), with the controller layer 2
// makes it (613.1b): a static ability that gives control the catalog doesn't count ([cardtext.Face].Controls) leaves them different. [Layers.Controller] reads the former,
// and the engine doesn't look, as it settles, for what came under another's control (302.6, 506.4); what is said names which of the two is told.
func (l *Layers) RecomputeControl(g game, what string) {
	for _, r := range l.Table(g, nil) {
		if raw := g.Layered(r.ID).Controller; r.State.Controller != raw {
			_, report := g.Sampling()
			report(fmt.Errorf("%w: %s: object %d (%s) is controlled by player %d with no control effect counted, want player %d", ErrRecomputed, what, r.ID, r.Characteristics.Name, raw, r.State.Controller))
			return
		}
	}
}

// ErrRecomputed is what the game's checks are told (engine's Checks.Report) when a read from a cache or a fast path differs from what is computed again.
var ErrRecomputed = errors.New("a cache or fast path differs from what is computed again")

// listedKeywords returns the keywords each instance of which is an ability of its own ([model.Keyword.Listed]), rebuilt from Listed, as model's own set is unexported.
func listedKeywords() model.KeywordSet {
	var s model.KeywordSet
	for k := range model.Keyword(64) {
		if k.Listed() {
			s |= model.NewKeywordSet(k)
		}
	}
	return s
}

// abilitiesKeywords returns the keywords the object's abilities are: those its index of keywords holds a listed keyword for, and only those.
func abilitiesKeywords(c *Characteristics) model.KeywordSet {
	var s model.KeywordSet
	for _, ab := range c.Abilities {
		s |= cardtext.KeywordsOf(ab.Def)
	}
	return s
}

// SameCharacteristics reports whether two objects have the same characteristics: the same abilities, by what they do and which instance each is, which a layer that grants one
// gives the same in every table, and their enchant abilities the same filter, a [cardtext.Face]'s or a layered effect's, or none.
// Every field of them is compared, the copiable values too, those of a face or of a copy effect, and the rule of the mana value.
func SameCharacteristics(a, b Characteristics) bool {
	return slices.Equal(a.Abilities, b.Abilities) && slices.Equal(slices.Collect(a.Subtypes.All), slices.Collect(b.Subtypes.All)) &&
		a.Values == b.Values && a.MV == b.MV &&
		a.Name == b.Name && a.Cost == b.Cost && a.Supertypes == b.Supertypes && a.Types == b.Types && a.Keywords == b.Keywords &&
		a.Restrictions == b.Restrictions && a.Colors == b.Colors && a.Power == b.Power && a.Toughness == b.Toughness && a.ColorIndicator == b.ColorIndicator &&
		a.Enchant == b.Enchant && a.EnchantPlayer == b.EnchantPlayer && a.LostAll == b.LostAll
}
