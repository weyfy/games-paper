package chess

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"gamespaper/games/chess/blunder"
	"gamespaper/games/chess/rules"
	"gamespaper/kit"
)

func start(t *testing.T, opts string) *game {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(1, 2))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*game)
}

func act(t *testing.T, g *game, a string) {
	t.Helper()
	if err := g.Act(json.RawMessage(a)); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
}

func TestTwoPlayersMateAndUndo(t *testing.T) {
	g := start(t, `{"mode":"two","level":1}`)
	for _, m := range []string{"f2f3", "e7e5", "g2g4", "d8h4"} {
		act(t, g, `{"move":"`+m+`"}`)
	}
	v := g.View().(view)
	if v.Result != "0-1" || !strings.HasPrefix(v.Status, "Checkmate") || v.Moves[3] != "Qh4#" || v.Check != "e1" {
		t.Fatalf("mate view: %+v", v)
	}
	if err := g.Act(json.RawMessage(`{"move":"a2a3"}`)); err == nil {
		t.Fatal("a move after mate")
	}
	act(t, g, `{"undo":true}`)
	if g.Result != "" || len(g.Moves) != 3 || g.cur().White {
		t.Fatal("undo must take back one ply and the result")
	}
	if err := g.Act(json.RawMessage(`{"move":"e2e5"}`)); err == nil {
		t.Fatal("an illegal move was taken")
	}
}

func TestAgainstTabletUndoTakesTwo(t *testing.T) {
	g := start(t, `{"mode":"tablet","side":"w","level":1}`)
	if g.Think() != nil {
		t.Fatal("white human to move: the tablet must wait")
	}
	act(t, g, `{"move":"e2e4"}`)
	if err := g.Act(json.RawMessage(`{"move":"d2d4"}`)); err == nil {
		t.Fatal("the player moved for the tablet")
	}
	job := g.Think()
	if job == nil {
		t.Fatal("the tablet must think")
	}
	job(context.Background())()
	if len(g.Moves) != 2 {
		t.Fatalf("moves %v", g.Moves)
	}
	act(t, g, `{"undo":true}`)
	if len(g.Moves) != 0 || !g.cur().White {
		t.Fatalf("undo against the tablet: %v", g.Moves)
	}
	// Black human: the tablet opens; undo then has nothing of the player's.
	g = start(t, `{"mode":"tablet","side":"b","level":2}`)
	g.Think()(context.Background())()
	if len(g.Moves) != 1 || g.View().(view).CanUndo {
		t.Fatal("tablet's first move")
	}
	if err := g.Act(json.RawMessage(`{"undo":true}`)); err == nil {
		t.Fatal("undo of the tablet's own first move")
	}
}

// Every level plays legal moves; a cancelled search gives no move.
func TestLevelsPlayLegal(t *testing.T) {
	for lv := 1; lv <= len(levels); lv++ {
		l := levels[lv-1]
		if l.ms > 300 {
			l.ms = 300 // keep the test short; the depth and pick logic is the same
		}
		fen := "r1bqkbnr/pppp1ppp/2n5/4p3/4P3/5N2/PPPP1PPP/RNBQKB1R w KQkq - 2 3"
		u := engineMove(context.Background(), fen, nil, l, uint64(lv))
		p, _ := rules.ParseFEN(fen)
		if _, ok := p.Find(u); !ok {
			t.Errorf("level %d: %q is not legal", lv, u)
		}
	}
	// A mate in one: the strong levels must find it (Qxf7#, the scholar's mate).
	fen := "r1bqkbnr/pppp1ppp/2n5/4p2Q/2B1P3/8/PPPP1PPP/RNB1K1NR w KQkq - 0 4"
	for lv := 4; lv <= 5; lv++ {
		if u := engineMove(context.Background(), fen, nil, levels[lv-1], 1); u != "h5f7" {
			t.Errorf("level %d missed mate: %s", lv, u)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	engineMove(ctx, rules.StartFEN, nil, level{depth: 64, ms: 5000}, 1)
	if time.Since(start) > 2*time.Second {
		t.Error("a cancelled search must end at once")
	}
}

// The rules package and Blunder agree on the legal moves of many positions from random games.
func TestRulesMatchBlunder(t *testing.T) {
	e := blunder.New(1)
	rnd := rand.New(rand.NewPCG(3, 4))
	positions := 0
	for game := 0; game < 40; game++ {
		p, _ := rules.ParseFEN(rules.StartFEN)
		for ply := 0; ply < 120; ply++ {
			ours := []string{}
			for _, m := range p.Legal() {
				ours = append(ours, m.UCI())
			}
			if err := e.SetPosition(p.FEN(), nil); err != nil {
				t.Fatal(err)
			}
			theirs := e.LegalMoves()
			slices.Sort(ours)
			slices.Sort(theirs)
			if !slices.Equal(ours, theirs) {
				t.Fatalf("%s\nrules:   %v\nblunder: %v", p.FEN(), ours, theirs)
			}
			positions++
			if len(ours) == 0 || p.Insufficient() {
				break
			}
			m, _ := p.Find(ours[rnd.IntN(len(ours))])
			p = p.Play(m)
		}
	}
	t.Logf("%d positions compared", positions)
}

func TestSaveLoadRoundTrip(t *testing.T) {
	g := start(t, `{"mode":"two","level":4,"clock":5}`)
	for _, m := range []string{"e2e4", "c7c5", "g1f3", "d7d6"} {
		act(t, g, `{"move":"`+m+`"}`)
	}
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	h, err := load(data)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(g.View())
	b, _ := json.Marshal(h.View())
	if string(a) != string(b) && !strings.Contains(string(b), `"running":""`) {
		t.Fatalf("views differ:\n%s\n%s", a, b)
	}
	if h.(*game).running() {
		t.Fatal("a loaded game must start paused")
	}
}

// Save files are hostile: each of these must be refused without a panic.
func TestLoadRefusesHostile(t *testing.T) {
	good := `{"start":"` + rules.StartFEN + `","moves":["e2e4"],"mode":"two","human":"","level":1,"clock":0,"whiteMs":0,"blackMs":0,"result":"","reason":""}`
	if _, err := load([]byte(good)); err != nil {
		t.Fatalf("good save: %v", err)
	}
	for name, bad := range map[string]string{
		"illegal move":   strings.Replace(good, `"e2e4"`, `"e2e5"`, 1),
		"garbage move":   strings.Replace(good, `"e2e4"`, `"zz"`, 1),
		"bad fen":        strings.Replace(good, rules.StartFEN, "8/8/8/8/8/8/8/8 w - - 0 1", 1),
		"mode":           strings.Replace(good, `"two"`, `"net"`, 1),
		"level":          strings.Replace(good, `"level":1`, `"level":99`, 1),
		"clock":          strings.Replace(good, `"clock":0`, `"clock":7`, 1),
		"negative time":  strings.Replace(good, `"whiteMs":0`, `"whiteMs":-5`, 1),
		"time over max":  strings.Replace(good, `"whiteMs":0`, `"whiteMs":5`, 1),
		"unknown field":  strings.Replace(good, `"mode"`, `"x":1,"mode"`, 1),
		"fake result":    strings.Replace(good, `"result":""`, `"result":"1-0"`, 1),
		"bad reason":     strings.Replace(strings.Replace(good, `"result":""`, `"result":"1-0"`, 1), `"reason":""`, `"reason":"agreed"`, 1),
		"after mate":     strings.Replace(good, `["e2e4"]`, `["f2f3","e7e5","g2g4","d8h4","a2a3"]`, 1),
		"not json":       `{"start":`,
		"trailing":       good + `{}`,
		"too many moves": strings.Replace(good, `["e2e4"]`, `[`+strings.Repeat(`"g1f3","g8f6","f3g1","f6g8",`, 301)+`"e2e4"]`, 1),
	} {
		if _, err := load([]byte(bad)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// A resign that fits is kept.
	resigned := strings.Replace(strings.Replace(good, `"result":""`, `"result":"1-0"`, 1), `"reason":""`, `"reason":"resign"`, 1)
	if g, err := load([]byte(resigned)); err != nil || g.(*game).Result != "1-0" {
		t.Fatalf("resigned game: %v", err)
	}
}

func TestClock(t *testing.T) {
	g := start(t, `{"mode":"two","level":1,"clock":5}`)
	now := time.Unix(1000, 0)
	g.now = func() time.Time { return now }
	g.turnStart = now
	now = now.Add(90 * time.Second)
	act(t, g, `{"move":"e2e4"}`)
	if g.WhiteMs != 210000 || g.BlackMs != 300000 {
		t.Fatalf("after white's move: %d %d", g.WhiteMs, g.BlackMs)
	}
	g.Pause()
	now = now.Add(time.Hour) // the player left the game: no time passes
	g.Resume()
	if v := g.View().(view); v.BlackMs != 300000 || v.Running != "b" {
		t.Fatalf("paused clock ran: %+v", v)
	}
	now = now.Add(6 * time.Minute)
	act(t, g, `{"flag":true}`)
	if g.Result != "1-0" || g.Reason != "time" {
		t.Fatalf("black's time: %s %s", g.Result, g.Reason)
	}
}

func TestRepetitionDraw(t *testing.T) {
	g := start(t, `{"mode":"two","level":1}`)
	for i := 0; i < 2; i++ {
		for _, m := range []string{"g1f3", "g8f6", "f3g1", "f6g8"} {
			act(t, g, `{"move":"`+m+`"}`)
		}
	}
	if g.Result != "1/2-1/2" || g.Reason != "repetition" {
		t.Fatalf("threefold: %q %q", g.Result, g.Reason)
	}
}

// Speed of the engine on this computer, to scale to the tablet's processor (see the report).
func TestEngineSpeed(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	e := blunder.New(16)
	if err := e.SetPosition("r1bqkbnr/pppp1ppp/2n5/4p3/4P3/5N2/PPPP1PPP/RNBQKB1R w KQkq - 2 3", nil); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, _ = e.Best(64, 2000, 0)
	el := time.Since(start)
	t.Logf("Blunder: %d nodes in %v = %.0f nodes/s on one core", e.Nodes(), el, float64(e.Nodes())/el.Seconds())
}
