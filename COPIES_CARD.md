# Copies (707): card choice

Candidates, from Scryfall (`e:eoe o:copy`, then recent sets):

- Roving Actuator (EOE): "Void — When this creature enters, if a nonland permanent left the battlefield this turn or a spell was warped this turn, exile up to one target instant or sorcery card with mana value 2 or less from your graveyard. Copy it. You may cast the copy without paying its mana cost." Closes TODO(707.12), but the copy is a card copy that never reaches the battlefield: no layer 1, no 707.2 counters/status/attachments, no copy of a copy on a permanent. Needs void, which the engine lacks.
- Adagia, Windswept Bastion (EOE): "{3}{W}, {T}: Create a token that's a copy of target artifact or enchantment you control, except it's legendary. Activate only as a sorcery." Needs station and the token machinery.
- Omni-Changeling (ECL): "You may have this creature enter as a copy of any creature on the battlefield, except it has changeling." Needs changeling and convoke, neither in the engine.
- Dominion Saboteur (TRK): clone with "isn't legendary" and copying counters: two exceptions, one of them (counters) beyond the first case.

Choice: Chameleon, Master of Disguise (MSC), {3}{U}, Legendary Creature - Human Shapeshifter Villain 2/3.

> You may have Chameleon enter as a copy of a creature you control, except his name is Chameleon, Master of Disguise.
> Mayhem {2}{U} (You may cast this card from your graveyard for {2}{U} if you discarded it this turn. Timing rules still apply.)

Why: it is the smallest clone-on-enter permanent: one "as enters as a copy" replacement (614.1c, 707.5) with a single exception that modifies a characteristic (707.9b), on the existing replacement-on-move path. It reaches 707.2 (what is and isn't copied), 707.3, 707.8 and layer 1a with the dependency check. Mayhem is left as a TODO (the engine has no discard-from-graveyard cast permission this turn).
