package conquest

// The battle rule (rules.md, "Battle"): every die that shows 4, 5 or 6 is a hit, and each hit takes one army from
// the other side. The attacker throws 1 to 3 dice and keeps one army at home; the defence throws as many dice as
// the attacker, but at most 2 and at most its armies. When the defence loses its last army, its own hits do not
// count, and the attack dice move into the region.

// HitFrom is the lowest face that hits.
const HitFrom = 4

// MaxAttack and MaxDefence are the most dice of each side.
const (
	MaxAttack  = 3
	MaxDefence = 2
)

// defenceDice is the number of dice the defence throws against n attack dice with d armies.
func defenceDice(n, d int) int { return min(n, d, MaxDefence) }

func hits(dice []int) int {
	h := 0
	for _, x := range dice {
		if x >= HitFrom {
			h++
		}
	}
	return h
}

// outcome is the result of one throw: the armies each side loses, and whether the region falls. defArmies is
// what the defence holds before the throw.
func outcome(att, def []int, defArmies int) (attLoss, defLoss int, taken bool) {
	defLoss = min(hits(att), defArmies)
	if defLoss == defArmies {
		return 0, defLoss, true
	}
	return hits(def), defLoss, false
}

// winTable[x][y]: the chance that x armies free to attack (the region holds x+1) take a region of y armies when
// they throw the most dice each time until the region falls or no army is free. Filled once at the start.
const winMax = 40

var winTable [winMax + 1][winMax + 1]float64

// binom[n][k]: the chance of k hits with n dice (each hits with 1/2).
var binom [MaxAttack + 1][MaxAttack + 1]float64

func init() {
	for n := 0; n <= MaxAttack; n++ {
		for k := 0; k <= n; k++ {
			c := 1.0
			for i := 0; i < k; i++ {
				c = c * float64(n-i) / float64(i+1)
			}
			binom[n][k] = c / float64(int(1)<<n)
		}
	}
	for x := 0; x <= winMax; x++ {
		for y := 0; y <= winMax; y++ {
			switch {
			case y == 0:
				winTable[x][y] = 1
				continue
			case x == 0:
				continue
			}
			n := min(x, MaxAttack)
			d := defenceDice(n, y)
			// A throw without a hit on either side leaves the same battle: p = rest + still·p.
			p, still := 0.0, binom[n][0]*binom[d][0]
			for ha := 0; ha <= n; ha++ {
				for hd := 0; hd <= d; hd++ {
					w := binom[n][ha] * binom[d][hd]
					switch {
					case ha >= y:
						p += w
					case ha == 0 && hd == 0:
					default:
						p += w * winTable[max(0, x-hd)][y-ha]
					}
				}
			}
			winTable[x][y] = p / (1 - still)
		}
	}
}

// winChance is the chance that a region of a armies takes a region of d armies (a capped table read).
func winChance(a, d int) float64 {
	return winTable[min(max(a-1, 0), winMax)][min(max(d, 0), winMax)]
}
