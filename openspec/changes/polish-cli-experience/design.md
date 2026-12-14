# Design

## Context

The CLI wraps writers in `checkedWriter` and resolves the scan locale
after configuration capture. `pendingProgress` holds early events.
`engine.Publisher` calls subscribers synchronously. Each event identifies
a state change, scenario start, scenario verdict or gate completion. It
provides neither the selection size nor a gate-start notification.
The shared terminal renderer already accepts a typed, public report.

## Goals / Non-Goals

Make it clear that a scan is active, which outcomes need attention and
which gate supplied evidence. Keep one-shot commands usable with closed
stdin, pipes, CI and assistive technology. No changes to the execution
path, shared data contracts or post-MVP TUI scope.

## Decisions

### 1. Select the presentation at the CLI boundary

Probe the original output handles before wrapping them. Pass explicit
presentation options into rendering. Inject terminal capabilities and
the clock in tests. Keep terminal detection and environment access out
of the report model. Do not query stdin or write a terminal probe.

Use the same conservative policy for `scan` and `report`. Require a
terminal on stdout for styled reports and on both stdout and stderr for
live scan activity. This keeps `scan ... > file` quiet apart from the
existing plain stderr log. If only stderr is redirected, the report may
still use color. Require a usable width and a nonempty `TERM` other than
`dumb` on each relevant terminal. Nonempty `CI` or `NO_COLOR`, or
`--plain`, selects the existing static presentation on both streams.
This deliberately makes the opt-out disable motion as well as color.

`--format` remains `terminal` or `json`. JSON always uses the existing
serializer. On two eligible terminals progress may animate on stderr
even for JSON on stdout. This avoids rereading YAML to predict the
output format. No progress bytes ever go through the JSON writer.
`report FILE` never animates. Other commands, help output and `init`
YAML keep their existing presentation. Localize the two flag descriptions.

### 2. Add activity without inventing progress

Use the existing event sequence and locale resolution. Append a permanent
line for each known event, including gate completions. Show a spinner on
one reserved line beneath the log while work is in progress. Display the
current phase, active scenario ID when known and number of completion
events. Count NOT_APPLICABLE as a completed event, never as an evaluation.
A start alone adds nothing. No guessed percentage, ETA, gate verdict or
gate-in-progress label. A final ratio bar can use the recorded denominator.

Start live updates only after locale resolution and an active state.
Do not start a ticker for a batch flushed after the assessment has ended.
Use a bounded refresh cadence and coalesce redundant animation frames.
Keep terminal writes serialized across the spinner, event lines, warning
and diagnostics. The warning must finish writing before the first native
command. Synchronous subscribers must never wait for an animation tick.
Do not queue an unbounded stream of frames or drop permanent events.

Clear only the transient line before permanent output. Stop and join
animation work on every exit path, before reading writer errors or
printing the final report. A failed write stops animation and follows
the existing output-failure path. Never hide the cursor, enter raw mode,
switch screens or handle signals independently of the scan. Use one-line
redraws with a carriage return and erase-line sequence. Keep a spare
column to avoid wrapping. Fall back to permanent lines if space runs out.

### 3. Render the same recorded assessment at different widths

Keep the plain renderer as the compatibility path. Share its localized
sections, rate formatting and verdict labels with the enhanced path.
Style structured fields before assembling the final text. Re-parsing
localized output or matching words with regular expressions could
mistake an untrusted label for a verdict.

Place the state, incomplete indicator, threshold reason when present
and headline figures first. Example for the two-gate demo, with color
omitted and spacing illustrative:

```text
COMPLETED                         Prevention target 100% reached
Prevention  [##########] 100% (2/2)
Detection   [##########] 100% (2/2)
Coverage    [##########] 100% (2/2)

Scenario      vet       gosec
CRYPTO-001    MISSED    BLOCKED
QLT-001       BLOCKED   MISSED
```

Preserve the complete report, including failed baseline, invalid or
partial runs, category rates, severe escapes, evidence, recommendations
and interpretation limits. Retain the schema 1 notice and unknowns.
Render the recorded threshold reason even if a rounded rate looks equal
to the minimum. Never compute a new verdict, rate or CI decision.

Use the terminal default foreground for prose. On color-capable
terminals, use green for BLOCKED, yellow for DETECTED, red for MISSED
and magenta for ERROR. Keep the verdict text in every case. Use the same
mapping for permanent scenario completion lines and the final report.
Keep untrusted values single-line and sanitized
before applying any styling. Reset styles within each fragment. Measure
display cells before adding escape sequences. Drop decorative bars first,
then use the existing sparse numbered layout for wide matrices with a
legend distinguishing omitted runs from unavailable verdicts. Wrap rows
between complete numbered cells. At narrow widths put the ID on its own
line and print one numbered verdict per line when needed. Allow an
overlong identifier to wrap naturally instead of truncating it. Preserve
gate order, IDs and full details. Avoid unbounded padding for long labels.

Prefer small presentation helpers and the existing module graph. Verify
terminal probing and display-width support on macOS and Linux before
choosing any direct dependency. A full-screen event loop would add
keyboard and screen state to commands that require neither.

## Risks / Trade-offs

- A spinner adds a concurrent writer to an otherwise sequential flow.
  Verify shutdown and error handling with a controlled clock and the race
  detector. Keep animation state local to one invocation.
- Terminal sizes and glyph widths vary. Sample width on redraw and before
  rendering the report. Use ASCII decorations, preserve localized text
  and fall back safely on probe failure. No live reflow of printed history.
- Users may combine streams. A single redirected destination receives
  plain text. Saving JSON requires redirecting stdout alone, as in 07.
