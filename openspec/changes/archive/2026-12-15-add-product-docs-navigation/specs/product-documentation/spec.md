# Spec Delta

## ADDED Requirements

### Requirement: Browse documentation across pages

The documentation SHALL provide localized navigation between published
guides on each article, grouped by task. It SHALL show the current page
with a non-color cue and an accessible current-page indication, separate
from the current section of the article.

#### Scenario: Read on a wide screen
- **WHEN** a reader opens a guide or a section link at desktop width
- **THEN** a persistent left menu links to the published guides, the article is in the center and the section outline is on the right
- **AND** scrolling, reloading, navigating or switching languages keeps the correct destination marked and all links reachable

#### Scenario: Browse on a narrow screen
- **WHEN** a reader opens the drawer by keyboard or pointer at widths from 320 CSS pixels
- **THEN** the active guide and translated links are available, focus stays within the open drawer and the background cannot be operated
- **AND** a close control, Escape and backdrop dismissal restore focus and preserve the reading position
- **AND** choosing a link opens its local destination with the drawer closed

#### Scenario: Recover from layout or search changes
- **WHEN** a drawer is open and the layout becomes wide, or search is unavailable
- **THEN** readers can still navigate by guide without a trapped focus, blocked scrolling or overlapping controls
- **AND** both themes retain readable contrast and visible keyboard focus
