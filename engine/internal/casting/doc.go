// Package casting casts spells (601), and says which lands a player may play and from where (116.2a, 305.1).
//
// Whether, how and for what a player can cast a card is one pipeline (see model/castrules.go):
//
//  1. permissions ([Casting.permits]): the permission the player casts it through allows it, from the zone it is in, for the cost they chose,
//     with its mana value (601.3);
//  2. timing ([timing]): as a sorcery, or any time for an instant or a spell with flash, read off the spell (117.1a, 702.8a),
//     or as though it had flash, which a rule in force or the optional cost paid allows (601.3b-c);
//     TODO(#443): a rule in force is read before the modes, targets and X are chosen, where 601.3b considers the choices to come;
//  3. prohibitions ([forbiddingRules]): none applies (101.2, 601.3), for the values of X the permission allows too ([spellX], 601.3a);
//  4. cost ([Casting.costToCast]): 601.2f in its order, then what applies to the total cost;
//  5. payment ([Casting.payable]): what mana can pay it (609.4b).
//
// The sequence is the same when an effect has a player cast a spell as another resolves (608.2g, [castCtx.duringResolution]): the player needs no priority, stage 2 doesn't apply,
// and the turn gives no player priority after it (turn.Turn.GivePriority, which the engine calls); the permission is the one the instruction gives, and stages 3 to 5 apply as they do.
//
// A spellcast.Proposal is the choices the player makes as they cast: the way, with the form the card is cast in (a half, its Adventure, prototyped:
// the spell is evaluated as that form only, 601.3e), the permission, the additional cost chosen among the card's and the optional costs paid once. What they announce beyond it, X among it,
// is a spellcast.Announced (601.2b-d). The engine chooses none of them.
// [Casting.propose] checks the choices once made (601.2e). [Casting.canBegin] lists, for [Casting.Spells], what the player may begin to cast (601.3):
// every way, permission, additional cost and optional cost paid once there is, as there are few, with the values of X it may be cast with.
// The rules say the mana values they cover as data (model.Numbers) and the rest as filters, which don't read X: the engine solves for X (601.3a).
package casting
