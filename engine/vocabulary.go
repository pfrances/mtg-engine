package engine

import (
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// The vocabulary that moved to model, under the names the engine and its tests know it by until they use model themselves.

type (
	CardID         = model.CardID
	ObjectID       = model.ObjectID
	PlayerID       = model.PlayerID
	zone           = model.Zone
	Step           = model.Step
	Color          = model.Color
	Mana           = model.Mana
	ManaCost       = model.ManaCost
	CardType       = model.CardType
	TypeSet        = model.TypeSet
	Supertype      = model.Supertype
	SupertypeSet   = model.SupertypeSet
	Keyword        = model.Keyword
	KeywordSet     = model.KeywordSet
	Restriction    = model.Restriction
	RestrictionSet = model.RestrictionSet
	CounterKind    = model.CounterKind
	Target         = model.Target
	TargetKind     = model.TargetKind
	TargetSpec     = model.TargetSpec
	ObjectFilter   = model.ObjectFilter
	Format         = model.Format
)

const (
	zoneLibrary                 = model.ZoneLibrary
	zoneHand                    = model.ZoneHand
	zoneBattlefield             = model.ZoneBattlefield
	zoneGraveyard               = model.ZoneGraveyard
	zoneStack                   = model.ZoneStack
	zoneExile                   = model.ZoneExile
	zoneCommand                 = model.ZoneCommand
	zoneNone                    = objects.ZoneNone
	zonePhasedOut               = objects.ZonePhasedOut
	StepUntap                   = model.StepUntap
	StepUpkeep                  = model.StepUpkeep
	StepDraw                    = model.StepDraw
	StepPrecombatMain           = model.StepPrecombatMain
	StepBeginningOfCombat       = model.StepBeginningOfCombat
	StepDeclareAttackers        = model.StepDeclareAttackers
	StepDeclareBlockers         = model.StepDeclareBlockers
	StepCombatDamage            = model.StepCombatDamage
	StepEndOfCombat             = model.StepEndOfCombat
	StepPostcombatMain          = model.StepPostcombatMain
	StepEnd                     = model.StepEnd
	StepCleanup                 = model.StepCleanup
	ColorWhite                  = model.ColorWhite
	ColorBlue                   = model.ColorBlue
	ColorBlack                  = model.ColorBlack
	ColorRed                    = model.ColorRed
	ColorGreen                  = model.ColorGreen
	ColorColorless              = model.ColorColorless
	CardTypeArtifact            = model.CardTypeArtifact
	CardTypeBattle              = model.CardTypeBattle
	CardTypeCreature            = model.CardTypeCreature
	CardTypeEnchantment         = model.CardTypeEnchantment
	CardTypeInstant             = model.CardTypeInstant
	CardTypeKindred             = model.CardTypeKindred
	CardTypeLand                = model.CardTypeLand
	CardTypePlaneswalker        = model.CardTypePlaneswalker
	CardTypeSorcery             = model.CardTypeSorcery
	SupertypeBasic              = model.SupertypeBasic
	SupertypeLegendary          = model.SupertypeLegendary
	SupertypeSnow               = model.SupertypeSnow
	SupertypeWorld              = model.SupertypeWorld
	KeywordInfect               = model.KeywordInfect
	KeywordFlying               = model.KeywordFlying
	KeywordReach                = model.KeywordReach
	KeywordVigilance            = model.KeywordVigilance
	KeywordDeathtouch           = model.KeywordDeathtouch
	KeywordLifelink             = model.KeywordLifelink
	KeywordHaste                = model.KeywordHaste
	KeywordFirstStrike          = model.KeywordFirstStrike
	KeywordDoubleStrike         = model.KeywordDoubleStrike
	KeywordTrample              = model.KeywordTrample
	KeywordMenace               = model.KeywordMenace
	KeywordHexproof             = model.KeywordHexproof
	KeywordHexproofFrom         = model.KeywordHexproofFrom
	KeywordToxic                = model.KeywordToxic
	KeywordWard                 = model.KeywordWard
	KeywordShadow               = model.KeywordShadow
	KeywordShroud               = model.KeywordShroud
	KeywordIndestructible       = model.KeywordIndestructible
	KeywordCompleated           = model.KeywordCompleated
	CounterKindMinusOneMinusOne = model.CounterKindMinusOneMinusOne
	CounterKindPoison           = model.CounterKindPoison
	CounterKindPlusOnePlusOne   = model.CounterKindPlusOnePlusOne
	CounterKindCharge           = model.CounterKindCharge
	CounterKindFlying           = model.CounterKindFlying
	CounterKindFirstStrike      = model.CounterKindFirstStrike
	CounterKindDoubleStrike     = model.CounterKindDoubleStrike
	CounterKindDeathtouch       = model.CounterKindDeathtouch
	CounterKindHaste            = model.CounterKindHaste
	CounterKindHexproof         = model.CounterKindHexproof
	CounterKindIndestructible   = model.CounterKindIndestructible
	CounterKindLifelink         = model.CounterKindLifelink
	CounterKindMenace           = model.CounterKindMenace
	CounterKindReach            = model.CounterKindReach
	CounterKindTrample          = model.CounterKindTrample
	CounterKindVigilance        = model.CounterKindVigilance
	CounterKindLoyalty          = model.CounterKindLoyalty
	CounterKindSlime            = model.CounterKindSlime
	TargetKindPermanent         = model.TargetKindPermanent
	TargetKindSpell             = model.TargetKindSpell
	TargetKindPlayer            = model.TargetKindPlayer
	FormatNoCommander           = model.FormatNoCommander
	FormatCommander             = model.FormatCommander
	FormatBrawl                 = model.FormatBrawl
)

// NewTypeSet is [model.NewTypeSet].
func NewTypeSet(types ...CardType) TypeSet { return model.NewTypeSet(types...) }

// NewSupertypeSet is [model.NewSupertypeSet].
func NewSupertypeSet(supertypes ...Supertype) SupertypeSet {
	return model.NewSupertypeSet(supertypes...)
}

// NewKeywordSet is [model.NewKeywordSet].
func NewKeywordSet(keywords ...Keyword) KeywordSet { return model.NewKeywordSet(keywords...) }

// NewRestrictionSet is [model.NewRestrictionSet].
func NewRestrictionSet(restrictions ...Restriction) RestrictionSet {
	return model.NewRestrictionSet(restrictions...)
}

// TargetObject is [model.TargetObject].
func TargetObject(id ObjectID) Target { return model.TargetObject(id) }

// TargetPlayer is [model.TargetPlayer].
func TargetPlayer(p PlayerID) Target { return model.TargetPlayer(p) }
