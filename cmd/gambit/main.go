// Command gambit is a UCI chess engine and a small benchmarking CLI.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"gambit/engine"
)

// version is set at build time with -X main.version=...
var version = "dev"

var benchFENs = []string{
	engine.StartFEN,
	"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
	"8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1",
	"r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1",
	"rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8",
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		engine.RunUCI(version)
		return
	}

	switch args[0] {
	case "uci":
		engine.RunUCI(version)
	case "version", "-v", "--version":
		fmt.Printf("gambit %s\n", version)
	case "perft":
		runPerft(args[1:])
	case "bench":
		runBench()
	case "eval":
		fen := engine.StartFEN
		if len(args) > 1 {
			fen = strings.Join(args[1:], " ")
		}
		p, err := engine.ParseFEN(fen)
		if err != nil {
			fail("%v", err)
		}
		fmt.Printf("%s\neval: %+d cp (side to move)\n", p.FEN(), p.Evaluate())
	case "help", "-h", "--help":
		usage()
	default:
		fail("unknown command %q (try: gambit help)", args[0])
	}
}

func runPerft(args []string) {
	depth := 4
	fen := engine.StartFEN
	if len(args) > 0 {
		n, err := strconv.Atoi(args[0])
		if err != nil || n < 0 {
			fail("perft: depth must be a non-negative integer")
		}
		depth = n
	}
	if len(args) > 1 {
		fen = strings.Join(args[1:], " ")
	}
	p, err := engine.ParseFEN(fen)
	if err != nil {
		fail("%v", err)
	}
	start := time.Now()
	nodes := engine.Perft(p, depth)
	elapsed := time.Since(start)
	nps := uint64(float64(nodes) / elapsed.Seconds())
	fmt.Printf("perft(%d) = %d nodes in %s (%d nps)\n", depth, nodes, elapsed.Round(time.Millisecond), nps)
}

func runBench() {
	const depth = 5
	fmt.Printf("gambit bench (depth %d)\n\n", depth)
	total := uint64(0)
	start := time.Now()
	for i, fen := range benchFENs {
		p, err := engine.ParseFEN(fen)
		if err != nil {
			fail("%v", err)
		}
		t0 := time.Now()
		s := engine.NewSearcher(p, nil)
		move, _ := s.Search(engine.Limits{Depth: depth})
		elapsed := time.Since(t0)
		total += s.Nodes()
		nps := uint64(float64(s.Nodes()) / elapsed.Seconds())
		fmt.Printf("%d. nodes %-9d time %-7s nps %-8d best %s\n",
			i+1, s.Nodes(), elapsed.Round(time.Millisecond), nps, move)
	}
	elapsed := time.Since(start)
	nps := uint64(float64(total) / elapsed.Seconds())
	fmt.Printf("\ntotal %d nodes in %s (%d nps)\n", total, elapsed.Round(time.Millisecond), nps)
}

func usage() {
	fmt.Print(`gambit - a small chess engine

  gambit                     speak UCI on stdin/stdout
  gambit perft [DEPTH] [FEN] count legal move sequences (default depth 4)
  gambit bench               search five standard positions at depth 5
  gambit eval [FEN]          print the static evaluation
  gambit version             print the build version

Point a UCI front end (Arena, Cute Chess, Banksia, En Croissant) at the binary.
`)
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "gambit: "+format+"\n", args...)
	os.Exit(2)
}
