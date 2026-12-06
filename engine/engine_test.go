package engine

import (
	"testing"
	"time"
)

func TestPerft(t *testing.T) {
	cases := []struct {
		name  string
		fen   string
		depth int
		want  uint64
	}{
		{"start d1", StartFEN, 1, 20},
		{"start d2", StartFEN, 2, 400},
		{"start d3", StartFEN, 3, 8902},
		{"start d4", StartFEN, 4, 197281},
		{"kiwipete d1", "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", 1, 48},
		{"kiwipete d2", "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", 2, 2039},
		{"kiwipete d3", "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", 3, 97862},
		{"endgame d4", "8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1", 4, 43238},
		{"promotions d3", "r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1", 3, 9467},
		{"tricky d3", "rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8", 3, 62379},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, err := ParseFEN(tc.fen)
			if err != nil {
				t.Fatalf("ParseFEN: %v", err)
			}
			if got := Perft(p, tc.depth); got != tc.want {
				t.Fatalf("perft(%d) = %d, want %d", tc.depth, got, tc.want)
			}
			if got := p.FEN(); got != tc.fen {
				t.Fatalf("position not restored:\n got %s\nwant %s", got, tc.fen)
			}
		})
	}
}

func TestFENRoundTrip(t *testing.T) {
	fens := []string{
		StartFEN,
		"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
		"8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1",
		"rnbqkbnr/ppp1p1pp/8/3pPp2/8/8/PPPP1PPP/RNBQKBNR w KQkq f6 0 3",
		"4k3/8/8/8/8/8/8/4K3 b - - 99 50",
	}
	for _, fen := range fens {
		p, err := ParseFEN(fen)
		if err != nil {
			t.Fatalf("ParseFEN(%q): %v", fen, err)
		}
		if got := p.FEN(); got != fen {
			t.Errorf("round trip:\n got %s\nwant %s", got, fen)
		}
	}
}

func TestCastlingMovesAndUnmake(t *testing.T) {
	fen := "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1"
	p, err := ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	m, ok := p.ParseUCIMove("e1g1")
	if !ok {
		t.Fatal("kingside castling missing")
	}
	u := p.MakeMove(m)
	if p.Board[5] != WhiteRook || p.Board[6] != WhiteKing || p.Board[7] != Empty {
		t.Fatalf("rook or king not moved: %s", p.FEN())
	}
	p.UnmakeMove(u)
	if got := p.FEN(); got != fen {
		t.Fatalf("unmake failed:\n got %s\nwant %s", got, fen)
	}
	if _, ok := p.ParseUCIMove("e1c1"); !ok {
		t.Fatal("queenside castling missing")
	}
}

func TestPromotionMove(t *testing.T) {
	p, err := ParseFEN("8/P7/8/8/8/8/8/K6k w - - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	m, ok := p.ParseUCIMove("a7a8q")
	if !ok {
		t.Fatal("promotion a7a8q missing")
	}
	p.MakeMove(m)
	if p.Board[56] != WhiteQueen {
		t.Fatalf("expected a white queen on a8, got %c", p.Board[56].FENChar())
	}
}

func TestEvaluationIsSymmetric(t *testing.T) {
	p := StartPosition()
	if got := p.Evaluate(); got != 0 {
		t.Fatalf("start position eval = %d, want 0", got)
	}
	p.MakeMove(Move{From: 12, To: 28}) // e2e4
	p.MakeMove(Move{From: 52, To: 36}) // e7e5
	if got := p.Evaluate(); got != 0 {
		// Material and tables are balanced again; only the side flips.
		t.Fatalf("after 1.e4 e5 eval = %d, want 0", got)
	}
}

func TestSearchFindsMateInOne(t *testing.T) {
	p, err := ParseFEN("6k1/5ppp/8/8/8/8/5PPP/R5K1 w - - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	s := NewSearcher(p, nil)
	move, score := s.Search(Limits{Depth: 4})
	if move.String() != "a1a8" {
		t.Fatalf("best move = %s, want a1a8", move)
	}
	if score < MateScore-10 {
		t.Fatalf("score = %d, want a mate score", score)
	}
}

func TestSelfPlayProducesLegalMoves(t *testing.T) {
	p := StartPosition()
	for ply := 0; ply < 60; ply++ {
		if len(p.LegalMoves()) == 0 {
			return // mate or stalemate
		}
		s := NewSearcher(p, nil)
		move, _ := s.Search(Limits{Depth: 2})
		if _, ok := p.ParseUCIMove(move.String()); !ok {
			t.Fatalf("ply %d: illegal best move %s in %s", ply, move, p.FEN())
		}
		p.MakeMove(move)
	}
}

func TestChess960CastlingNotation(t *testing.T) {
	p, err := ParseFEN("r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ input, want string }{
		{"e1h1", "e1g1"},
		{"e1a1", "e1c1"},
	} {
		m, ok := p.ParseUCIMove(tc.input)
		if !ok || m.String() != tc.want {
			t.Fatalf("%s: got %q (ok=%v), want %s", tc.input, m.String(), ok, tc.want)
		}
	}

	p, err = ParseFEN("r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	if m, ok := p.ParseUCIMove("e8h8"); !ok || m.String() != "e8g8" {
		t.Fatalf("e8h8: got %q (ok=%v), want e8g8", m.String(), ok)
	}
}

func TestXFENCastlingLetters(t *testing.T) {
	p, err := ParseFEN("r3k2r/8/8/8/8/8/8/R3K2R w AHah - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	want := CastleWhiteKing | CastleWhiteQueen | CastleBlackKing | CastleBlackQueen
	if p.Castle != want {
		t.Fatalf("castle rights = %04b, want %04b", p.Castle, want)
	}
	if got, wantFEN := p.FEN(), "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1"; got != wantFEN {
		t.Fatalf("normalized FEN = %s, want %s", got, wantFEN)
	}
	if _, ok := p.ParseUCIMove("e1g1"); !ok {
		t.Fatal("castling missing after X-FEN parse")
	}
}

func TestNodeLimitStopsSearch(t *testing.T) {
	p := StartPosition()
	s := NewSearcher(p, nil)
	move, _ := s.Search(Limits{Nodes: 20000})
	if move == (Move{}) {
		t.Fatal("search returned no move under a node limit")
	}
	if _, ok := p.ParseUCIMove(move.String()); !ok {
		t.Fatalf("illegal move %s", move)
	}
	if s.Nodes() < 20000 {
		t.Fatalf("searched %d nodes, expected at least 20000", s.Nodes())
	}
}

func TestParseGo(t *testing.T) {
	l := parseGo([]string{"wtime", "60000", "btime", "60000", "winc", "1000", "binc", "1000"}, White)
	if want := 2500 * time.Millisecond; l.MoveTime != want {
		t.Fatalf("MoveTime = %v, want %v", l.MoveTime, want)
	}
	if l := parseGo([]string{"depth", "6"}, White); l.Depth != 6 {
		t.Fatalf("Depth = %d, want 6", l.Depth)
	}
	if l := parseGo([]string{"nodes", "120000"}, White); l.Nodes != 120000 {
		t.Fatalf("Nodes = %d, want 120000", l.Nodes)
	}
	if l := parseGo(nil, White); !l.Infinite {
		t.Fatal("no clock and no depth should search until stopped")
	}
}
