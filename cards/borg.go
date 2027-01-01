package cards

import "mtg-engine/model"

func borgToken() model.Token {
	return model.CreatureToken(1, 1, 0, "Borg").Also(model.CardTypeArtifact)
}
