package engine

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// EngineName is the name reported to UCI front ends.
const EngineName = "Gambit"

// UCI speaks the Universal Chess Interface on stdin/stdout.
type UCI struct {
	mu        sync.Mutex
	pos       *Position
	stop      atomic.Bool
	searching bool
	done      chan struct{}
	version   string
}

// RunUCI runs the protocol loop until "quit" or end of input.
func RunUCI(version string) {
	u := &UCI{pos: StartPosition(), version: version}
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if !u.handle(line) {
			return
		}
	}
	u.stopSearch()
}

func (u *UCI) handle(line string) bool {
	fields := strings.Fields(line)
	switch fields[0] {
	case "uci":
		fmt.Printf("id name %s %s\n", EngineName, u.version)
		fmt.Println("id author Gambit contributors")
		fmt.Println("uciok")
	case "isready":
		fmt.Println("readyok")
	case "ucinewgame":
		u.stopSearch()
		u.mu.Lock()
		u.pos = StartPosition()
		u.mu.Unlock()
	case "position":
		u.setPosition(fields[1:])
	case "go":
		u.startSearch(fields[1:])
	case "stop":
		u.stopSearch()
	case "quit":
		u.stopSearch()
		return false
	case "d", "print":
		u.mu.Lock()
		fmt.Println(u.pos)
		u.mu.Unlock()
	default:
		// UCI requires unknown commands to be ignored.
	}
	return true
}

func (u *UCI) setPosition(args []string) {
	var pos *Position
	rest := args
	switch {
	case len(args) > 0 && args[0] == "startpos":
		pos = StartPosition()
		rest = args[1:]
	case len(args) > 0 && args[0] == "fen":
		end := len(args)
		for i, a := range args {
			if a == "moves" {
				end = i
				break
			}
		}
		p, err := ParseFEN(strings.Join(args[1:end], " "))
		if err != nil {
			fmt.Printf("info string bad fen: %v\n", err)
			return
		}
		pos = p
		rest = args[end:]
	default:
		pos = StartPosition()
	}
	if len(rest) > 0 && rest[0] == "moves" {
		for _, s := range rest[1:] {
			m, ok := pos.ParseUCIMove(s)
			if !ok {
				fmt.Printf("info string illegal move %s\n", s)
				break
			}
			pos.MakeMove(m)
		}
	}
	u.mu.Lock()
	u.pos = pos
	u.mu.Unlock()
}

func (u *UCI) startSearch(args []string) {
	u.mu.Lock()
	if u.searching {
		u.mu.Unlock()
		return
	}
	u.searching = true
	u.done = make(chan struct{})
	done := u.done
	pos := *u.pos // search on a snapshot; position/go can change u.pos freely
	u.stop.Store(false)
	u.mu.Unlock()

	limits := parseGo(args, pos.Side)
	go func() {
		defer close(done)
		defer func() {
			u.mu.Lock()
			u.searching = false
			u.done = nil
			u.mu.Unlock()
		}()

		s := NewSearcher(&pos, &u.stop)
		best, _ := s.Search(limits)
		if best == (Move{}) {
			fmt.Println("bestmove 0000")
			return
		}
		fmt.Printf("bestmove %s\n", best)
	}()
}

func (u *UCI) stopSearch() {
	u.stop.Store(true)
	u.mu.Lock()
	done := u.done
	u.mu.Unlock()
	if done != nil {
		<-done
	}
}

func parseGo(args []string, side Color) Limits {
	var l Limits
	var wtime, btime, winc, binc, movesToGo int
	for i := 0; i < len(args); i++ {
		next := func() (int, bool) {
			if i+1 >= len(args) {
				return 0, false
			}
			i++
			n, _ := strconv.Atoi(args[i])
			return n, true
		}
		switch args[i] {
		case "depth":
			if n, ok := next(); ok {
				l.Depth = n
			}
		case "movetime":
			if n, ok := next(); ok {
				l.MoveTime = time.Duration(n) * time.Millisecond
			}
		case "nodes":
			if n, ok := next(); ok && n > 0 {
				l.Nodes = uint64(n)
			}
		case "wtime":
			wtime, _ = next()
		case "btime":
			btime, _ = next()
		case "winc":
			winc, _ = next()
		case "binc":
			binc, _ = next()
		case "movestogo":
			movesToGo, _ = next()
		case "infinite":
			l.Infinite = true
		}
	}

	if l.MoveTime == 0 && l.Depth == 0 && !l.Infinite {
		remaining, inc := wtime, winc
		if side == Black {
			remaining, inc = btime, binc
		}
		if remaining > 0 {
			if movesToGo <= 0 {
				movesToGo = 30
			}
			ms := remaining/movesToGo + inc/2
			if ms < 10 {
				ms = 10
			}
			if max := remaining / 2; ms > max {
				ms = max
			}
			l.MoveTime = time.Duration(ms) * time.Millisecond
		} else {
			l.Infinite = true
		}
	}
	return l
}
