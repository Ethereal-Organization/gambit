# Playing and analyzing with En Croissant

[En Croissant](https://encroissant.org/) is a free, open-source chess toolkit
for Windows, macOS and Linux. It combines a database, a strong analysis board
and a built-in play mode, and it is the friendliest modern GUI for gambit.

This guide assumes the binary is at `C:\Chess\gambit.exe`. Substitute your own
path — the release asset is `gambit-windows-amd64.exe`, `gambit-linux-amd64` or
`gambit-darwin-arm64`.

## Add the engine

1. Open En Croissant and click **Engines** in the left sidebar.
2. Click **Add New**.
3. Choose the **Local** tab, then **Binary file**.
4. Fill in:
   - **Name:** `Gambit`
   - **Path:** browse to `gambit.exe` (the executable, not the folder)
   - **Version:** optional, leave blank if unsure
5. Click **Add**.

En Croissant runs the UCI handshake immediately. Because gambit advertises no
UCI options, the Advanced settings section stays empty — that is expected.

## Choose how it searches

Select **Gambit** in the Engines list and look at **Search settings** on the
right:

- **Time** — e.g. `2000` ms per move. Best all-round choice.
- **Depth** — e.g. `8`–`10` for a quicker, more predictable opponent.
- **Nodes** — supported: gambit stops at the node budget you set.
- **Infinite** — analysis only. A game will hang waiting for a move.

The setting is per engine, so if you use **Infinite** for analysis, switch back
to **Time** before starting a game (or add a second copy named
`Gambit (play)` with its own settings).

## Play a game

1. Click the **+** button to open a new tab, then choose **Play Chess**.
2. Set one side to **Human** and the other to **Engine**, and select **Gambit**
   on the engine side. **Engine vs Engine** also works.
3. Choose the color you want and a time control (or a per-move limit).
4. Click **Start Game** and play. The game is saved automatically.

If the engine never moves, check that its search mode is not **Infinite**.

## Analyze

1. Open the **Analysis** board.
2. Open the engine panel and select **Gambit**.
3. Make moves or paste a FEN; the engine updates as you go.

Gambit reports a single principal variation and a centipawn score. En
Croissant's multi-line/MultiPV view will only have one line, because the engine
does not implement MultiPV.

## Troubleshooting

| Symptom | Fix |
| --- | --- |
| “Failed to start engine” | The path must point at the binary. On Linux/macOS make it executable (`chmod +x gambit`). |
| Engine hangs on its first move | Search mode is **Infinite**. Set **Time** or **Depth**. |
| No settings to configure | Correct. Gambit has no Hash, Threads or MultiPV options. |
| Very weak play | Raise the time to 1–3 seconds per move or the depth to 10+. |
| Engine plays instantly | The time control is too small, or the depth is set to 1. |

See [cute-chess.md](cute-chess.md) if you want clocks and engine matches, or
[arena.md](arena.md) for the classic Windows workflow.
