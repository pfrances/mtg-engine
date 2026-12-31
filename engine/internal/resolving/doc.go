// Package resolving resolves the object on top of the stack once every player passes in succession (405.5, 608.1): a spell or ability follows its instructions (608.2),
// a permanent spell becomes a permanent (608.3), and one whose targets are all illegal now doesn't resolve (608.2b).
// It also tells whether a spell or ability can be countered (701.6a).
//
// It keeps whether one is resolving. It reads and writes the state the mechanics share ([world.State]), and asks for what is another's through [Asks].
package resolving
