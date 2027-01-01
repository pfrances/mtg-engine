package model

// Chosen is what a permanent chose as it entered (607.2d, 614.12a), which its linked abilities read as its [Object.Chosen].
// The zero value is nothing chosen, which "the chosen" value of no ability matches (607.5a).
type Chosen struct {
	CreatureType string   // a creature type (205.3m); "" for none
	Color        Color    // one of the five colors (105.4); 0 for none
	Word         string   // an anchor word (614.12c); "" for none
	CardType     CardType // a card type (205.2a); 0 for none
}
