// Package pig is Pig, the old push-your-luck game with one die (rules: the English Wikipedia, "Pig (dice game)"). On
// a turn a player throws the die as often as they like and adds each number to the turn. A 1 loses the turn's
// points and ends the turn; holding writes them. The first to reach 100 wins. The engine is dicecore.Hold, the
// tablet player's rule is described at dicecore.HoldNow.
package pig

import (
	"gamespaper/games/dicecore"
	"gamespaper/kit"
)

// Set is Pig's set of the engine. Level 1 holds at 8, level 2 at 12, level 3 plays the exact rule (it holds
// at 20 unless the goal is near).
var Set = dicecore.Hold{ID: "pig", Title: "Pig",
	Blurb: "One die: throw on and add it up, but a 1 loses the turn. First to 100.",
	Dice:  1, Goals: []int{100, 50}, Level1: 8, Level2: 12}

// Def lists the game.
func Def() kit.Def { return dicecore.HoldDef(Set) }
