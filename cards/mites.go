package cards

import "mtg-engine/model"

// phyrexianMiteToken is a "1/1 colorless Phyrexian Mite artifact creature token with toxic 1 and "This token can't block."".
func phyrexianMiteToken() model.Token {
	return model.CreatureToken(1, 1, 0, phyrexian, "Mite").Also(model.CardTypeArtifact).WithAbilities("",
		model.Toxic(1),
		cantBlock(),
	)
}
