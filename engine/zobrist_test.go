package engine

import (
	"math/rand"
	"testing"
)

func TestZobristKeyMatchesBoard(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	p := StartPosition()
	if p.Key != p.computeKey() {
		t.Fatalf("start key = %016x, want %016x", p.Key, p.computeKey())
	}
	for ply := 0; ply < 120; ply++ {
		moves := p.LegalMoves()
		if len(moves) == 0 {
			break
		}
		m := moves[rng.Intn(len(moves))]
		u := p.MakeMove(m)
		if p.Key != p.computeKey() {
			t.Fatalf("ply %d after %s: key diverged\n fen %s", ply, m, p.FEN())
		}
		p.UnmakeMove(u)
		if p.Key != p.computeKey() {
			t.Fatalf("ply %d after unmake %s: key diverged\n fen %s", ply, m, p.FEN())
		}
		p.MakeMove(m)
	}
}

func TestZobristDistinguishesSideToMove(t *testing.T) {
	a, err := ParseFEN("4k3/8/8/8/8/8/8/4K3 w - - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	b, err := ParseFEN("4k3/8/8/8/8/8/8/4K3 b - - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	if a.Key == b.Key {
		t.Fatalf("side to move did not change the key: %016x", a.Key)
	}
}

func TestNullMoveRestoresPosition(t *testing.T) {
	p := StartPosition()
	p.MakeMove(Move{From: 12, To: 28}) // e2e4
	before, key := p.FEN(), p.Key
	u := p.MakeNull()
	if p.Side != White {
		t.Fatalf("side after null = %v, want white (black passed its turn)", p.Side)
	}
	if p.Key != p.computeKey() {
		t.Fatalf("key after null diverged: %016x vs %016x", p.Key, p.computeKey())
	}
	p.UnmakeNull(u)
	if p.FEN() != before || p.Key != key {
		t.Fatalf("null move not restored:\n got %s\nwant %s", p.FEN(), before)
	}
}

func TestTranspositionTableScoresSamePosition(t *testing.T) {
	p, err := ParseFEN("r1bqkbnr/pppp1ppp/2n5/4p3/2B1P3/5N2/PPPP1PPP/RNBQK2R w KQkq - 4 4")
	if err != nil {
		t.Fatal(err)
	}
	s := NewSearcher(p, nil)
	first, _ := s.Search(Limits{Depth: 6})
	s2 := NewSearcher(p, nil)
	second, _ := s2.Search(Limits{Depth: 6})
	if first.String() != second.String() {
		t.Fatalf("same position searched twice gave %s and %s", first, second)
	}
}

func TestNullMoveKeyAfterUnmake(t *testing.T) {
	p, err := ParseFEN("rnbqkbnr/ppp1pppp/8/3pP3/8/8/PPPP1PPP/RNBQKBNR w KQkq d6 0 3")
	if err != nil {
		t.Fatal(err)
	}
	key, fen := p.Key, p.FEN()
	u := p.MakeNull()
	p.UnmakeNull(u)
	if p.Key != key || p.FEN() != fen {
		t.Fatalf("null move with an en passant square not restored: %s / %016x", p.FEN(), p.Key)
	}
}
