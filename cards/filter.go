package cards

import (
	"slices"

	"mtg-engine/model"
)

// What several cards say of objects and of spells being cast.

func this() model.ObjectFilter { return model.ObjectFilter{This: true} }

func creature() model.ObjectFilter {
	return model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
}

// blackCreature is "black creature".
func blackCreature() model.ObjectFilter {
	f := creature()
	f.Colors = model.NewColors(black)
	return f
}

// diedThisTurn is what the filter says that was put into a graveyard from the battlefield this turn (700.4).
func diedThisTurn(f model.ObjectFilter) model.ObjectFilter {
	return where(f, func(v model.View, o model.Object) bool { return v.DiedThisTurn(o.ID) })
}

func creatureOrPlaneswalker() model.ObjectFilter {
	return model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature, model.CardTypePlaneswalker)}
}

// noncreature is "noncreature".
func noncreature() model.ObjectFilter {
	return model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeCreature)}
}

func land() model.ObjectFilter {
	return model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)}
}

// landOfType is a land with the land type, "a Swamp" (305.6).
func landOfType(subtype string) model.ObjectFilter {
	f := land()
	f.Subtypes = model.ListOf(subtype)
	return f
}

func creatureYouControl() model.ObjectFilter { return youControl(creature()) }

// thisOr is "this [permanent] or [what the filter says]".
func thisOr(f model.ObjectFilter) model.ObjectFilter {
	return where(model.ObjectFilter{}, func(v model.View, o model.Object) bool { return o.ID == v.Source() || f.Matches(v, o) })
}

// permanentCard is what the filter says of a card, that is a permanent card (110.4a).
func permanentCard(f model.ObjectFilter) model.ObjectFilter {
	return where(f, func(_ model.View, o model.Object) bool { return o.Types.IsPermanent() })
}

// enchantment is "enchantment".
func enchantment() model.ObjectFilter {
	return model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeEnchantment)}
}

// withToughnessAtLeast is "[what matches] with toughness n or greater".
func withToughnessAtLeast(f model.ObjectFilter, n int) model.ObjectFilter {
	return where(f, func(_ model.View, o model.Object) bool { return o.Toughness >= n })
}

// withPowerAtLeast is "[what matches] with power n or greater".
func withPowerAtLeast(f model.ObjectFilter, n int) model.ObjectFilter {
	return where(f, func(_ model.View, o model.Object) bool { return o.Power >= n })
}

// withManaValue is "[what matches] with mana value [in values]": "3 or less", "4 or greater".
func withManaValue(f model.ObjectFilter, values model.Numbers) model.ObjectFilter {
	f.ManaValue = values
	return f
}

// artifactCreature is "artifact creature": a creature that is an artifact too.
func artifactCreature() model.ObjectFilter {
	return where(creature(), func(_ model.View, o model.Object) bool { return o.Types.Has(model.CardTypeArtifact) })
}

// artifactCreatureYouControl is "artifact creature you control".
func artifactCreatureYouControl() model.ObjectFilter { return youControl(artifactCreature()) }

// commanderYouControl is "a commander you control" (903.3).
func commanderYouControl() model.ObjectFilter {
	return youControl(commander())
}

// commander is "commander" (903.3); "your commander" is one you own, whoever controls it.
func commander() model.ObjectFilter {
	return where(model.ObjectFilter{}, func(_ model.View, o model.Object) bool { return o.Commander })
}

// attackingCreature is "attacking creature".
func attackingCreature() model.ObjectFilter {
	f := creature()
	f.Attacking = true
	return f
}

// youControl is what the filter says, "you control".
func youControl(f model.ObjectFilter) model.ObjectFilter {
	f.Controller = model.You()
	return f
}

// another is "another" and what the filter says.
func another(f model.ObjectFilter) model.ObjectFilter {
	f.Another = true
	return f
}

// anOpponentControls is what the filter says, "an opponent controls".
func anOpponentControls(f model.ObjectFilter) model.ObjectFilter {
	f.Controller = model.AnOpponent()
	return f
}

// nontoken is "nontoken" and what the filter says.
func nontoken(f model.ObjectFilter) model.ObjectFilter {
	f.Nontoken = true
	return f
}

// token is "token" and what the filter says (111.1).
func token(f model.ObjectFilter) model.ObjectFilter {
	f.Token = true
	return f
}

// nonAngel is "non-Angel" and what the filter says.
func nonAngel(f model.ObjectFilter) model.ObjectFilter {
	f.ExcludedSubtypes = model.ListOf(subtypeAngel)
	return f
}

// nonZombie is "non-Zombie" and what the filter says.
func nonZombie(f model.ObjectFilter) model.ObjectFilter {
	f.ExcludedSubtypes = model.ListOf(subtypeZombie)
	return f
}

// nonartifact is "nonartifact" and what the filter says.
func nonartifact(f model.ObjectFilter) model.ObjectFilter {
	f.ExcludedTypes = model.NewTypeSet(model.CardTypeArtifact)
	return f
}

// youOwn is what the filter says, "you own" (108.3).
func youOwn(f model.ObjectFilter) model.ObjectFilter {
	return where(f, func(v model.View, o model.Object) bool { return o.Owner == v.You() })
}

// ownedByAnOpponent is what the filter says of a card "from an opponent's graveyard" (400.3).
func ownedByAnOpponent(f model.ObjectFilter) model.ObjectFilter {
	return where(f, func(v model.View, o model.Object) bool { return slices.Contains(v.Opponents(), o.Owner) })
}

// withDeathtouch is what the filter says, "with deathtouch".
func withDeathtouch(f model.ObjectFilter) model.ObjectFilter {
	f.Keywords |= model.NewKeywordSet(model.KeywordDeathtouch)
	return f
}

// withToxic is what the filter says, "with toxic" (702.164, 702.1d).
func withToxic(f model.ObjectFilter) model.ObjectFilter {
	f.Keywords |= model.NewKeywordSet(model.KeywordToxic)
	return f
}

// youDontControl is what the filter says, "you don't control".
func youDontControl(f model.ObjectFilter) model.ObjectFilter { return anOpponentControls(f) }

// nonland is "nonland".
func nonland() model.ObjectFilter {
	return model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeLand)}
}

// controlledBy is what the filter says, "that player controls".
func controlledBy(p model.PlayerID, f model.ObjectFilter) model.ObjectFilter {
	f.Controller = model.ThatPlayer(p)
	return f
}

// among is what the filter says, "of those": one of the objects.
func among(f model.ObjectFilter, those []model.ObjectID) model.ObjectFilter {
	return where(f, func(_ model.View, o model.Object) bool { return slices.Contains(those, o.ID) })
}

// where is what the filter says, and the condition.
func where(f model.ObjectFilter, condition func(model.View, model.Object) bool) model.ObjectFilter {
	said := f.Where
	f.Where = func(v model.View, o model.Object) bool { return (said == nil || said(v, o)) && condition(v, o) }
	return f
}

func artifactOrCreature() model.ObjectFilter {
	return model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature)}
}

func artifactOrEnchantment() model.ObjectFilter {
	return model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeEnchantment)}
}

// aCreatureYouControlOrAWarpedCardYouOwn is "a creature you control or a warped creature card you own in exile" (702.185b).
func aCreatureYouControlOrAWarpedCardYouOwn() model.ObjectFilter {
	return where(creature(), func(v model.View, o model.Object) bool {
		switch o.Zone {
		case model.ZoneBattlefield:
			return o.Controller == v.You()
		case model.ZoneExile:
			return o.Warped && o.Owner == v.You()
		case model.ZoneLibrary, model.ZoneHand, model.ZoneGraveyard, model.ZoneStack, model.ZoneCommand:
			return false
		}
		return false
	})
}

// basicLand is "basic land".
func basicLand() model.ObjectFilter {
	f := land()
	f.Supertypes = model.NewSupertypeSet(model.SupertypeBasic)
	return f
}

// creatureOrSpacecraft is "creature or Spacecraft".
func creatureOrSpacecraft() model.ObjectFilter {
	return where(model.ObjectFilter{}, func(_ model.View, o model.Object) bool {
		return o.Types.Has(model.CardTypeCreature) || o.Subtypes.Has("Spacecraft")
	})
}

// artifact is "artifact".
func artifact() model.ObjectFilter {
	return model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact)}
}

// duringYourTurn is "during your turn" (102.1), as the source of the ability that asks sees the game.
func duringYourTurn(v model.View) bool { return v.ActivePlayer() == v.You() }

// sourceUntapped is "this permanent is untapped".
func sourceUntapped(v model.View) bool { return !v.Object(v.Source()).Tapped }

// youControlThis is "you control [this permanent]", as the source of the ability that asks sees the game.
func youControlThis(v model.View) bool {
	return len(v.Permanents(youControl(this()))) > 0
}

// yourOpponentCasts is "[a spell] your opponents cast".
func yourOpponentCasts(v model.View, c model.Casting) bool {
	return model.AnOpponent().Matches(v, c.Player)
}

// youCast is "[a spell] you cast".
func youCast(v model.View, c model.Casting) bool { return c.Player == v.You() }

// youCastSpellOf is "[subtype] spells you cast".
func youCastSpellOf(subtype string) func(model.View, model.Casting) bool {
	return func(v model.View, c model.Casting) bool { return youCast(v, c) && c.Spell.Subtypes.Has(subtype) }
}

// creatureSpellYouCast is "[color] creature spells you cast".
func creatureSpellYouCast(color model.Color) func(model.View, model.Casting) bool {
	return func(v model.View, c model.Casting) bool {
		return youCast(v, c) && c.Spell.Types.Has(model.CardTypeCreature) && c.Spell.Colors.Has(color)
	}
}

// always says an action can be taken whatever the game, for a "Do this only once each turn" (603.2h).
func always(model.View) bool { return true }

// noncreatureSpell is "noncreature spells".
func noncreatureSpell(_ model.View, c model.Casting) bool {
	return !c.Spell.Types.Has(model.CardTypeCreature)
}

// protectionFromColor is "protection from [color]" (702.16a).
func protectionFromColor(c model.Color) model.ParameterizedKeyword {
	return model.ProtectionFrom(model.ObjectFilter{Colors: model.NewColors(c)})
}

// historic reports whether the object is historic: an artifact, legendary or a Saga (700.6).
func historic(o model.Object) bool {
	return o.Types.Has(model.CardTypeArtifact) || o.Supertypes.Has(model.SupertypeLegendary) || o.Subtypes.Has(model.SubtypeSaga)
}

// klingonOrWarrior is what the filter says, that is a Klingon or a Warrior.
func klingonOrWarrior(f model.ObjectFilter) model.ObjectFilter {
	return where(f, func(_ model.View, o model.Object) bool { return isKlingonOrWarrior(o) })
}

// isKlingonOrWarrior reports whether the object has either creature type.
func isKlingonOrWarrior(o model.Object) bool {
	return o.Subtypes.Has("Klingon") || o.Subtypes.Has(warrior)
}

// tapped is "tapped" and what the filter says (110.5).
func tapped(f model.ObjectFilter) model.ObjectFilter {
	f.Tapped = true
	return f
}

// withTheGreatestPowerAmongTheirs is what the filter says, "with the greatest power among [those] they control".
func withTheGreatestPowerAmongTheirs(f model.ObjectFilter) model.ObjectFilter {
	return where(f, func(v model.View, o model.Object) bool {
		theirs := where(f, func(_ model.View, other model.Object) bool { return other.Controller == o.Controller })
		return !slices.ContainsFunc(v.Permanents(theirs), func(id model.ObjectID) bool { return v.Object(id).Power > o.Power })
	})
}
