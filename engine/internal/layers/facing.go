package layers

import (
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Facing is the face-up or face-down status of an object (110.5, 406.3): face up, or face down, by what turned it face down. It is a status, not a characteristic (110.5a).
type Facing uint8

const (
	FaceUp         Facing = iota // the zero value: its own characteristics
	ExiledFaceDown               // a card exiled face down, which has no characteristics (406.3a)
	Manifested                   // a manifested permanent, a 2/2 creature (701.40a, 708.2a)
	CastWithMorph                // a spell or permanent cast face down with morph, a 2/2 creature (702.37c, 708.4)
)

// DownFace returns the face an object so turned has instead of its own, and reports whether it is face down.
func (f Facing) DownFace() (*cardtext.Face, bool) {
	switch f {
	case ExiledFaceDown:
		return &noCharacteristics, true
	case Manifested, CastWithMorph:
		return &nameless, true
	case FaceUp:
	}
	return nil, false
}

// noCharacteristics is the face of a card exiled face down (406.3a), and nameless that of a face-down spell or permanent with no other characteristics listed for it (708.2a):
// no name, mana cost, text or subtypes. They are read-only.
var (
	noCharacteristics cardtext.Face //nolint:gochecknoglobals // read-only, shared by every face-down card
	//nolint:gochecknoglobals // read-only, shared by every face-down spell and permanent
	nameless = cardtext.Face{Types: model.NewTypeSet(model.CardTypeCreature), Power: 2, Toughness: 2}
)

// turnFaceDown is layer 1b: an object that is face down has the characteristics of the face its status gives it (613.2b, 708.2), whatever it copies (708.10).
func turnFaceDown(table []Row) {
	for i := range table {
		if face, down := table[i].State.Facing.DownFace(); down {
			*table[i].Characteristics = ValuesAs(face, MVOwn)
		}
	}
}
