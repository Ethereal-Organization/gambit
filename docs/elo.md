# Measuring gambit's Elo

Elo is a *relative* scale: a match tells you how far apart two players are, and
nothing more. To say "gambit is around 2100" you need at least one opponent
whose rating is already pinned to a known scale. This page covers the tool that
plays the games, how to anchor the result, and how far to trust it.

## The tool

`cmd/gambitmatch` is a small match runner. It launches two UCI engines, plays
games from a set of short openings, alternates colours, adjudicates draws
(fifty-move rule, threefold repetition, insufficient material, ply limit) and
reports the score, the Elo difference and a 95% confidence interval.

```bash
go build -o gambitmatch ./cmd/gambitmatch
gambitmatch -a ./gambit -b /path/to/opponent -rounds 20 -movetime 100
```

`-rounds 20` means 20 opening pairs: 40 games, each opening played once with
gambit as White and once as Black. Other flags:

| Flag | Meaning |
| --- | --- |
| `-movetime` | Milliseconds per move for both engines (default 100). |
| `-maxplies` | Adjudicate a draw after this many plies (default 400). |
| `-seed` | Opening shuffle seed; the value used is printed so a run is repeatable. |
| `-jobs` | Games played in parallel, each with its own engine pair (default 1). |
| `-aopt`, `-bopt` | UCI options for an engine, as `Name=Value` (repeatable). |
| `-aelo`, `-belo` | Known rating of an engine; prints an absolute estimate. |

The openings are there because gambit has no opening book. Without them two
deterministic engines would replay the same game every time.

## Anchoring the number

The easiest anchor is Stockfish with its strength limiter enabled. Stockfish
maps `UCI_Elo` onto its skill levels and aims to play near that rating at
normal time controls:

```bash
stockfish_zip=stockfish-windows-x86-64-sse41-popcnt   # pick the build your CPU supports
curl -L -o sf.zip https://github.com/official-stockfish/Stockfish/releases/download/sf_17.1/$stockfish_zip.zip
unzip sf.zip

./gambitmatch -a ./gambit -b ./stockfish/$stockfish_zip.exe \
    -bopt "UCI_LimitStrength=true" -bopt "UCI_Elo=2200" -belo 2200 \
    -rounds 20 -movetime 100
```

Run a ladder of levels, for example 1800, 2000, 2200 and 2400, and look for the
level where the score crosses 50%. That crossing point is gambit's estimate in
that scale. If a single level is close enough, its `estimated Elo` line is the
answer directly.

Any engine with a published rating works as an anchor too: download a
CCRL/CEGT-listed engine and pass its rating with `-belo`. `cutechess-cli` does
the same job if you already have it; `gambitmatch` just needs no install and
reuses gambit's board code to validate every move.

## How many games?

A 40-game match still has a 95% interval about ±110 Elo wide; 100 games gets
you to roughly ±70. The interval comes from the games themselves, so run the
tool and read it rather than guessing. Three things matter more than volume:

- **Mix openings.** Repeat the same line 100 times and you measure one line.
- **Swap colours.** Half the games each way removes first-move bias.
- **Keep the machine quiet.** Both engines share the CPU, but a busy machine
  hurts the slower engine more.

`-movetime 100` is a good compromise for a small engine on one core. For a
number that lines up with CCRL time controls, use something like
`-movetime 1000` and expect a long run; gambit is also documented to feel
human at 1–3 seconds per move.

`-jobs` is the other knob: four games at once roughly halves the wall time on a
four-core machine, since each engine is single-threaded. The jobs share caches
and memory bandwidth, so both engines effectively get a little less done per
move. Use `-jobs 4` to explore, `-jobs 1` for the number you quote.

## Worked example

Measured on one machine (i7-3770K, Windows, Stockfish 17.1 sse41-popcnt,
100 ms/move, 16 games per level, `-jobs 4`):

| Stockfish `UCI_Elo` | Gambit score | Elo difference |
| ---: | ---: | ---: |
| 1800 | 71.9% (23/32) | +163 (CI −18..+344) |
| 2000 | 59.4% (19/32) | +66 (CI −101..+233) |

The crossing is a little above 2000, so the current build sits near **2050
Elo** on this anchor, with intervals of roughly ±170. The two rows overlap a
lot because 16 games is a small sample; that spread is a feature of the method,
not a bug in the tool. Stockfish's limiter is also not linear at fast time
controls, which is another reason to read a band rather than a single digit.

Before the transposition table, null-move pruning, late-move reductions and the
tapered evaluation were added, the same ladder put gambit around **1700**, so
those changes are worth roughly +300 Elo at this time control.

## Caveats

- **Stockfish's limiter is approximate and time-control dependent.** At very
  fast limits its lower levels do not play exactly at their nominal rating, so
  a short ladder can be off by a few hundred Elo. Treat the result as a band,
  not a digit.
- **Each engine gets one `ucinewgame` per game.** That sounds obvious, but
  sending it before every move makes an engine discard its transposition table
  each move: Stockfish loses a lot of strength and the match becomes slower
  and meaningless.
- **Elo from one anchor is not portable.** A rating measured against limited
  Stockfish is not the same rating a CCRL list would assign, which uses its own
  pool, time control and adjudication rules.
- **Gambit has no repetition detection.** The match runner tracks threefold
  repetition itself, so a game cannot loop forever, but the engine does not
  know it is drawing. Some drawn positions will still be played on.
- **Self-play measures improvement, not level.** Two copies of gambit playing
  each other can tell you whether a change is better; they cannot tell you
  where either copy stands.
