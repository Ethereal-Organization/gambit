package engine

import (
	"fmt"
	"sync/atomic"
	"time"
)

const (
	// Infinity is larger than any real evaluation.
	Infinity = 1 << 20
	// MateScore marks forced mates; it is offset by ply so shorter mates win.
	MateScore = 30000
	maxPly    = 64
)

// Limits describes how long, how deep, or how many nodes to search.
type Limits struct {
	Depth    int
	MoveTime time.Duration
	Nodes    uint64
	Infinite bool
}

// Searcher is a negamax alpha-beta searcher with quiescence, MVV-LVA move
// ordering, killers and a small history table.
type Searcher struct {
	pos       *Position
	stop      *atomic.Bool
	deadline  time.Time
	start     time.Time
	nodes     uint64
	nodeLimit uint64
	killers   [maxPly][2]Move
	history   [2][64][64]int
}

// NewSearcher prepares a search over pos. stop may be nil.
func NewSearcher(pos *Position, stop *atomic.Bool) *Searcher {
	return &Searcher{pos: pos, stop: stop}
}

// Nodes reports how many nodes the search has visited.
func (s *Searcher) Nodes() uint64 { return s.nodes }

// Search runs iterative deepening and returns the best move and its score.
// A zero Move means no legal move exists (or the search was stopped before
// completing its first iteration).
func (s *Searcher) Search(limits Limits) (Move, int) {
	s.start = time.Now()
	s.deadline = time.Time{}
	s.nodes = 0
	s.nodeLimit = limits.Nodes
	// Leave a little room to report the move before the clock runs out.
	if limits.MoveTime > 0 {
		budget := limits.MoveTime - 20*time.Millisecond
		if budget < 5*time.Millisecond {
			budget = limits.MoveTime / 2
		}
		s.deadline = s.start.Add(budget)
	}

	var best Move
	var bestScore int
	maxDepth := maxPly
	if limits.Depth > 0 && limits.Depth < maxDepth {
		maxDepth = limits.Depth
	}

	for depth := 1; depth <= maxDepth; depth++ {
		score, move := s.searchRoot(depth)
		if move != (Move{}) && (best == (Move{}) || !s.stopped()) {
			best, bestScore = move, score
		}
		if s.stopped() {
			break
		}
		s.printInfo(depth, bestScore, best)
		if isMateScore(bestScore) {
			break
		}
	}
	return best, bestScore
}

func isMateScore(score int) bool {
	return score > MateScore-1000 || score < -MateScore+1000
}

func (s *Searcher) searchRoot(depth int) (int, Move) {
	moves := s.pos.LegalMoves()
	if len(moves) == 0 {
		if s.pos.InCheck(s.pos.Side) {
			return -MateScore, Move{}
		}
		return 0, Move{}
	}
	s.sortMoves(moves, 1)

	best := -Infinity
	var bestMove Move
	alpha, beta := -Infinity, Infinity
	for _, m := range moves {
		u := s.pos.MakeMove(m)
		score := -s.negamax(depth-1, 1, -beta, -alpha)
		s.pos.UnmakeMove(u)
		if score > best {
			best, bestMove = score, m
		}
		if s.stopped() {
			return best, bestMove
		}
		if score > alpha {
			alpha = score
		}
	}
	return best, bestMove
}

func (s *Searcher) negamax(depth, ply, alpha, beta int) int {
	if s.tick() {
		return 0
	}
	// The fifty-move rule is checked as a plain draw. Repetition is not
	// tracked; see the README's limits.
	if s.pos.Halfmove >= 100 {
		return 0
	}
	if depth <= 0 {
		return s.quiescence(ply, alpha, beta)
	}

	inCheck := s.pos.InCheck(s.pos.Side)
	moves := s.pos.LegalMoves()
	if len(moves) == 0 {
		if inCheck {
			return -MateScore + ply
		}
		return 0
	}
	s.sortMoves(moves, ply)

	best := -Infinity
	for _, m := range moves {
		u := s.pos.MakeMove(m)
		score := -s.negamax(depth-1, ply+1, -beta, -alpha)
		s.pos.UnmakeMove(u)
		if s.stopped() {
			return 0
		}
		if score > best {
			best = score
		}
		if score > alpha {
			alpha = score
		}
		if alpha >= beta {
			if s.pos.Board[m.To] == Empty && m.Promo == NoPiece && s.pos.Board[m.From].Type() != Pawn {
				if ply < maxPly && s.killers[ply][0] != m {
					s.killers[ply][1] = s.killers[ply][0]
					s.killers[ply][0] = m
				}
				s.history[s.pos.Side][m.From][m.To] += depth * depth
			}
			break
		}
	}
	return best
}

func (s *Searcher) quiescence(ply, alpha, beta int) int {
	if s.tick() {
		return 0
	}
	if ply >= maxPly {
		return s.pos.Evaluate()
	}

	inCheck := s.pos.InCheck(s.pos.Side)
	var moves []Move
	if inCheck {
		moves = s.pos.LegalMoves()
		if len(moves) == 0 {
			return -MateScore + ply
		}
	} else {
		stand := s.pos.Evaluate()
		if stand >= beta {
			return beta
		}
		if stand > alpha {
			alpha = stand
		}
		moves = s.pos.captureMoves()
	}
	s.sortMoves(moves, ply)

	best := alpha
	for _, m := range moves {
		u := s.pos.MakeMove(m)
		score := -s.quiescence(ply+1, -beta, -alpha)
		s.pos.UnmakeMove(u)
		if s.stopped() {
			return 0
		}
		if score > best {
			best = score
		}
		if score > alpha {
			alpha = score
		}
		if alpha >= beta {
			break
		}
	}
	return best
}

// tick counts a node and checks the node limit, clock and stop flag.
func (s *Searcher) tick() bool {
	s.nodes++
	if s.nodeLimit > 0 && s.nodes >= s.nodeLimit {
		return true
	}
	if s.nodes&2047 == 0 {
		return s.stopped()
	}
	return false
}

func (s *Searcher) stopped() bool {
	if s.stop != nil && s.stop.Load() {
		return true
	}
	if s.nodeLimit > 0 && s.nodes >= s.nodeLimit {
		return true
	}
	return !s.deadline.IsZero() && time.Now().After(s.deadline)
}

func (s *Searcher) moveScore(m Move, ply int) int {
	if m.Promo != NoPiece {
		return 1_000_000 + int(m.Promo)
	}
	if victim := s.pos.Board[m.To]; victim != Empty {
		return 900_000 + int(victim.Type())*100 - int(s.pos.Board[m.From].Type())
	}
	if s.pos.Board[m.From].Type() == Pawn && int(m.To) == s.pos.Ep {
		return 890_000
	}
	if ply < maxPly {
		if m == s.killers[ply][0] {
			return 800_000
		}
		if m == s.killers[ply][1] {
			return 790_000
		}
	}
	return s.history[s.pos.Side][m.From][m.To]
}

func (s *Searcher) sortMoves(moves []Move, ply int) {
	if len(moves) < 2 {
		return
	}
	scores := make([]int, len(moves))
	for i, m := range moves {
		scores[i] = s.moveScore(m, ply)
	}
	for i := 1; i < len(moves); i++ {
		m, sc := moves[i], scores[i]
		j := i - 1
		for j >= 0 && scores[j] < sc {
			moves[j+1], scores[j+1] = moves[j], scores[j]
			j--
		}
		moves[j+1], scores[j+1] = m, sc
	}
}

func (s *Searcher) printInfo(depth, score int, best Move) {
	elapsed := time.Since(s.start)
	ms := elapsed.Milliseconds()
	secs := elapsed.Seconds()
	if secs < 0.001 {
		secs = 0.001 // keep very fast iterations from reporting 0 nps
	}
	nps := uint64(float64(s.nodes) / secs)
	fmt.Printf("info depth %d score %s nodes %d nps %d time %d pv %s\n",
		depth, formatScore(score), s.nodes, nps, ms, best)
}

func formatScore(score int) string {
	switch {
	case score > MateScore-1000:
		return fmt.Sprintf("mate %d", (MateScore-score+1)/2)
	case score < -MateScore+1000:
		return fmt.Sprintf("mate %d", -((MateScore + score + 1) / 2))
	default:
		return fmt.Sprintf("cp %d", score)
	}
}

// Perft counts the legal move sequences of the given depth from p.
func Perft(p *Position, depth int) uint64 {
	if depth <= 0 {
		return 1
	}
	moves := p.LegalMoves()
	if depth == 1 {
		return uint64(len(moves))
	}
	var nodes uint64
	for _, m := range moves {
		u := p.MakeMove(m)
		nodes += Perft(p, depth-1)
		p.UnmakeMove(u)
	}
	return nodes
}
