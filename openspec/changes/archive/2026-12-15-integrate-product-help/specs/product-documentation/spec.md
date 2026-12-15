## ADDED Requirements

### Requirement: Choose an interface for a task

The EN/RU guides SHALL group shared tasks by goal with keyboard-accessible
Web and CLI tabs, one remembered selection and common explanations outside
the panels. Navigation SHALL distinguish shared concepts and focused
interface-specific articles, retaining established routes and section links.

#### Scenario: Continue in the chosen interface
- **WHEN** a reader selects CLI on an assessment step, moves to configuration or saved results, changes language and reloads
- **THEN** the chosen interface remains active across related steps and the reader can switch back to Web by keyboard
- **AND** shared concepts, metrics, catalog and focused CLI and Web articles remain reachable without switching tabs

#### Scenario: No preference storage
- **WHEN** storage is empty, invalid or inaccessible
- **THEN** shared tasks start on Web and both paths remain usable with visible focus and selected state

### Requirement: Start in a browser

The site SHALL guide a reader in either language from a clearly marked demo
through their own approved Git assessment without terminal steps. It SHALL
show actual Web screenshots with synthetic data and localized text alternatives.

#### Scenario: Follow the Web guide
- **WHEN** a reader has a trusted GateProof Web service and an approved repository
- **THEN** they can distinguish the demo from a real result, inspect the revision, select a target, validate YAML, select scenarios and review native execution risk before launch
- **AND** they can follow progress, confirm the outcome, examine evidence and save a report before access expires

#### Scenario: Cannot proceed
- **WHEN** inspection, validation or baseline fails
- **THEN** the guide identifies a safe correction and where to resume without claiming detection

### Requirement: Equivalent static publications

The site SHALL support both standalone root publication and packaged
publication under `/docs/` with the same content and local assets.

#### Scenario: Navigate either build
- **WHEN** a reader opens a deep link, reloads, uses the sidebar or drawer, switches languages on a fragment and searches in each language
- **THEN** the correct articles, section targets, illustrations and search results stay within that publication and keyboard navigation works from 320 CSS pixels in both themes
- **AND** a missing search index still permits navigation and displays localized recovery
