package engine

// The batch of events keeps what its replacement effects read for itself alone. These tests are white-box (package engine), as what is kept is read by the next zone change only.

import (
	"testing"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/model"
)

// TestRule614_4_TheBattlefieldBeforeAnEventIsReadForItsBatchAlone checks 614.4: the battlefield as the replacement effects read it before an event is kept while the batch of
// that event is open, so that each of its zone changes reads the same, and no longer: not outside a batch, nor past one that recorded no event.
func TestRule614_4_TheBattlefieldBeforeAnEventIsReadForItsBatchAlone(t *testing.T) {
	t.Parallel()

	g := mustCorpusGame(t, DefaultChooser{}, 2)
	outside := replacement.BeforeEvent((*replacementPort)(g))
	if replacement.BeforeEvent((*replacementPort)(g)) == outside {
		t.Errorf("BeforeEvent() outside a batch read the battlefield once, want at each read")
	}

	g.world.Batch.Begin()
	kept := replacement.BeforeEvent((*replacementPort)(g))
	if replacement.BeforeEvent((*replacementPort)(g)) != kept {
		t.Errorf("BeforeEvent() in a batch read the battlefield again, want it as first read")
	}
	g.world.End((*asks)(g))

	if g.world.Batch.Before() != nil {
		t.Errorf("the battlefield read before an event is kept after its batch closed")
	}
}

// TestAPermanentThatEnteredSinceTheBattlefieldWasReadKeepsItsOwnReplacement checks what a zone change reads of a permanent that entered after the battlefield was read
// before the event of its batch: its own replacement effects, as it is, the ones read before not having it (#277). No card makes such a batch.
func TestAPermanentThatEnteredSinceTheBattlefieldWasReadKeepsItsOwnReplacement(t *testing.T) {
	t.Parallel()

	g := mustCorpusGame(t, DefaultChooser{}, 2)
	g.world.Batch.Begin()
	replacement.BeforeEvent((*replacementPort)(g))
	late := PutCardOntoBattlefield(g, 0, model.Permanent(model.CopiableValues{
		Name: "Fading Thing", Types: model.NewTypeSet(model.CardTypeEnchantment), Abilities: []model.Ability{model.ExileInsteadOfGraveyard()},
	}))

	rs := replacement.ForZoneChange((*replacementPort)(g), late, layers.ObjectState{Zone: model.ZoneGraveyard})

	g.world.End((*asks)(g))
	if len(rs) != 1 || rs[0].Source != late {
		t.Errorf("replacement effects of the zone change of the late permanent = %d, want its own", len(rs))
	}
}
