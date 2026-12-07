package clock

import (
	"encoding/json"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/solo"
	"gamespaper/kit/solo/solotest"
)

func TestDeal(t *testing.T) {
	k, _ := make_(1)
	tb := Spec.DealOf(k, 1)
	if err := solo.CheckTable(k, &tb); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 13; i++ {
		if len(tb.P[i].C) != 4 || tb.P[i].D != 4 {
			t.Fatal("bad deal")
		}
	}
}

// One deal in thirteen comes out: over many deals, the share is near 1/13, and each game ends by itself.
func TestOdds(t *testing.T) {
	k, _ := make_(1)
	won := 0
	const n = 2600
	for d := 1; d <= n; d++ {
		tb := Spec.DealOf(k, d)
		for range 60 {
			ms := k.Moves(&tb, nil)
			if len(ms) == 0 {
				break
			}
			k.Apply(&tb, ms[0])
		}
		if k.Won(&tb) {
			won++
		}
		// The end comes with the fourth king.
		if len(tb.P[u0+12].C) != 4 {
			t.Fatalf("deal %d ended before the fourth king", d)
		}
	}
	if won < n/13-60 || won > n/13+60 {
		t.Fatalf("%d of %d won", won, n)
	}
}

func TestRules(t *testing.T) {
	g, _ := Spec.Def().New(json.RawMessage(`{"deal":12}`), kit.Rand(1, 1))
	solotest.Refused(t, g, `{"from":"h","to":"u0"}`) // nothing in hand yet
	solotest.Must(t, g, `{"deal":true}`)             // turn the middle pile's top card
	solotest.Refused(t, g, `{"deal":true}`)
	v := solotest.View(t, g)
	c := v.Piles[hand].Cards[0]
	right := "u" + itoa(solo.Rank(c)-1)
	wrong := "u" + itoa(solo.Rank(c)%13)
	solotest.Refused(t, g, `{"from":"h","to":"`+wrong+`"}`)
	solotest.Must(t, g, `{"from":"h","to":"`+right+`"}`)
	// Play all runs to the end, won or lost.
	solotest.Must(t, g, `{"finish":true}`)
	if v := solotest.View(t, g); !v.Over && !v.Won {
		t.Fatalf("play all did not end the game: %+v", v)
	}
	solotest.Refused(t, g, `{"finish":true}`)
}

func itoa(i int) string {
	if i < 10 {
		return string(rune('0' + i))
	}
	return "1" + string(rune('0'+i-10))
}

func TestPlay(t *testing.T) {
	won, moves := solotest.Play(t, Spec, `{}`, 6, 80)
	t.Logf("%d won, %d moves", won, moves)
}

func TestSave(t *testing.T) {
	g, _ := Spec.Def().New(json.RawMessage(`{"deal":3}`), kit.Rand(1, 1))
	solotest.Must(t, g, `{"deal":true}`)
	b, _ := g.Save()
	solotest.Hostile(t, Spec, string(b))
	if _, err := Spec.Def().Load(b); err != nil {
		t.Fatal(err)
	}
}
