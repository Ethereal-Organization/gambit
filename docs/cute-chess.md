# Playing with Cute Chess

[Cute Chess](https://cutechess.com/) is free, open source and cross-platform
(Windows, macOS, Linux). It is the best of the GUIs in this folder for normal
games and engine-vs-engine matches: real clocks, PGN, and a clean engine log.

This guide assumes the binary is at `C:\Chess\gambit.exe`. Substitute your own
path — the release asset is `gambit-windows-amd64.exe`, or `gambit-linux-amd64`
/ `gambit-darwin-arm64` on the other platforms.

## Add the engine

1. Open Cute Chess.
2. **Tools → Settings** (on macOS: **Cute Chess → Settings**) and select the
   **Engines** tab.
3. Click the **+** button at the bottom left.
4. Fill in the dialog:
   - **Name:** `Gambit`
   - **Command:** click **Browse** and select `gambit.exe`. Do not point it at
     the folder.
   - **Working directory:** the folder that contains the binary.
   - **Protocol:** `uci`
   - **Arguments:** leave empty.
5. Click **OK**, then close Settings.

That is the whole configuration. Gambit advertises no UCI options, so the
Options/Advanced tabs stay empty.

## Play a game

1. **Game → New** (Ctrl+N).
2. Set **White** to `Human` and **Black** to `CPU`.
3. Open the engine dropdown on the CPU side and choose **Gambit**.
4. Pick a time control. `3 min + 2 s` is comfortable; anything from 1 second
   per move upward works. Gambit's time manager spends roughly
   `remaining/30 + increment/2`, so extremely fast games make it play badly.
5. Click **OK** and make your first move.

If the engine moves almost instantly at depth 1, the game is probably set to an
infinite/analysis mode instead of a clock. Use a normal time control.

## Engine vs engine

1. **Game → New**.
2. Set **both** sides to `CPU` and choose Gambit (or Gambit vs another engine).
3. Choose a time control and click **OK**.

The same installed engine can be used for both colors.

## Command line matches

Cute Chess ships with `cutechess-cli`, which is handy for a quick sanity match
without clicking:

```bash
cutechess-cli \
  -engine name=Gambit cmd=/path/to/gambit proto=uci \
  -engine name=Gambit2 cmd=/path/to/gambit proto=uci \
  -each tc=10+2 -rounds 4 -repeat -pgnout gambit-selfplay.pgn
```

On Windows use the full path, for example
`cmd=C:\Chess\gambit.exe`. Quote paths that contain spaces. `tc=10+2` means
10 seconds plus a 2-second increment.

## Troubleshooting

| Symptom | Fix |
| --- | --- |
| “Engine has crashed” or does not start | Command must be the executable, not its folder. On Linux/macOS run `chmod +x gambit` first. |
| No engine output at all | Open the engine debug/log pane and confirm `id name Gambit` and `uciok` appear. If not, the path is wrong. |
| Engine thinks forever | The game has no clock. Set a time control, or send `stop` in the debug pane. |
| No options listed | Expected. Gambit has none. |

For analysis rather than play, En Croissant and Nibbler are more comfortable —
see [en-croissant.md](en-croissant.md) and [nibbler.md](nibbler.md).
