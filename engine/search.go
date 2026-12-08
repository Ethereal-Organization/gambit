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

	// mateBound splits real scores from mate scores, which the transposition
	// table has to store relative to the current ply.
	mateBound = MateScore - 1000

	// ttBits sizes the transposition table. 1<<16 entries is a couple of
	// megabytes and covers everything a 100 ms search reaches.
	ttBits = 16
)

// Limits describes how long, how deep, or how many nodes to search.
type Limits struct {
	Depth    int
	MoveTime time.Duration
	Nodes    uint64
	Infinite bool
}

// Transposition table entry kinds.
const (
	ttEmpty uint8 = iota
	ttExact
	ttLower
	ttUpper
)

type ttEntry struct {
	key   uint64
	move  Move
	score int32
	depth int8
	flag  uint8
}

// Searcher is a negamax alpha-beta searcher with quiescence, a transposition
// table, null-move pruning, late-move reductions, PVS, MVV-LVA ordering,
// killers, history and repetition detection.
type Searcher struct {
	pos       *Position
	stop      *atomic.Bool
	deadline  time.Time
	start     time.Time
	nodes     uint64
	nodeLimit uint64
	killers   [maxPly][2]Move
	history   [2][64][64]int
	tt        []ttEntry
	keys      []uint64 // position keys from the root down, for repetitions
}

// NewSearcher prepares a search over pos. stop may be nil.
func NewSearcher(pos *Position, stop *atomic.Bool) *Searcher {
	return &Searcher{pos: pos, stop: stop, tt: make([]ttEntry, 1<<ttBits)}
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
	s.keys = append(s.keys[:0], s.pos.Key)

	var best Move
	var bestScore int
	maxDepth := maxPly
	if limits.Depth > 0 && limits.Depth < maxDepth {
		maxDepth = limits.Depth
	}

	prevScore := 0
	for depth := 1; depth <= maxDepth; depth++ {
		// Aspiration windows: once the score is stable, search a narrow band
		// around it and widen only when the band fails. That keeps most of the
		// tree cheap without ever hiding a better move.
		alpha, beta := -Infinity, Infinity
		if depth >= 4 && !isMateScore(prevScore) {
			alpha, beta = prevScore-30, prevScore+30
		}
		var score int
		var move Move
		for {
			score, move = s.searchRoot(depth, alpha, beta)
			if s.stopped() || (score > alpha && score < beta) {
				break
			}
			if score <= alpha {
				if alpha == -Infinity {
					break
				}
				beta = (alpha + beta) / 2
				alpha = -Infinity
			} else {
				if beta == Infinity {
					break
				}
				alpha = (alpha + beta) / 2
				beta = Infinity
			}
		}
		if move != (Move{}) && (best == (Move{}) || !s.stopped()) {
			best, bestScore = move, score
		}
		if s.stopped() {
			break
		}
		prevScore = bestScore
		s.printInfo(depth, bestScore, best)
		if isMateScore(bestScore) {
			break
		}
	}
	return best, bestScore
}

func isMateScore(score int) bool {
	return score > mateBound || score < -mateBound
}

// scoreToTT and scoreFromTT shift mate scores to be independent of the ply
// they were found at, so a table hit several plies deeper still means "mate in
// N moves from here".
func scoreToTT(score, ply int) int {
	switch {
	case score > mateBound:
		return score + ply
	case score < -mateBound:
		return score - ply
	default:
		return score
	}
}

func scoreFromTT(score, ply int) int {
	switch {
	case score > mateBound:
		return score - ply
	case score < -mateBound:
		return score + ply
	default:
		return score
	}
}

func (s *Searcher) probe(key uint64) (ttEntry, bool) {
	e := s.tt[key&uint64(len(s.tt)-1)]
	return e, e.flag != ttEmpty && e.key == key
}

func (s *Searcher) store(m Move, score, depth int, flag uint8) {
	if depth < 0 {
		return
	}
	e := &s.tt[s.pos.Key&uint64(len(s.tt)-1)]
	if e.flag != ttEmpty && e.key == s.pos.Key && int(e.depth) > depth {
		return // keep the deeper result
	}
	e.key = s.pos.Key
	e.move = m
	e.score = int32(score)
	e.depth = int8(depth)
	e.flag = flag
}

// isRepetition reports whether the current position already appeared in this
// search. Only positions from the root are known, so a line that walks back
// into the game's earlier history is not spotted; the match runner adjudicates
// those.
func (s *Searcher) isRepetition() bool {
	for i := len(s.keys) - 3; i >= 0; i -= 2 {
		if s.keys[i] == s.pos.Key {
			return true
		}
	}
	return false
}

func (s *Searcher) searchRoot(depth, alpha, beta int) (int, Move) {
	moves := s.pos.LegalMoves()
	if len(moves) == 0 {
		if s.pos.InCheck(s.pos.Side) {
			return -MateScore, Move{}
		}
		return 0, Move{}
	}
	var ttMove Move
	if e, ok := s.probe(s.pos.Key); ok {
		ttMove = e.move
	}
	s.sortMoves(moves, 1, ttMove)

	best := -Infinity
	var bestMove Move
	for i, m := range moves {
		u := s.pos.MakeMove(m)
		s.keys = append(s.keys, s.pos.Key)
		var score int
		if i == 0 {
			score = -s.negamax(depth-1, 1, -beta, -alpha, true)
		} else {
			score = -s.negamax(depth-1, 1, -alpha-1, -alpha, true)
			if score > alpha && score < beta {
				score = -s.negamax(depth-1, 1, -beta, -alpha, true)
			}
		}
		s.keys = s.keys[:len(s.keys)-1]
		s.pos.UnmakeMove(u)
		if s.stopped() {
			return best, bestMove
		}
		if score > best {
			best, bestMove = score, m
		}
		if score > alpha {
			alpha = score
		}
	}
	return best, bestMove
}

func (s *Searcher) negamax(depth, ply, alpha, beta int, allowNull bool) int {
	if s.tick() {
		return 0
	}
	// The fifty-move rule is a plain draw. Repetition inside the search is
	// scored the same way.
	if s.pos.Halfmove >= 100 || s.isRepetition() {
		return 0
	}

	alphaOrig := alpha
	var ttMove Move
	if e, ok := s.probe(s.pos.Key); ok {
		ttMove = e.move
		if int(e.depth) >= depth {
			score := scoreFromTT(int(e.score), ply)
			switch e.flag {
			case ttExact:
				return score
			case ttLower:
				if score >= beta {
					return score
				}
				if score > alpha {
					alpha = score
				}
			case ttUpper:
				if score <= alpha {
					return score
				}
				if score < beta {
					beta = score
				}
			}
		}
	}
	if alpha >= beta {
		return alpha
	}

	inCheck := s.pos.InCheck(s.pos.Side)
	if inCheck {
		depth++ // check extension: never leave the king in check unexamined
	}
	if depth <= 0 {
		return s.quiescence(ply, alpha, beta)
	}

	// Null-move pruning. Giving the opponent two moves in a row is a cheap
	// way to prove a position is good; skip it in check and in pawn endings.
	if allowNull && !inCheck && depth >= 3 && beta < mateBound &&
		s.pos.hasNonPawnMaterial(s.pos.Side) {
		u := s.pos.MakeNull()
		score := -s.negamax(depth-1-2, ply+1, -beta, -beta+1, false)
		s.pos.UnmakeNull(u)
		if s.stopped() {
			return 0
		}
		if score >= beta {
			return beta
		}
	}

	moves := s.pos.LegalMoves()
	if len(moves) == 0 {
		if inCheck {
			return -MateScore + ply
		}
		return 0
	}
	s.sortMoves(moves, ply, ttMove)

	best := -Infinity
	var bestMove Move
	for i, m := range moves {
		quiet := isQuietMove(s.pos, m)
		u := s.pos.MakeMove(m)
		s.keys = append(s.keys, s.pos.Key)

		var score int
		switch {
		case i == 0:
			score = -s.negamax(depth-1, ply+1, -beta, -alpha, true)
		case quiet && !inCheck && depth >= 3 && i >= 4:
			// Late-move reductions: quiet moves late in the list are searched
			// shallower first, and re-searched at full depth only if they
			// look interesting.
			reduction := 1
			if i >= 12 && depth >= 6 {
				reduction = 2
			}
			score = -s.negamax(depth-1-reduction, ply+1, -alpha-1, -alpha, true)
			if score > alpha {
				score = -s.negamax(depth-1, ply+1, -beta, -alpha, true)
			}
		default:
			score = -s.negamax(depth-1, ply+1, -alpha-1, -alpha, true)
			if score > alpha && score < beta {
				score = -s.negamax(depth-1, ply+1, -beta, -alpha, true)
			}
		}

		s.keys = s.keys[:len(s.keys)-1]
		s.pos.UnmakeMove(u)
		if s.stopped() {
			return 0
		}
		if score > best {
			best, bestMove = score, m
		}
		if score > alpha {
			alpha = score
			if alpha >= beta {
				if quiet {
					if ply < maxPly && s.killers[ply][0] != m {
						s.killers[ply][1] = s.killers[ply][0]
						s.killers[ply][0] = m
					}
					s.history[s.pos.Side][m.From][m.To] += depth * depth
				}
				break
			}
		}
	}

	switch {
	case best >= beta:
		s.store(bestMove, scoreToTT(best, ply), depth, ttLower)
	case best > alphaOrig:
		s.store(bestMove, scoreToTT(best, ply), depth, ttExact)
	default:
		s.store(bestMove, scoreToTT(best, ply), depth, ttUpper)
	}
	return best
}

// isQuietMove reports whether m neither captures nor promotes.
func isQuietMove(p *Position, m Move) bool {
	if m.Promo != NoPiece {
		return false
	}
	if p.Board[m.To] != Empty {
		return false
	}
	return !(p.Board[m.From].Type() == Pawn && int(m.To) == p.Ep)
}

func (s *Searcher) quiescence(ply, alpha, beta int) int {
	if s.tick() {
		return 0
	}
	if s.pos.Halfmove >= 100 || ply >= maxPly {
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
	s.sortMoves(moves, ply, Move{})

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

func (s *Searcher) moveScore(m Move, ply int, ttMove Move) int {
	if m == ttMove {
		return 2_000_000
	}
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

func (s *Searcher) sortMoves(moves []Move, ply int, ttMove Move) {
	if len(moves) < 2 {
		return
	}
	scores := make([]int, len(moves))
	for i, m := range moves {
		scores[i] = s.moveScore(m, ply, ttMove)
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
	case score > mateBound:
		return fmt.Sprintf("mate %d", (MateScore-score+1)/2)
	case score < -mateBound:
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
