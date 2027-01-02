package model

// Purpose is what a choice is for: what is done with what is chosen, or with the rest of it. It is what tells the choice of a creature that gets +1/+1 counters
// from that of one to sacrifice. The rules have no word for it: they have players read the text. Its zero value is a purpose the text doesn't say in those terms.
type Purpose struct {
	Action Action
	// Counter is the kind of counters, for an action on counters of one kind.
	Counter CounterKind
}

// Action is what is done with what is chosen: a keyword action (701), or another thing the rules have a spell or ability do.
type Action int

const (
	// ActionTarget is choosing targets as a spell or ability is put on the stack (115.1).
	ActionTarget Action = iota + 1
	// ActionChooseMode is choosing modes as a spell or ability is put on the stack (700.2).
	ActionChooseMode
	// ActionAssignDamage is an attacking creature assigning combat damage (510.1c), each option chosen being assigned 1.
	ActionAssignDamage
	// ActionAttach is choosing what an Aura entering the battlefield enchants, other than by resolving, without targeting it (303.4f), or what an effect attaches an Aura to without targeting it.
	ActionAttach
	// ActionDraw is drawing cards (121.1).
	ActionDraw
	// ActionExile is exiling (406.2).
	ActionExile
	// ActionOrderTriggers is putting triggered abilities on the stack in an order (603.3b), the first one first.
	ActionOrderTriggers
	// ActionPayLife is paying life (119.4).
	ActionPayLife
	// ActionPayMana is whether and how to pay mana: paying a cost an effect asks for as it resolves (118.12a), with an option of choices.OptionKindDo,
	// spending mana on the generic part of a cost (107.4b, 601.2h), and choosing how much of any amount of mana to pay, with options of choices.OptionKindNumber (118.12).
	ActionPayMana
	// ActionProliferate is proliferating (701.34a).
	ActionProliferate
	// ActionPutCounters is putting counters on an object or giving a player some (122.6). It also asks how many lore counters a Saga with read ahead enters with (702.155b):
	// the options are choices.OptionKindNumber, as [ActionChooseX]'s.
	ActionPutCounters
	// ActionPutOntoBattlefield is putting cards onto the battlefield (403.3).
	ActionPutOntoBattlefield
	// ActionRemoveCounters is removing counters from an object or a player (122.1).
	ActionRemoveCounters
	// ActionReturnToCommandZone is putting a commander into the command zone (903.9a), or into it instead of its owner's hand or library (903.9b).
	ActionReturnToCommandZone
	// ActionReturnToHand is returning objects to their owners' hands (402.1).
	ActionReturnToHand
	// ActionSacrifice is sacrificing permanents (701.21a).
	ActionSacrifice
	// ActionSearch is finding cards in a library (701.23a).
	ActionSearch
	// ActionCast is casting a spell as another spell or ability resolves (608.2g): which card, among several, whether to, the form it is cast in, the additional cost among those to choose and the optional costs paid (601.2b),
	// and, with priority too, the opponent promised a gift (702.174a).
	// Its modes, targets and additional cost are chosen as [ActionChooseMode], [ActionTarget] and [ActionSacrifice] or [ActionDiscard].
	ActionCast
	// ActionActivateMana is activating a mana ability to pay a cost (601.2g, 605.3): each option is one, an object and the index of its ability, with the color it adds if the
	// ability lets the player choose one, or the mana it adds if the ability adds it in any combination of colors. A choice of none is the player having activated all they want. They come in the order that has a player who takes the first
	// lose little for good: the mana abilities that can be taken back first, then those that deal damage or cost life, then sacrifices, and last those that would take their last life.
	ActionActivateMana
	// ActionCopy is choosing what a permanent enters as a copy of (707.5, 614.1c): none, if the effect says "you may" and the player declines.
	ActionCopy
	// ActionApplyReplacement is choosing the replacement effect to apply next to an event (616.1), among those that may be.
	ActionApplyReplacement
	// ActionKeepLegendary is choosing which of the legendary permanents with the same name a player controls stays on the battlefield (704.5j), the rest being put into their owners' graveyards.
	ActionKeepLegendary
	// ActionPayPhyrexian is announcing how a Phyrexian mana symbol of a cost is paid (107.4f, 601.2b, 602.2b), once for each symbol: the options are one mana of its color
	// and 2 life (a choices.OptionKindNumber of 2), both always, the one that can be paid first if only one can. Announcing what can't be paid makes the cast or activation illegal (601.2h).
	ActionPayPhyrexian
	// ActionScry is scrying (701.22a): the options are the cards looked at, and those chosen are put on the bottom of the library, the rest on top.
	ActionScry
	// ActionSurveil is surveilling (701.25a): the options are the cards looked at, and those chosen are put into the graveyard, the rest on top of the library.
	ActionSurveil
	// ActionChooseToPutOnTop is choosing the cards to put on top of a library (401.4), among those the player may: the options are the cards, any of them chosen, in no order.
	ActionChooseToPutOnTop
	// ActionPutOnTop is ordering cards that are put on top of a library, or at a position counted from its top (401.4, 401.7): the options are the cards, put in the order chosen,
	// the first one the highest.
	ActionPutOnTop
	// ActionPutOnBottom is ordering cards that are put on the bottom of a library (401.4): the options are the cards, put in the order chosen, the first one the highest.
	ActionPutOnBottom
	// ActionPutIntoHand is putting cards into a hand (402.1), as a card does with those it looked at.
	ActionPutIntoHand
	// ActionShuffle is whether a player shuffles their library when the text says they may (701.24a).
	ActionShuffle
	// ActionDiscard is discarding cards from a hand (701.9a), as a spell or ability has a player do, or as the active player does down to their maximum hand size (514.1):
	// the options are the cards of the hand that may be discarded, and those chosen are put into their owner's graveyard. The player discarding them is asked,
	// unless the effect has another player choose (701.9b).
	ActionDiscard
	// ActionMulligan is declaring whether to take a mulligan (103.5): the one option is doing so, and choosing none is keeping the hand.
	ActionMulligan
	// ActionChooseToPutOnBottom is choosing the cards to put on the bottom of a library (401.4), among those the player may, as a player does after their mulligans (103.5):
	// the options are the cards, as many chosen as the mulligans count, in no order. They are then ordered as [ActionPutOnBottom].
	ActionChooseToPutOnBottom
	// ActionOrderTimestamps is ordering the objects a player controls, or owns if they have no controller, that receive a timestamp at the same time (613.7m):
	// the options are the objects, which receive their timestamps in the order chosen, the first one the earliest.
	ActionOrderTimestamps
	// ActionPreventDamage is choosing which damage a prevention shield prevents (615.7), when damage from two or more sources is dealt at once to what it is around and
	// is more than what is left of it: each option is one damage, an object that is its source with a number that is its amount, and each damage chosen is 1 of it prevented,
	// so that the choice is as many as what is left of the shield, an option chosen no more times than its amount. It is made as the shield applies to a damage, of the amounts
	// the damage has then, and the first option is that damage. What is chosen of each damage that waits for the shield is prevented; one that waits for another effect first
	// is chosen among again as the shield applies to it.
	ActionPreventDamage
	// ActionChoosePlayer is the controller of a resolving spell or ability choosing the player who makes a choice required of one who has left the game (800.4g).
	ActionChoosePlayer
	// ActionChooseLibraryPosition is choosing where in a library a card is put (608.2d, 401.4): each option is a choices.OptionKindLibraryPosition.
	ActionChooseLibraryPosition
	// ActionPayHybrid is announcing which half of a hybrid mana symbol of a cost is paid (107.4e, 601.2b, 602.2b), once for each symbol: the options are one mana of each of its
	// two colors, both always, first the one whose mana can be paid with less that the game can't take back, one that can't be paid at all last, what else the cost names apart. Announcing what can't be paid makes the cast or activation illegal (601.2h).
	ActionPayHybrid
	// ActionChooseX is announcing the value of X as a spell is cast or an ability activated (107.3a, 601.2b), for an action engine.Game.Perform does: each option is a choices.OptionKindNumber.
	ActionChooseX
	// ActionChooseTimes is announcing how many times an optional cost paid any number of times, as multikicker, is paid as a spell is cast (702.33c, 601.2b),
	// for a spell a player casts by an action engine.Game.Perform does or is asked to cast: asked once for each such cost, which choices.Choice.Cost holds,
	// each option is a choices.OptionKindNumber.
	ActionChooseTimes
	// ActionAddMana is choosing the color, or type (106.1b), of mana a mana ability activated with priority adds, as it resolves (605.3b), for an action engine.Game.Perform does:
	// each option is a choices.OptionKindColor. It is asked once for the ability, and once for each mana of an ability that adds it in any combination of colors.
	ActionAddMana
	// ActionDivide is announcing how what a spell or ability divides among its targets is divided (601.2d), after its targets are chosen:
	// each option is a target, as for [ActionTarget], and each time one is chosen gives it 1; each must be chosen at least once.
	ActionDivide
	// ActionPutDiscardOnTop is whether a player puts a card they discard on top of their library instead of into their graveyard, as a replacement effect lets them (614.1a).
	ActionPutDiscardOnTop
	// ActionReveal is revealing a card (701.20a): a choice of none reveals nothing.
	ActionReveal
	// ActionPlayLand is whether a player plays a land as a spell or ability resolves (305.1), with an option of choices.OptionKindForm for each of its faces that is one (712.9).
	ActionPlayLand
	// ActionChooseAttacked is what a creature put onto the battlefield attacking attacks (508.4), with an option of choices.OptionKindPlayer for each opponent
	// and of choices.OptionKindObject for each of their planeswalkers.
	ActionChooseAttacked
	// ActionExplore is whether an exploring player puts the card they revealed into their graveyard (701.44a): the one option is that card, chosen if they do.
	ActionExplore
	// ActionConnive is choosing which of the permanents instructed to connive at once connives next (701.50c).
	ActionConnive
	// ActionChooseCreatureType is choosing the creature type a permanent enters with (614.1c, 205.3m), with an option of choices.OptionKindText for each type.
	ActionChooseCreatureType
	// ActionChooseColor is choosing a color as a permanent enters (607.2d, 105.4).
	ActionChooseColor
	// ActionFight is whether to have creatures fight each other (701.14), when a spell or ability says a player may.
	ActionFight
	// ActionChooseCardKind is choosing a kind of card, as "land or nonland", with an option of choices.OptionKindText for each.
	ActionChooseCardKind
	// ActionChooseAnchorWord is choosing an anchor word as a permanent enters (614.12c), with an option of choices.OptionKindText for each word.
	ActionChooseAnchorWord
	// ActionChooseCardType is choosing a card type as a permanent enters (614.1c, 205.2a), with an option of choices.OptionKindText for each type.
	ActionChooseCardType
	// ActionCreateTokenFor is choosing the players for each of whom you create a token, as myriad has you (702.116a), with an option of choices.OptionKindPlayer for each.
	ActionCreateTokenFor
	// ActionBeginOnBattlefield is a player choosing, once opening hands are kept, the cards of theirs they begin the game with on the battlefield (103.6, 103.6a):
	// the options are those that allow it, any of them chosen, put onto the battlefield one at a time in the order chosen.
	ActionBeginOnBattlefield
	// ActionImprovise is announcing an artifact to tap for a generic mana of a spell with improvise (702.126a, 601.2b): each option is a choices.OptionKindObject, first those that
	// add no mana, and one is chosen at a time, at least one while the cost isn't payable without.
	ActionImprovise
	// ActionConvoke is [ActionImprovise] for a spell with convoke (702.51a): each option's color is that of the mana its creature pays, none for a generic mana.
	ActionConvoke
	// ActionCallCoinFlip is calling a coin flip (705.2): the options are heads and tails, of choices.OptionKindText, numbered 0 and 1.
	ActionCallCoinFlip
)
