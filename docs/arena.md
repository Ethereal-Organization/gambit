# Playing with Arena

[Arena](https://www.playwitharena.de/) is a free, Windows-first chess GUI with
a Linux beta. It is the most traditional of the four: installing an engine is
three menu clicks, and the analysis pane is right under the board.

This guide assumes the binary is at `C:\Chess\gambit.exe`. Substitute your own
path — the release asset is `gambit-windows-amd64.exe`.

## Add the engine

1. Open Arena.
2. **Engines → Install New Engine...**
3. Select `gambit.exe` and click **Open**.
4. Arena asks whether the engine is **UCI** or **Winboard**. Choose **UCI**
   (it is usually preselected) and click **OK**.

Arena starts the engine once to read its name. It now appears under
**Engines → Manage...** as **Gambit**. There are no UCI options to configure.

## Play a game

1. Set the pace first: **Levels → Adjust** (Ctrl+L).
   - **Time per move** with `2.0` seconds is the simplest choice for playing
     against Gambit.
   - **Fixed search depth** with `8`–`10` is a good alternative.
   - A normal tournament level (`Levels → Tournament...`) also works, but a
     short clock is better for this engine.
2. **File → New** (Ctrl+N).
3. To play White, just make your move. To play Black, use
   **Game → Move Now!** (Ctrl+Z) so Gambit moves first. **F12** flips the board.
4. Play. The engine's score and best line appear in the analysis pane.

If Gambit takes minutes for the first move, check the level: an unlimited or
tournament level is still active.

## Analysis

1. Set up or play into the position you care about.
2. **Position → Analyze Now!** starts the engine in analysis mode.
3. **Game → Move Now!** forces a move while analyzing.
4. Stop analysis before continuing a game, or Arena will keep thinking for the
   side that is analyzing.

Gambit reports one principal variation. Arena's multi-PV columns will only
ever show that one line.

## Arena notes for this engine

- **Ponder / permanent brain** does nothing useful here. Gambit is
  single-threaded and ignores `ponderhit`; leave ponder off.
- **Common max CPU cores** has no effect. Gambit does not advertise a Threads
  option.
- Gambit uses the clock Arena sends. If you choose a fixed time per move, that
  is what it obeys; if you choose a tournament level, it divides the remaining
  time by about 30.

## Troubleshooting

| Symptom | Fix |
| --- | --- |
| Engine does not appear after installing | **Engines → Manage...** → **Details** and check the path to `gambit.exe`. |
| “Engine does not respond” | Reinstall and make sure you picked **UCI**, not Winboard. |
| Engine moves too slowly | **Levels → Adjust** → **Time per move** → 1–2 seconds. |
| Engine moves instantly and weakly | It is probably on a very low fixed depth. Raise the depth or use a clock. |
| Analysis never stops | Click **Analyze** again to toggle it off, or use **Game → Move Now!**. |

Arena has no macOS build. On macOS use Cute Chess or En Croissant.
