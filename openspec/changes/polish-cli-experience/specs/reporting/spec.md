## ADDED Requirements

### Requirement: Readable interactive terminal reports

Enhanced `scan` and `report FILE` output SHALL lead with the recorded
outcome, completeness when known and any threshold decision. It SHALL
emphasize Prevention Rate, Detection Rate and Scenario Coverage with
labeled bars where space permits, retaining numbers, counts and N/A.
All required details SHALL remain accessible in EN and RU. Color SHALL
supplement text. Rendering SHALL preserve public and historical results.

#### Scenario: Color conveys the verdict

- **WHEN** enhanced output on a color-capable terminal includes BLOCKED, DETECTED, MISSED and ERROR
- **THEN** each verdict uses a distinct foreground color and its canonical text, with styling reset before the next field
- **AND** removing the styling leaves the same verdicts, attribution and numerical results readable

#### Scenario: Coverage differs from prevention

- **WHEN** two applicable scenarios are evaluated and only one is blocked
- **THEN** the summary distinguishes coverage of 100% (2/2) from prevention of 50% (1/2), and the matrix retains the verdict for each recorded gate

#### Scenario: Partial success

- **WHEN** a report records 100% prevention and an unconfirmed threshold due to an incomplete gate run
- **THEN** the leading summary shows incompleteness and the unconfirmed reason alongside the percentage without suggesting a CI pass

#### Scenario: Missing data

- **WHEN** a baseline fails before any evaluation or a legacy document lacks gate verdicts
- **THEN** the renderer preserves the baseline outcome or legacy notice, uses N/A for unavailable rates, and never paints a missing value as a measured zero or a successful verdict

### Requirement: Safe terminal layout at different widths

The enhanced renderer SHALL fit decorations and matrix formatting to
available terminal columns without dropping gate attribution or relying
on color. Only the renderer SHALL introduce terminal controls. Text from
projects, events or saved documents SHALL remain unable to create extra
rows, change styles or issue terminal commands.

#### Scenario: Narrow matrix

- **WHEN** localized headings or gate names make the table wider than the terminal
- **THEN** the report uses a compact representation with the original scenario and gate order, complete identifiers and distinct meanings for missing runs, unavailable verdicts and MISSED

#### Scenario: Several gates at 40 columns

- **WHEN** a terminal is 40 columns wide and three numbered gate verdicts cannot fit across a scenario row
- **THEN** the renderer starts a new line between cells, keeping each gate number with its verdict and preserving the full scenario ID

#### Scenario: Untrusted values

- **WHEN** a label contains a line break, escape sequence or bidirectional control in either locale
- **THEN** no supplied control is executed and the following lines retain their intended style and structure
