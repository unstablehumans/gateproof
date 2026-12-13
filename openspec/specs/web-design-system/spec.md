# web-design-system Specification

## Purpose

Give GateProof Web users a consistent layout and distinguishable controls and outcomes across screen sizes, themes and input methods.

## Requirements

### Requirement: Two-section application shell

The shell SHALL provide exactly two primary destinations, Home and Online Assessment, with a visible and programmatically identifiable current section. It SHALL preserve the entry page's GateProof title and visible level-one heading in the main landmark. It SHALL work on a static host without an assessment service.

#### Scenario: Enter and navigate
- **WHEN** a user opens the application root
- **THEN** Home is current and the GateProof heading is visible
- **AND** Online Assessment is reachable without an API request

#### Scenario: Restore a destination
- **WHEN** a user opens Online Assessment, reloads and then navigates back
- **THEN** the reload preserves Online Assessment and going back restores Home
- **AND** the current navigation indicator agrees with the visible section throughout

#### Scenario: Unsupported location
- **WHEN** the shell encounters an unrecognized client-side location
- **THEN** it recovers to Home without rendering the unrecognized value as page content or starting an assessment

### Requirement: Responsive and keyboard-accessible interaction

The shell SHALL expose named navigation, main content and controls with visible keyboard focus. Users SHALL be able to skip navigation, change section and operate preferences by keyboard without a focus trap. At widths of 320 CSS pixels and above, the shell SHALL keep text and controls usable without clipping, overlap or page-level horizontal scrolling.

#### Scenario: Keyboard operation
- **WHEN** a keyboard user tabs into the page and activates the skip link
- **THEN** focus moves to main content and the focused target is visible
- **AND** the user can reach and operate navigation and both preference controls with the keyboard

#### Scenario: Narrow Russian layout
- **WHEN** the shell is displayed in Russian at a width of 320 CSS pixels
- **THEN** both section labels and the preference controls remain readable, reachable and fully visible without horizontal page scrolling

### Requirement: Light and dark themes

The shell SHALL default to dark, allow explicit selection of light or dark and apply the choice across surfaces, text, controls and status indicators. Text SHALL have a contrast ratio of at least 4.5:1 against its background. Focus indicators and essential non-text control cues SHALL have at least 3:1 contrast against adjacent colors.

#### Scenario: Change theme in place
- **WHEN** the user changes from dark to light or back
- **THEN** the visible theme and the control's accessible state update together
- **AND** the section, language and focus on the control are preserved

#### Scenario: Restore a saved theme
- **WHEN** a user reloads after selecting light with browser storage available
- **THEN** the application renders its light theme and the control indicates light

#### Scenario: Storage unavailable or invalid
- **WHEN** the saved theme is invalid or browser storage cannot be read or written
- **THEN** the shell starts with a valid saved theme if readable and otherwise defaults to dark
- **AND** switching themes still works for the open page

### Requirement: Distinguishable technical statuses

Shared status components SHALL expose the supplied assessment state or scenario verdict as visible canonical text with a non-color cue. They SHALL distinguish severity and incomplete coverage from the outcome. Unknown values SHALL receive a neutral, recognizable fallback without implying a known result.

#### Scenario: Confirmed evidence with partial coverage
- **WHEN** a component receives a critical scenario marked DETECTED with an explicit incomplete flag
- **THEN** DETECTED, critical severity and the localized incomplete indicator remain independently readable in either theme

#### Scenario: Outcomes without color
- **WHEN** the user views BLOCKED, DETECTED, MISSED and TIMEOUT without color
- **THEN** text and distinct symbols identify each outcome and TIMEOUT remains separate from MISSED

#### Scenario: Unrecognized result
- **WHEN** the supplied status has no known presentation
- **THEN** a neutral localized unknown indicator appears without treating the result as successful, blocked, detected or missed
