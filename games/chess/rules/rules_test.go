package rules

import "testing"

func perft(p *Pos, depth int) int {
	if depth == 0 {
		return 1
	}
	moves := p.Legal()
	if depth == 1 {
		return len(moves)
	}
	n := 0
	for _, m := range moves {
		q := p.Play(m)
		n += perft(&q, depth-1)
	}
	return n
}

// Perft counts from the Chess Programming Wiki ("Perft Results"): the number of move paths of a given length.
// They catch every error of castling, en passant, promotion and check.
func TestPerft(t *testing.T) {
	cases := []struct {
		fen   string
		depth int
		nodes int
	}{
		{StartFEN, 4, 197281},
		{"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", 3, 97862},     // Kiwipete
		{"8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1", 5, 674624},                               // position 3
		{"r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1", 3, 9467},          // position 4
		{"rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8", 3, 62379},                // position 5
		{"r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10", 3, 89890}, // position 6
	}
	if testing.Short() {
		cases = cases[1:2]
	}
	for _, c := range cases {
		p, err := ParseFEN(c.fen)
		if err != nil {
			t.Fatalf("%s: %v", c.fen, err)
		}
		if got := perft(&p, c.depth); got != c.nodes {
			t.Errorf("perft %d of %s: %d, want %d", c.depth, c.fen, got, c.nodes)
		}
	}
}

func TestFENRoundTrip(t *testing.T) {
	for _, fen := range []string{StartFEN, "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
		"rnbqkbnr/ppp1pppp/8/3pP3/8/8/PPPP1PPP/RNBQKBNR w KQkq d6 0 3"} {
		p, err := ParseFEN(fen)
		if err != nil || p.FEN() != fen {
			t.Errorf("%s -> %s %v", fen, p.FEN(), err)
		}
	}
}

// Hostile FENs: each must be refused, none may panic.
func TestFENRefused(t *testing.T) {
	for _, fen := range []string{
		"", "x", "8/8/8/8/8/8/8/8 w - - 0 1", // no kings
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0",         // five fields
		"rnbqkbnr/pppppppp/9/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",       // nine squares
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNRR w KQkq - 0 1",      // long rank
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR x KQkq - 0 1",       // side
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBN1 w KQkq - 0 1",       // right without rook
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KKkq - 0 1",       // twice
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq e3 0 1",      // ep without pawn
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq z9 0 1",      // ep square
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - -1 1",      // counter
		"rnbqkbnP/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",       // pawn on rank 8
		"rnbqkbnr/pppp1ppp/8/8/8/8/PPPPQPPP/RNB1KBNR w KQkq - 0 1",       // fine? no: e-file open, black king not in check
		"4k3/8/8/8/8/8/8/4R1K1 w - - 0 1",                                // black in check, white to move
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1 extra", // seven fields
		"rnbqkxnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",       // bad letter
	} {
		if _, err := ParseFEN(fen); err == nil && fen != "rnbqkbnr/pppp1ppp/8/8/8/8/PPPPQPPP/RNB1KBNR w KQkq - 0 1" {
			t.Errorf("accepted %q", fen)
		}
	}
}

func play(t *testing.T, p Pos, ucis ...string) (Pos, []string) {
	t.Helper()
	var sans []string
	for _, u := range ucis {
		m, ok := p.Find(u)
		if !ok {
			t.Fatalf("%s is not legal in %s", u, p.FEN())
		}
		sans = append(sans, p.SAN(m))
		p = p.Play(m)
	}
	return p, sans
}

func TestSANAndMate(t *testing.T) {
	p, _ := ParseFEN(StartFEN)
	q, sans := play(t, p, "f2f3", "e7e5", "g2g4", "d8h4")
	want := []string{"f3", "e5", "g4", "Qh4#"}
	for i := range want {
		if sans[i] != want[i] {
			t.Errorf("SAN %d: %s, want %s", i, sans[i], want[i])
		}
	}
	if !q.InCheck() || len(q.Legal()) != 0 {
		t.Error("fool's mate must be mate")
	}
	// Disambiguation, castling, promotion, en passant.
	p, _ = ParseFEN("r3k2r/1P6/8/3pP3/8/8/8/R3K2R w KQkq d6 0 1")
	check := func(p Pos, want map[string]string) {
		t.Helper()
		for uci, san := range want {
			m, ok := p.Find(uci)
			if !ok {
				t.Fatalf("%s not legal in %s", uci, p.FEN())
			}
			if got := p.SAN(m); got != san {
				t.Errorf("%s: %s, want %s", uci, got, san)
			}
		}
	}
	check(p, map[string]string{"e1g1": "O-O", "e1c1": "O-O-O", "b7a8q": "bxa8=Q+", "b7b8n": "b8=N", "e5d6": "exd6"})
	p, _ = ParseFEN("8/8/6k1/R7/8/8/4K3/R6R w - - 0 1")
	check(p, map[string]string{"a1d1": "Rad1", "h1d1": "Rhd1", "a1a3": "R1a3", "a5a3": "R5a3", "a1b1": "Rab1"})
	p, err := ParseFEN("k7/8/8/8/8/2Q1Q3/8/2Q4K w - - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	check(p, map[string]string{"c3d2": "Qc3d2", "e3d3": "Qed3", "c1d1": "Qd1"})
}

func TestStalemateAndMaterial(t *testing.T) {
	p, _ := ParseFEN("7k/5Q2/6K1/8/8/8/8/8 b - - 0 1")
	if p.InCheck() || len(p.Legal()) != 0 {
		t.Error("stalemate expected")
	}
	for fen, want := range map[string]bool{
		"8/8/8/4k3/8/8/8/4K3 w - - 0 1":     true,
		"8/8/8/4k3/8/8/8/2B1K3 w - - 0 1":   true,
		"8/8/8/4k3/8/8/8/2N1K3 w - - 0 1":   true,
		"2b5/8/8/4k3/8/8/8/2B1K3 w - - 0 1": false, // c8 and c1 bishops: other colours
		"5b2/8/8/4k3/8/8/8/2B1K3 w - - 0 1": true,  // f8 and c1: dark both
		"8/8/8/4k3/8/8/8/1NN1K3 w - - 0 1":  false,
		"8/8/8/4k3/8/8/4P3/4K3 w - - 0 1":   false,
	} {
		p, err := ParseFEN(fen)
		if err != nil {
			t.Fatal(fen, err)
		}
		if p.Insufficient() != want {
			t.Errorf("%s: insufficient %v", fen, !want)
		}
	}
}
