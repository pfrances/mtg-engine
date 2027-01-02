package model

// Miracle returns "miracle [cost]" (702.94a): "You may reveal this card from your hand as you draw it if it's the first card you've drawn this turn."
// The engine offers it as the card is drawn; the triggered ability linked to it is [MiracleTriggering].
func Miracle(cost ManaCost) ParameterizedKeyword {
	return ParameterizedKeyword{Keyword: KeywordMiracle, Cost: cost}
}

// MiracleTriggering returns the triggered ability linked to miracle having triggered, as its owner revealed the card (702.94a, 603.11):
// when you reveal this card this way, you may cast it by paying the cost rather than its mana cost.
func MiracleTriggering(card ObjectID, cost ManaCost) ReflexiveTriggering {
	effect := Do(func(ctx Ctx) {
		ctx.MayCastFor(card, alternative(AlternativeCostKindMiracle, Cost{Mana: cost}))
	})
	return ReflexiveTriggering{"When you reveal this card for its miracle", &Triggering{effect: &effect, sample: &effect, keepsSourceRevealed: true}}
}
