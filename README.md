# gambit

**A small, complete UCI chess engine, written in dependency-free Go.**

No NNUE. No opening book. No 40 MB of weights. Six source files, alpha-beta
search with quiescence, piece-square tables, and a UCI loop. Build one ~1.7 MB
static binary and point any chess GUI at it.

```text
$ gambit perft 5
perft(5) = 4865609 nodes in 667ms (7305719 nps)

$ gambit bench
gambit bench (depth 5)

1. nodes 32723     time 16ms    nps 2008174  best b1c3
2. nodes 872798    time 1.129s  nps 773351   best e2a6
3. nodes 14185     time 11ms    nps 1269692  best b4f4
4. nodes 489454    time 543ms   nps 900763   best c4c5
5. nodes 166448    time 83ms    nps 1999428  best d7c8q

total 1575608 nodes in 1.784s (883328 nps)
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
- **Iterative deepening alpha-beta** with quiescence search, check evasions, and
  a proper mate-distance score.
- **Move ordering** — MVV-LVA captures, promotions, killer moves, history
  heuristic.
- **Evaluation** — material, piece-square tables, and the bishop pair.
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
  movegen.go   pseudo-legal generation, legality filter, attack detection, UCI moves
  eval.go      material, piece-square tables, bishop pair
  search.go    iterative deepening, alpha-beta, quiescence, ordering, time, perft
  uci.go       protocol loop, position parsing, clock allocation, async search
cmd/gambit/
  main.go      CLI: UCI, perft, bench, eval, version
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

Time management is deliberately simple: use `movetime` if given, otherwise
spend `remaining/30 + increment/2`, capped at half the remaining clock. `go
nodes N` is honoured as a hard budget. The search checks its deadline every
2,048 nodes and aborts cleanly.

## Limits (on purpose)

- **No repetition detection.** Threefold repetition is not scored; the
  fifty-move rule is. An engine at this size can live without it, but long
  draws may be misplayed.
- **No transposition table.** More nodes, less memory, no hash bugs.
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
