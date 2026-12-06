# Contributing to gambit

Thanks for taking a look. This is a small engine, and the goal is to keep it
small enough to read.

## Before you open a PR

```bash
gofmt -w .
go vet ./...
go test ./...
```

CI runs exactly those checks on Linux, Windows and macOS, plus a build.

## Ground rules

- **Zero dependencies.** Standard library only. A chess engine does not need a
  package manager.
- **Move generation needs perft.** If you touch `engine/movegen.go` or
  `engine/board.go`, add or extend a perft case with a known-correct node count.
  The existing suite lives in `engine/engine_test.go`.
- **Keep it readable.** Prefer a clear 20-line function over a clever 5-line
  one. This codebase is meant to be learned from.
- **Explain shortcuts.** If you leave something out on purpose, say so in a
  comment or in the README's limits section.

## Bug reports

A bug report is only actionable with a position. Include:

- the FEN (or the UCI `position` command) you sent,
- the command that followed (`go depth N`, `go movetime N`, ...),
- what you expected and what happened,
- your OS and whether you used a release binary or a local build.

`gambit d` prints the current FEN. GUIs usually let you copy the position as
FEN too.

## Good first issues

- Add threefold repetition detection.
- Add a transposition table with a bounded size.
- Taper the king piece-square table into an endgame table.
- Add MultiPV to the UCI loop.
- Write a small self-play sanity check (illegal move or crash = failure).
