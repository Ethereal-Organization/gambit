# Changelog

All notable changes to gambit. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project aims
to follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [1.1.0] - 2026-12-08

### Added

- Transposition table keyed by incremental Zobrist hashes, with mate scores
  stored relative to the ply.
- Null-move pruning, late-move reductions, PVS and aspiration windows.
- Check extensions and repetition detection inside the search.
- A tapered king table, passed pawn and rook-on-open-file terms in the
  evaluation.
- `cmd/gambitmatch`: a dependency-free match runner that plays two UCI engines
  over a set of openings, adjudicates draws and reports the Elo difference with
  a confidence interval.
- `docs/elo.md`, explaining how to anchor a rating to a real scale.
- Zobrist and null-move tests, including an incremental-hash consistency check
  over a random game.

### Changed

- Depth-5 bench work dropped from about 1.5 M nodes to about 450 k for the
  same depth.
- The README documents the new search and the measurement workflow.

## [1.0.0] - 2026-12-06

### Added

- UCI chess engine with alpha-beta search, quiescence, MVV-LVA ordering,
  killers, history, piece-square evaluation and a perft-tested move generator.
- `perft`, `bench`, `eval` and `version` commands.
- Cross-compiled release binaries for Linux, macOS and Windows.
