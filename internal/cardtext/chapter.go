package cardtext

// FinalChapter returns the final chapter number of an object with the abilities: the greatest number of its chapter abilities, 0 if it has none (715.2d).
func FinalChapter(abilities []Ability) int {
	final := 0
	for _, a := range abilities {
		if t, ok := a.Def.(*TriggeredDef); ok {
			final = max(final, t.Ability.Chapter())
		}
	}
	return final
}
