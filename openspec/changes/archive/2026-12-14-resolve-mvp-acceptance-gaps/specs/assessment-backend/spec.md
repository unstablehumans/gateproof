## ADDED Requirements

### Requirement: Request body boundaries

The service SHALL reject bodies on bodyless operations and incorrect
declared JSON media types before processing requests.

#### Scenario: Malformed cancellation
- **WHEN** cancellation includes a nonempty or unknown length body
- **THEN** the request fails and the active assessment continues

#### Scenario: JSON operation
- **WHEN** a client declares a conflicting or unsupported media type on an operation expecting JSON
- **THEN** the request is rejected without side effects while valid JSON requests remain supported
