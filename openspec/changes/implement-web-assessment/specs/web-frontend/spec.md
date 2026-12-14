## ADDED Requirements

### Requirement: Trusted production shell

The trusted Go service SHALL optionally serve the built SPA and versioned
API on a single loopback origin. It SHALL preserve independent CLI and
Web builds, restrict asset access and exclude mocks.

#### Scenario: Production startup
- **WHEN** an operator supplies the built SPA and the user opens Home or reloads a hash route
- **THEN** the browser loads local assets and can call the same-origin API without a separate frontend service

#### Scenario: Boundary violations
- **WHEN** assets are unsafe or missing, a host is untrusted or a request attempts to read unrelated files
- **THEN** the service fails startup or refuses the request without exposing files or substituting HTML for API errors
- **AND** omitting the assets option preserves API-only operation
