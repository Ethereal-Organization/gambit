# gambit

[![ci](https://github.com/Ethereal-Organization/gambit/actions/workflows/ci.yml/badge.svg)](https://github.com/Ethereal-Organization/gambit/actions/workflows/ci.yml)
[![release](https://github.com/Ethereal-Organization/gambit/actions/workflows/release.yml/badge.svg)](https://github.com/Ethereal-Organization/gambit/releases)

**A small, complete UCI chess engine, written in dependency-free Go.**

No NNUE. No opening book. No 40 MB of weights. Eight source files, alpha-beta
search with a transposition table and quiescence, piece-square tables, and a
UCI loop. Build one ~1.7 MB
static binary and point any chess GUI at it.

```text
$ gambit perft 5
perft(5) = 4865609 nodes in 667ms (7305719 nps)

$ gambit bench
gambit bench (depth 5)

1. nodes 14677     time 25ms    nps 595507   best b1c3
2. nodes 242767    time 407ms   nps 595755   best d5e6
3. nodes 10039     time 11ms    nps 918834   best b4f4
4. nodes 142242    time 218ms   nps 652266   best c4c5
5. nodes 40107     time 58ms    nps 692894   best d7c8q

total 449832 nodes in 719ms (625615 nps)
```

This is not Stockfish and does not pretend to be. It is a small engine you can
read end to end, debug with `d`, verify with perft, and still play a real game
against.

## What you get

- **UCI protocol** — works in Arena, Cute Chess, En Croissant, Nibbler, Banksia,
  or any other front end. Handles `position startpos/fen ... moves ...`, clocks,
  `depth`, `movetime`, `nodes`, `infinite`, `stop` and `quit`.
- **Forgiving FEN and move parsing** — accepts the `AHah` castling letters and
  king-takes-rook encoding that Nibbler always sends, then normalizes them.
- **Iterative deepening alpha-beta** with quiescence search, check evasions,
  null-move pruning, late-move reductions, PVS and aspiration windows.
- **Transposition table** keyed by Zobrist hashes, with mate scores stored
  relative to the ply so table hits stay correct.
- **Move ordering** — table move first, then MVV-LVA captures, promotions,
  killer moves and the history heuristic.
- **Evaluation** — material, piece-square tables, a tapered king table, the
  bishop pair, passed pawns and rooks on open files.
- **Perft-tested move generation** — castling, en passant, promotions and
  underpromotions, checked after every make/unmake.
- **Zero dependencies** — standard library only, `CGO_ENABLED=0`, static binary.
- **Runs anywhere Go does** — Linux, macOS, Windows, amd64 and arm64.

## Install

Download the binary for your platform from [Releases](../../releases):

| Platform | Asset |
| --- | --- |
| Windows (Intel/AMD) | `gambit-windows-amd64.exe` |
| Windows (ARM) | `gambit-windows-arm64.exe` |
| Linux (Intel/AMD) | `gambit-linux-amd64` |
| Linux (ARM) | `gambit-linux-arm64` |
| macOS (Intel) | `gambit-darwin-amd64` |
| macOS (Apple silicon) | `gambit-darwin-arm64` |

On macOS and Linux, make it executable first: `chmod +x gambit-*`. Every
release also ships `checksums.txt` if you want to verify the download.

Or build from source (Go 1.23+):

```bash
git clone https://github.com/Ethereal-Organization/gambit.git && cd gambit
go build -trimpath -ldflags "-s -w" -o gambit ./cmd/gambit
go test ./...
```

On Windows the output is `gambit.exe`. To check the build:

```bash
./gambit perft 4
# perft(4) = 197281 nodes in ... (... nps)
```

## Use it

A UCI engine has no window. Point a chess GUI at the binary. Each GUI has a
step-by-step guide in [`docs/`](docs/):

| GUI | Platforms | Best for | Guide |
| --- | --- | --- | --- |
| Cute Chess | Windows, macOS, Linux | real games, engine matches | [Cute Chess](docs/cute-chess.md) |
| Arena | Windows (Linux beta) | classic play and analysis | [Arena](docs/arena.md) |
| En Croissant | Windows, macOS, Linux | modern play and analysis | [En Croissant](docs/en-croissant.md) |
| Nibbler | Windows, Linux | Leela-style analysis | [Nibbler](docs/nibbler.md) |

Any other UCI GUI works the same way: add the binary, pick UCI, leave the
working directory at the binary's folder. Gambit advertises no options, so
there is nothing to configure.

For a human game, give it **1–3 seconds per move**. On a new game the GUI sends
`ucinewgame`, then `position`, then `go` with a clock or a limit. The engine
replies with `info` lines and a final `bestmove`.

The protocol is plain text, so you can talk to it yourself:

```text
$ ./gambit
uci
id name Gambit 1.0.0
id author Gambit contributors
uciok
position startpos moves e2e4 e7e5
go depth 5
info depth 1 score cp 50 nodes 58 nps 58000 time 0 pv b1c3
...
bestmove g1f3
quit
```

`d` (or `print`) dumps the current board and FEN. Handy when a GUI sends a
position you did not expect.

## CLI

| Command | What it does |
| --- | --- |
| `gambit` | Speak UCI on stdin/stdout. |
| `gambit perft [DEPTH] [FEN]` | Count legal move sequences. Defaults to depth 4 from the start position. |
| `gambit bench` | Search five standard positions at depth 5 and report speed. |
| `gambit eval [FEN]` | Print the static evaluation from the side to move's view. |
| `gambit version` | Print the build version. |

## Measuring strength

`cmd/gambitmatch` plays gambit against another UCI engine, alternating
colours over a set of short openings, and reports the Elo difference with a
confidence interval. Elo is relative, so it also takes the opponent's rating
and prints an absolute estimate when you supply one:

```bash
go build -o gambitmatch ./cmd/gambitmatch
gambitmatch -a ./gambit -b /path/to/opponent -rounds 20 -movetime 100
```

[`docs/elo.md`](docs/elo.md) explains how to anchor that number to a real
rating scale (for example with Stockfish's calibrated `UCI_Elo` limiter), how
many games you need, and what the error bars mean.

## Correctness

Move generation is checked against the standard perft positions. The suite in
`engine/engine_test.go` runs:

| Position | Depth | Nodes |
| --- | ---: | ---: |
| start | 4 | 197,281 |
| Kiwipete | 3 | 97,862 |
| endgame | 4 | 43,238 |
| promotions | 3 | 9,467 |
| tricky | 3 | 62,379 |

The same suite also restores the FEN after every perft run, which catches
make/unmake leaks.

## How it works

```
engine/
  board.go     squares, pieces, FEN, make/unmake, castling rights, en passant
  zobrist.go   position fingerprints and the hash MakeMove maintains
  movegen.go   pseudo-legal generation, legality filter, attack detection, UCI moves
  nullmove.go  the pass used by null-move pruning
  eval.go      material, piece-square tables, passed pawns, bishop pair
  search.go    iterative deepening, alpha-beta, table, reductions, time, perft
  uci.go       protocol loop, position parsing, clock allocation, async search
cmd/gambit/
  main.go      CLI: UCI, perft, bench, eval, version
cmd/gambitmatch/
  main.go      match runner: games against another UCI engine, Elo estimates
docs/
  cute-chess.md, arena.md, en-croissant.md, nibbler.md
```

The board is a 64-square mailbox with `a1 = 0`, so castling is a file check and
en passant is a square comparison. Every search node makes and unmakes a move
on one `Position`; the undo record holds the captured piece, castling rights,
en passant square, clocks and king squares. Because `Position` has no slices it
is copied in one instruction block when a search starts, so the UCI loop can
keep reading commands while the engine thinks.

Search is negamax alpha-beta with iterative deepening. Quiescence searches
captures and promotions when quiet, and every legal evasion when in check, so
the engine does not walk into a hanging queen at the horizon. Mate scores are
offset by ply: `MateScore - ply` means "I mate in N", larger is faster.

The transposition table is 65,536 entries, indexed by the Zobrist key that
`MakeMove` keeps current, and it is rebuilt for each `go`: a move is cheap, and
that avoids ever serving a stale entry from an earlier game. Null-move pruning
skips positions where giving the opponent a free move still fails high, and
late-move reductions search quiet moves deep in the list shallower, re-searching
them at full depth only when they beat alpha.

Time management is deliberately simple: use `movetime` if given, otherwise
spend `remaining/30 + increment/2`, capped at half the remaining clock. `go
nodes N` is honoured as a hard budget. The search checks its deadline every
2,048 nodes and aborts cleanly.

## Limits (on purpose)

- **Repetition is only seen inside one search.** The search scores a line that
  comes back to a position it reached from the root as a draw, but it does not
  know the game history before the root, so a threefold repetition in a real
  game is still the GUI's business.
- **No opening book, endgame tablebases, or NNUE.** It plays what it calculates.
- **Single-threaded, no pondering.** `ponderhit` is ignored.
- **Midgame-only king table.** No tapered evaluation, so the king can be too
  eager to hide in a simplified endgame.
- **One search at a time.** A second `go` while one is running is ignored.

These are deliberate trade-offs, not bugs. The code is small enough to extend
each one without untangling anything else.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md). In short: `gofmt -w .`, `go vet ./...`,
`go test ./...`, and keep the dependency count at zero. Changes to move
generation need a new perft case.

## License

[MIT](LICENSE). Use it, fork it, ship it, teach with it.
