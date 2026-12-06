# Analyzing with Nibbler

[Nibbler](https://github.com/rooklift/nibbler) is a free analysis GUI built for
Leela Chess Zero. Modern versions run ordinary UCI engines too, so gambit works
— but it is a Leela-first tool, and the Leela-specific panels will stay empty.

Use Nibbler if you like its real-time analysis board. For full games with
clocks, Cute Chess or En Croissant are better.

Downloads are on the
[releases page](https://github.com/rooklift/nibbler/releases): Windows and
Linux builds are published there; macOS users run it from source with Electron.

This guide assumes the binary is at `C:\Chess\gambit.exe`.

## Add the engine

1. Open Nibbler.
2. **Engine → Choose engine...**
3. Select `gambit.exe` and open it.

Nibbler stores the engine in its own `engines.json` and starts it immediately.
Do **not** use **Engine → Choose weights file...** — that is for Leela
networks. Gambit needs no weights.

## Set a node limit

Nibbler is designed for an engine that runs continuously. Before analyzing or
playing, set a budget:

1. **Engine → Node limit - play / auto-eval**.
2. Enter something like `200000` (200k nodes, well under a second for gambit)
   or `1000000` if you want it to think longer.

Gambit supports the UCI `go nodes` command, so this limit is obeyed exactly
enough for practical use.

## Analyze a position

1. Load a PGN or FEN (**File → Load PGN...**, drag and drop, or paste), or just
   play moves on the board.
2. Press **Ctrl+G** (or **Analysis → Go**) to start the engine.
3. Press **Ctrl+H** (or **Analysis → Halt**) to stop.

You will get gambit's best move, a centipawn score and one principal variation.
Nibbler's Leela panels — visits, WDL, Q, winrate graph — are not produced by a
traditional alpha-beta engine, so treat them as unavailable rather than broken.

## Play from a position

1. Set up the position you want on the board.
2. Use **Versus → Go** for the side you want gambit to play.
3. Make your moves on the board; the engine replies within the node budget.

Nibbler is an analysis GUI, not a tournament manager: there is no game clock.
Keep the node limit modest so it does not spend a long time per move.

## A note on Chess960 mode

Nibbler always talks to engines in Chess960 dialect. It sends castling rights
as `AHah` instead of `KQkq`, and may encode castling as king-takes-rook
(`e1h1`). Gambit accepts both forms and normalizes them to standard chess, so
normal castling works. Gambit itself replies with standard castling moves
(`e1g1`), which Nibbler tolerates.

## Troubleshooting

| Symptom | Fix |
| --- | --- |
| Engine not found | **Engine → Choose engine...** again and select the executable. |
| Analysis runs forever | Set **Engine → Node limit - play / auto-eval**, or press Ctrl+H. |
| No WDL or visit counts | Expected. Those are Leela-only statistics. |
| Only one line of analysis | Expected. Gambit is single-PV. |
| Castling looks wrong | Update to the latest gambit; this build accepts Nibbler's `AHah`/`e1h1` forms. |

For a normal human-vs-engine game with a clock, use
[cute-chess.md](cute-chess.md), [arena.md](arena.md) or
[en-croissant.md](en-croissant.md).
