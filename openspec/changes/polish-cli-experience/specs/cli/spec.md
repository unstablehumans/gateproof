## ADDED Requirements

### Requirement: Automatic terminal presentation

`scan` and `report` SHALL support `--plain` and automatically select
plain output for non-terminal destinations. A nonempty `NO_COLOR` or
`CI`, an unset or empty `TERM`, `TERM=dumb` or `--plain` SHALL disable
styling and animation on both streams. A failed capability or width
probe SHALL select plain output on the affected stream. The CLI SHALL
never require keyboard input. JSON output SHALL remain unchanged.

#### Scenario: Interactive output

- **WHEN** both output streams are capable terminals with sufficient space and no opt-out
- **THEN** a terminal scan uses styled stdout and live stderr while viewing a saved report uses styled stdout without live updates

#### Scenario: Redirection and CI

- **WHEN** stdout is piped or redirected, or a global plain condition applies
- **THEN** both streams use the existing plain presentation without CLI-generated escape codes, carriage-return frames or prompts

#### Scenario: Redirected diagnostics

- **WHEN** only stderr is redirected and terminal stdout is eligible
- **THEN** stderr receives permanent plain progress lines and stdout retains terminal presentation

#### Scenario: Machine output

- **WHEN** either command emits JSON, including when a captured configuration selects JSON
- **THEN** stdout contains the same single document as in plain mode for the same report, with no decoration, progress or diagnostic bytes

### Requirement: Live scan activity

On eligible terminals `scan` SHALL show an animated activity indicator
on stderr while work is pending after locale resolution. It SHALL retain
the localized progress lines for every supported event and the native
warning in order. It SHALL count completed scenario events only, keep
canonical identifiers and avoid inferring totals or outcomes.

#### Scenario: Work between events

- **WHEN** a scenario starts and no new gate event arrives for several refresh intervals
- **THEN** a single updating line shows activity, the current scenario and an unchanged completion count without appending duplicate log lines

#### Scenario: Completion and warning order

- **WHEN** a Russian configuration is resolved, a native probe runs and one scenario completes as NOT_APPLICABLE
- **THEN** one permanent Russian warning precedes execution, every recorded event remains visible and the completed count increases by one

#### Scenario: Terminal cleanup

- **WHEN** the assessment completes, fails, times out or is cancelled
- **THEN** the transient line is cleared and updates stop before final output, with the original exit semantics and no trailing frames

#### Scenario: Rendering failure

- **WHEN** the progress writer fails during a redraw
- **THEN** animation stops, no further frames are scheduled and the CLI follows its existing output failure behavior without hanging
