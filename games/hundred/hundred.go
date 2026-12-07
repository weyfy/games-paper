// Package hundred is Hundred, Pig with two dice: the variant "Two-Dice Pig" of the Pig article of the English
// Wikipedia (its root is the one-die Pig). A throw without a 1 adds both dice to the turn; a single 1
// loses the turn's points; two 1s lose the player's whole score. Doubles are not special. The first to reach
// 100 wins. A sibling with the same name in old German game booklets multiplies doubles and has no choice to
// hold; this game keeps the choice. The engine is dicecore.Hold, the tablet's rule is at dicecore.HoldNow.
package hundred

import (
	"gamespaper/games/dicecore"
	"gamespaper/kit"
)

// Set is Hundred's set of the engine. Level 1 holds at 6, level 2 at 10, level 3 plays the exact rule.
var Set = dicecore.Hold{ID: "hundred", Title: "Hundred",
	Blurb: "Two dice: a 1 loses the turn, two 1s lose all you have. First to 100.",
	Dice:  2, Goals: []int{100, 50}, Level1: 6, Level2: 10}

// Def lists the game.
func Def() kit.Def { return dicecore.HoldDef(Set) }
