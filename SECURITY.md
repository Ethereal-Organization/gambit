# Security policy

## Supported versions

The latest release is supported with fixes. Older releases may be ignored.

## Reporting a vulnerability

Please do not open a public issue for a security problem.

Use GitHub's **Report a vulnerability** button under the repository's
**Security** tab (private vulnerability reporting). If that is unavailable,
contact an organization owner directly.

Useful details:

- the exact command or UCI input that triggers the problem,
- the FEN of the position, if any,
- the binary version and your OS,
- whether the problem is a crash, a hang, memory growth, or code execution.

## Scope

This program reads text from stdin and computes. It makes no network
connections, writes no files, and executes no user-supplied code. The most
likely security-relevant bugs are therefore denial of service: a malformed FEN,
a pathological position, or a search command that makes the process consume
unbounded memory or time.

## What is not a vulnerability

- Losing a game to a stronger engine.
- A bad move caused by the deliberately simple evaluation.
- High CPU usage while the engine is thinking. It is supposed to do that.
