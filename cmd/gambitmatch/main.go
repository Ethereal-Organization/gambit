// Command gambitmatch plays a match between two UCI engines and reports the
// Elo difference between them.
//
// Elo is relative: a match tells you how far apart two engines are, not where
// either sits on an absolute scale. To place gambit on the absolute scale,
// play it against an engine whose rating is known (or against Stockfish's
// calibrated UCI_Elo limiter) and pass that rating with -belo.
//
//	# Is gambit stronger than Stockfish capped at 1500?
//	gambitmatch -a ./gambit -b ./stockfish \
//	    -bopt "UCI_LimitStrength=true" -bopt "UCI_Elo=1500" -belo 1500
//
// The match alternates colours over a set of short openings, so neither side
// gets the same position twice in a row. Games are adjudicated as draws on
// the fifty-move rule, threefold repetition, insufficient material or a ply
// limit; every other result is played out to mate.
//
// -jobs runs several games at once, each job with its own engine pair. That is
// the cheapest speed-up, but the jobs share the CPU, so a busy machine makes
// both engines think less per move. Keep -jobs at 1 for a rating run and raise
// it when you only want a rough answer.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"gambit/engine"
)

type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

// opening is a named sequence of legal moves played before the engines take
// over. Gambit has no opening book, and two deterministic engines would
// otherwise repeat the same game every time.
type opening struct {
	name  string
	moves []string
}

var openings = []opening{
	{"Italian", []string{"e2e4", "e7e5", "g1f3", "b8c6", "f1c4"}},
	{"Ruy Lopez", []string{"e2e4", "e7e5", "g1f3", "b8c6", "f1b5"}},
	{"Sicilian", []string{"e2e4", "c7c5", "g1f3", "d7d6", "d2d4", "c5d4", "f3d4"}},
	{"French", []string{"e2e4", "e7e6", "d2d4", "d7d5"}},
	{"Caro-Kann", []string{"e2e4", "c7c6", "d2d4", "d7d5"}},
	{"Scandinavian", []string{"e2e4", "d7d5", "e4d5", "d8d5", "b1c3"}},
	{"Pirc", []string{"e2e4", "d7d6", "d2d4", "g8f6", "b1c3", "g7g6"}},
	{"Queen's Gambit", []string{"d2d4", "d7d5", "c2c4", "e7e6"}},
	{"Slav", []string{"d2d4", "d7d5", "c2c4", "c7c6"}},
	{"London", []string{"d2d4", "d7d5", "g1f3", "g8f6", "c1f4"}},
	{"King's Indian", []string{"d2d4", "g8f6", "c2c4", "g7g6", "b1c3", "f8g7"}},
	{"Nimzo-Indian", []string{"d2d4", "g8f6", "c2c4", "e7e6", "b1c3", "f8b4"}},
	{"English", []string{"c2c4", "e7e5", "b1c3", "g8f6"}},
	{"Dutch", []string{"d2d4", "f7f5", "c2c4", "g8f6"}},
}

func main() {
	var aOpts, bOpts multiFlag
	aPath := flag.String("a", "gambit", "path to engine A")
	bPath := flag.String("b", "", "path to engine B")
	rounds := flag.Int("rounds", 10, "opening pairs; each pair plays two games with colours swapped")
	movetime := flag.Int("movetime", 100, "milliseconds per move")
	maxPlies := flag.Int("maxplies", 400, "adjudicate a draw after this many plies")
	seed := flag.Int64("seed", 0, "opening shuffle seed (0 means use the clock)")
	jobs := flag.Int("jobs", 1, "games to play in parallel; each job runs its own engine pair")
	aElo := flag.Float64("aelo", math.NaN(), "known rating of engine A, for an absolute estimate")
	bElo := flag.Float64("belo", math.NaN(), "known rating of engine B, for an absolute estimate")
	flag.Var(&aOpts, "aopt", "UCI option for engine A, as Name=Value (repeatable)")
	flag.Var(&bOpts, "bopt", "UCI option for engine B, as Name=Value (repeatable)")
	flag.Parse()

	if *bPath == "" {
		flag.Usage()
		fail("-b is required: give the path to the opponent engine")
	}
	if *rounds < 1 || *movetime < 1 || *maxPlies < 2 || *jobs < 1 {
		fail("rounds, movetime, maxplies and jobs must be positive")
	}
	if err := validateOpenings(openings); err != nil {
		fail("%v", err)
	}
	if *seed == 0 {
		*seed = time.Now().UnixNano()
	}

	rng := rand.New(rand.NewSource(*seed))
	order := rng.Perm(len(openings))

	schedule := make([]scheduledGame, 0, 2*(*rounds))
	for round := 0; round < *rounds; round++ {
		op := openings[order[round%len(order)]]
		schedule = append(schedule, scheduledGame{opening: op, aIsWhite: true})
		schedule = append(schedule, scheduledGame{opening: op, aIsWhite: false})
	}

	workers := *jobs
	if workers > len(schedule) {
		workers = len(schedule)
	}
	fmt.Printf("%d games (%d opening pairs) at %dms/move, %d job(s), seed %d\n\n",
		len(schedule), *rounds, *movetime, workers, *seed)

	cfg := matchConfig{
		aPath: *aPath, bPath: *bPath,
		aOpts: aOpts, bOpts: bOpts,
		movetime: time.Duration(*movetime) * time.Millisecond,
		maxPlies: *maxPlies,
	}

	results := make([]gameResult, len(schedule))
	done := make(chan gameResult, len(schedule))
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			playWorker(cfg, worker, workers, schedule, done)
		}(w)
	}
	go func() {
		wg.Wait()
		close(done)
	}()

	for res := range done {
		results[res.index] = res
		colors := "A white"
		if !res.aIsWhite {
			colors = "A black"
		}
		fmt.Printf("%2d. %-15s %s  %-6s %3d plies  %s\n",
			res.index+1, res.opening, colors, resultText(res.scoreA), res.plies, res.reason)
	}

	scores := make([]float64, 0, len(results))
	aName, bName := *aPath, *bPath
	for _, res := range results {
		scores = append(scores, res.scoreA)
		if res.aName != "" && aName == *aPath {
			aName, bName = res.aName, res.bName
		}
	}
	summarize(scores, aName, bName, *aElo, *bElo)
}

// scheduledGame is one game in the match: an opening plus who is White.
type scheduledGame struct {
	opening  opening
	aIsWhite bool
}

// matchConfig is everything a worker needs to play a game.
type matchConfig struct {
	aPath, bPath string
	aOpts, bOpts []string
	movetime     time.Duration
	maxPlies     int
}

// playWorker owns one engine pair and plays every workers-th game in the
// schedule. Reusing the pair saves a process start per game; playGame starts
// each fresh game with ucinewgame.
func playWorker(cfg matchConfig, worker, workers int, schedule []scheduledGame, out chan<- gameResult) {
	a, err := launch(cfg.aPath, cfg.aOpts)
	if err != nil {
		fail("%v", err)
	}
	defer a.close()
	b, err := launch(cfg.bPath, cfg.bOpts)
	if err != nil {
		fail("%v", err)
	}
	defer b.close()

	for i := worker; i < len(schedule); i += workers {
		g := schedule[i]
		res := playGame(a, b, g.aIsWhite, g.opening, cfg.movetime, cfg.maxPlies)
		res.index = i
		res.opening = g.opening.name
		res.aIsWhite = g.aIsWhite
		res.aName, res.bName = a.name, b.name
		out <- res
	}
}

// gameResult is one finished game, scored from engine A's point of view.
type gameResult struct {
	index    int
	opening  string
	aIsWhite bool
	aName    string
	bName    string
	scoreA   float64
	plies    int
	reason   string
}

// playGame plays one game from op with the given colour assignment.
func playGame(a, b *uciEngine, aIsWhite bool, op opening, movetime time.Duration, maxPlies int) gameResult {
	pos := engine.StartPosition()
	moves := make([]string, 0, maxPlies)
	for _, s := range op.moves {
		m, ok := pos.ParseUCIMove(s)
		if !ok {
			fail("opening %q: illegal move %s", op.name, s)
		}
		pos.MakeMove(m)
		moves = append(moves, m.String())
	}

	// One ucinewgame per game, not per move: engines use it to reset their
	// state (Stockfish clears its transposition table), so sending it before
	// every move throws away work and makes the opponent play worse.
	for _, e := range []*uciEngine{a, b} {
		if err := e.send("ucinewgame"); err != nil {
			fail("%s: %v", e.name, err)
		}
	}

	seen := map[string]int{positionKey(pos): 1}
	result := gameResult{scoreA: 0.5}

	for len(moves) < maxPlies {
		legal := pos.LegalMoves()
		if len(legal) == 0 {
			if pos.InCheck(pos.Side) {
				result.reason = "checkmate"
				if (pos.Side == engine.White) == aIsWhite {
					result.scoreA = 0
				} else {
					result.scoreA = 1
				}
			} else {
				result.reason = "stalemate"
			}
			result.plies = len(moves)
			return result
		}
		if pos.Halfmove >= 100 {
			result.reason = "fifty-move rule"
			result.plies = len(moves)
			return result
		}
		if insufficientMaterial(pos) {
			result.reason = "insufficient material"
			result.plies = len(moves)
			return result
		}
		if seen[positionKey(pos)] >= 3 {
			result.reason = "threefold repetition"
			result.plies = len(moves)
			return result
		}

		var mover *uciEngine
		if (pos.Side == engine.White) == aIsWhite {
			mover = a
		} else {
			mover = b
		}
		best, err := mover.bestMove(positionCommand(moves), movetime)
		if err != nil {
			fmt.Printf("    %s failed (%v); forfeiting\n", mover.name, err)
			if mover == a {
				result.scoreA = 0
			} else {
				result.scoreA = 1
			}
			result.reason = "engine error"
			result.plies = len(moves)
			return result
		}
		m, ok := pos.ParseUCIMove(best)
		if !ok {
			fmt.Printf("    %s played illegal move %q; forfeiting\n", mover.name, best)
			if mover == a {
				result.scoreA = 0
			} else {
				result.scoreA = 1
			}
			result.reason = "illegal move"
			result.plies = len(moves)
			return result
		}
		pos.MakeMove(m)
		moves = append(moves, m.String())
		seen[positionKey(pos)]++
	}

	result.reason = "ply limit"
	result.plies = len(moves)
	return result
}

// positionKey identifies a position for repetition detection. The move clocks
// are left out so that a position reached at a different time still counts.
func positionKey(p *engine.Position) string {
	f := strings.Fields(p.FEN())
	if len(f) < 4 {
		return p.FEN()
	}
	return strings.Join(f[:4], " ")
}

// insufficientMaterial reports positions where neither side can possibly
// deliver mate with the material on the board: bare kings, or king and a
// single minor piece against a bare king.
func insufficientMaterial(p *engine.Position) bool {
	minors := 0
	for _, pc := range p.Board {
		if pc == engine.Empty {
			continue
		}
		switch pc.Type() {
		case engine.Pawn, engine.Rook, engine.Queen:
			return false
		case engine.Knight, engine.Bishop:
			minors++
		}
	}
	return minors <= 1
}

func positionCommand(moves []string) string {
	if len(moves) == 0 {
		return "position startpos"
	}
	return "position startpos moves " + strings.Join(moves, " ")
}

func resultText(scoreA float64) string {
	switch scoreA {
	case 1:
		return "A wins"
	case 0:
		return "B wins"
	default:
		return "draw"
	}
}

// summarize prints the match score, the Elo difference and, when the
// opponent's rating is known, an absolute estimate for each engine.
func summarize(scores []float64, aName, bName string, aElo, bElo float64) {
	n := len(scores)
	if n == 0 {
		return
	}
	var wins, draws, losses, total float64
	for _, s := range scores {
		total += s
		switch s {
		case 1:
			wins++
		case 0:
			losses++
		default:
			draws++
		}
	}
	p := total / float64(n)
	fmt.Printf("\n%d games: %s %dW %dD %dL\n", n, aName, int(wins), int(draws), int(losses))
	fmt.Printf("Score for %s: %d/%d = %.1f%%\n", aName, int(wins)*2+int(draws), n*2, p*100)

	lo, hi, haveCI := interval(p, n)
	diff := eloDiff(p)
	switch {
	case p == 0:
		fmt.Printf("Elo difference: below %+.0f\n", eloDiff(0.5/float64(n)))
	case p == 1:
		fmt.Printf("Elo difference: above %+.0f\n", eloDiff(1-0.5/float64(n)))
	default:
		fmt.Printf("Elo difference (%s - %s): %+.0f\n", aName, bName, diff)
		if haveCI {
			fmt.Printf("  95%% confidence interval: %+.0f .. %+.0f\n", eloDiff(lo), eloDiff(hi))
		}
	}

	if !math.IsNaN(bElo) && p > 0 && p < 1 {
		fmt.Printf("%s estimated Elo: %.0f\n", aName, bElo+diff)
		if haveCI {
			fmt.Printf("  95%% confidence interval: %.0f .. %.0f\n", bElo+eloDiff(lo), bElo+eloDiff(hi))
		}
	}
	if !math.IsNaN(aElo) && p > 0 && p < 1 {
		fmt.Printf("%s estimated Elo: %.0f\n", bName, aElo-diff)
		if haveCI {
			fmt.Printf("  95%% confidence interval: %.0f .. %.0f\n", aElo-eloDiff(hi), aElo-eloDiff(lo))
		}
	}
	if haveCI && p != 0 && p != 1 {
		fmt.Printf("LOS (that A is stronger): %.1f%%\n", 100*(0.5+0.5*math.Erf((p-0.5)/(scoreSE(scores)*math.Sqrt2))))
	}
}

// interval returns a 95% Wilson score interval. A plain normal interval is a
// poor fit for a handful of games: a 7W-2D-1L result has a score of 75%, but
// the sd of ten game scores is large enough that the normal interval runs past
// 100% and turns into a meaningless Elo bound. Wilson stays inside (0, 1).
func interval(p float64, n int) (lo, hi float64, ok bool) {
	if n < 2 {
		return 0, 0, false
	}
	const z = 1.96
	nf := float64(n)
	denom := 1 + z*z/nf
	center := (p + z*z/(2*nf)) / denom
	half := z * math.Sqrt(p*(1-p)/nf+z*z/(4*nf*nf)) / denom
	lo = clamp(center-half, 1e-4, 1-1e-4)
	hi = clamp(center+half, 1e-4, 1-1e-4)
	return lo, hi, true
}

// scoreSE is the standard error of the mean game score.
func scoreSE(scores []float64) float64 {
	n := float64(len(scores))
	if n < 2 {
		return 0
	}
	var mean float64
	for _, s := range scores {
		mean += s
	}
	mean /= n
	var ss float64
	for _, s := range scores {
		d := s - mean
		ss += d * d
	}
	return math.Sqrt(ss/(n-1)) / math.Sqrt(n)
}

// eloDiff converts a score (0..1) into an Elo difference. 50% is 0, 75% is
// about +191, 25% is about -191.
func eloDiff(p float64) float64 {
	p = clamp(p, 1e-9, 1-1e-9)
	return -400 * math.Log10(1/p-1)
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func validateOpenings(ops []opening) error {
	for _, op := range ops {
		p := engine.StartPosition()
		for _, s := range op.moves {
			m, ok := p.ParseUCIMove(s)
			if !ok {
				return fmt.Errorf("opening %q: illegal move %q", op.name, s)
			}
			p.MakeMove(m)
		}
	}
	return nil
}

// uciEngine is a UCI engine running as a child process.
type uciEngine struct {
	name string
	cmd  *exec.Cmd
	in   io.WriteCloser
	out  *bufio.Reader
}

func launch(path string, opts []string) (*uciEngine, error) {
	cmd := exec.Command(path)
	cmd.Stderr = io.Discard
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", path, err)
	}
	e := &uciEngine{cmd: cmd, in: in, out: bufio.NewReader(out)}
	if err := e.send("uci"); err != nil {
		e.close()
		return nil, err
	}
	name, err := e.handshake()
	if err != nil {
		e.close()
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	e.name = name
	if e.name == "" {
		e.name = path
	}
	for _, o := range opts {
		key, value, ok := strings.Cut(o, "=")
		if !ok {
			e.close()
			return nil, fmt.Errorf("-opt %q: want Name=Value", o)
		}
		if err := e.send("setoption name " + key + " value " + value); err != nil {
			e.close()
			return nil, err
		}
	}
	if err := e.send("isready"); err != nil {
		e.close()
		return nil, err
	}
	if _, err := e.waitFor("readyok", 20*time.Second); err != nil {
		e.close()
		return nil, err
	}
	return e, nil
}

func (e *uciEngine) send(cmd string) error {
	_, err := fmt.Fprintln(e.in, cmd)
	return err
}

// handshake reads the uci block and returns the engine's reported name.
func (e *uciEngine) handshake() (string, error) {
	name := ""
	deadline := time.Now().Add(20 * time.Second)
	for {
		line, err := e.readLine(deadline)
		if err != nil {
			return name, err
		}
		if strings.HasPrefix(line, "id name ") {
			name = strings.TrimSpace(strings.TrimPrefix(line, "id name "))
		}
		if line == "uciok" {
			return name, nil
		}
	}
}

func (e *uciEngine) waitFor(token string, timeout time.Duration) (string, error) {
	deadline := time.Now().Add(timeout)
	for {
		line, err := e.readLine(deadline)
		if err != nil {
			return "", err
		}
		if line == token {
			return line, nil
		}
	}
}

// bestMove asks for a move after positionCommand and returns the bare move.
func (e *uciEngine) bestMove(position string, movetime time.Duration) (string, error) {
	if err := e.send(position); err != nil {
		return "", err
	}
	if err := e.send(fmt.Sprintf("go movetime %d", movetime.Milliseconds())); err != nil {
		return "", err
	}
	deadline := time.Now().Add(20*movetime + 10*time.Second)
	for {
		line, err := e.readLine(deadline)
		if err != nil {
			return "", err
		}
		if rest, ok := strings.CutPrefix(line, "bestmove"); ok {
			fields := strings.Fields(rest)
			if len(fields) == 0 {
				return "", errors.New("engine sent an empty bestmove")
			}
			return fields[0], nil
		}
	}
}

func (e *uciEngine) readLine(deadline time.Time) (string, error) {
	type read struct {
		line string
		err  error
	}
	ch := make(chan read, 1)
	go func() {
		line, err := e.out.ReadString('\n')
		ch <- read{strings.TrimSpace(line), err}
	}()
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return "", errors.New("engine did not answer in time")
	}
	select {
	case r := <-ch:
		if r.err != nil && r.line == "" {
			return "", r.err
		}
		return r.line, nil
	case <-time.After(remaining):
		return "", errors.New("engine did not answer in time")
	}
}

func (e *uciEngine) close() {
	if e.cmd == nil || e.cmd.Process == nil {
		return
	}
	_ = e.send("quit")
	done := make(chan struct{})
	go func() { _ = e.cmd.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		_ = e.cmd.Process.Kill()
		<-done
	}
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "gambitmatch: "+format+"\n", args...)
	os.Exit(2)
}
