## ADDED Requirements

### Requirement: Enter local report import from Home

Home SHALL offer a distinct localized action to open a saved JSON report
alongside the demo and assessment actions. It SHALL lead to an empty
local import view within Online Assessment using static assets alone.
Home and Online Assessment SHALL remain the only primary destinations.

#### Scenario: Start from a static site
- **WHEN** a visitor activates the local report action on Home by keyboard
- **THEN** Online Assessment is current and focus moves to main content with a descriptive heading and the file controls
- **AND** no report, project, session or assessment is requested

#### Scenario: Return to the existing choices
- **WHEN** a visitor goes back to Home after inspecting a file
- **THEN** the original assessment action still opens empty setup and the demo action still opens the labeled fixed example
- **AND** neither action inherits any file information
